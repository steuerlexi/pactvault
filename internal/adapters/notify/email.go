// E-Mail-Notifier (Story K-01, REQ-054/REQ-103/REQ-104): dritter Kanal für
// Fälligkeitserinnerungen neben Webhook und Telegram — gleiche Message,
// neues Transport-Backend.
//
// Schichten (Funktion vs. Konnektivität, design §19):
//   - buildEmailMessage: pure Content-Erzeugung (Betreff + Body), testbar.
//   - Mailer-Port: externe Abhängigkeit SMTP ist gekapselt; Tests nutzen
//     FakeMailer (fakes.go), Production SMTPMailer.
//   - SMTPMailer: dünner Transport via Stdlib net/smtp + crypto/tls
//     (keine neuen Deps). Modi: off | starttls | tls.
package notify

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Mailer verschickt eine vorbereitete E-Mail (REQ-104). Externe Abhängigkeit
// SMTP ist hinter diesem Interface gekapselt — Tests nutzen FakeMailer.
type Mailer interface {
	SendMail(from string, to []string, subject, body string) error
}

// EmailNotifier verschickt Fälligkeitserinnerungen per E-Mail (REQ-054).
// Dünner Adapter: baut Betreff/Body (pure Funktion) und delegiert an den
// injizierten Mailer — keine Entscheidungen, nur Übersetzung.
type EmailNotifier struct {
	mailer Mailer
	from   string
	to     []string
}

// Compile-Check: EmailNotifier implementiert den core-Notifier-Port.
var _ core.Notifier = (*EmailNotifier)(nil)

// NewEmailNotifier erzeugt einen E-Mail-Notifier. from = Absenderadresse,
// to = Empfängerliste (bereits geparst, z. B. via config.SMTPRecipients).
func NewEmailNotifier(mailer Mailer, from string, to []string) *EmailNotifier {
	return &EmailNotifier{mailer: mailer, from: from, to: to}
}

// Notify baut die Erinnerungsmail und delegiert an den Mailer. Fehler des
// Mailers werden propagiert (der Scheduler loggt sie und fährt mit den
// anderen Sendern der Kette fort).
func (n *EmailNotifier) Notify(_ context.Context, m core.Message) error {
	subject, body := buildEmailMessage(m)
	return n.mailer.SendMail(n.from, n.to, subject, body)
}

// buildEmailMessage ist pure (REQ-104): Betreff aus Vertragsname +
// Fälligkeit, Body = Reminder-Text (identisch zu Telegram/Webhook —
// core.Message.Text, keine Doppel-Wahrheit). Umlaute bleiben hier roh;
// die MIME-Codierung übernimmt buildMIME (Transport-Schicht).
func buildEmailMessage(m core.Message) (subject, body string) {
	subject = fmt.Sprintf("PactVault: %s - fällig am %s",
		m.Contract.Name, m.DueDate.Format("02.01.2006"))
	return subject, m.Text
}

// SMTPMailer verschickt E-Mails via SMTP (REQ-054).
//
// Modi (NOTIFY_SMTP_MODE):
//   - "off":      Klartext-Dial (lokaler Relay ohne TLS, z. B. mailcow-Backend)
//   - "starttls": Klartext-Dial + STARTTLS-Upgrade (Port 587, Default)
//   - "tls":      implizites TLS via tls.Dial (Port 465)
//
// Auth: smtp.PlainAuth, wenn Username gesetzt. Die Stdlib verweigert
// Credentials über unverschlüsselten Verbindungen (außer localhost) —
// "off" + fremder Host + User schlägt also sicher fehl statt Klartext zu
// leaken.
type SMTPMailer struct {
	Host     string
	Port     int
	Username string
	Password string
	Mode     string
}

// Compile-Check: SMTPMailer implementiert den Mailer-Port.
var _ Mailer = (*SMTPMailer)(nil)

// NewSMTPMailer erzeugt einen SMTP-Mailer.
func NewSMTPMailer(host string, port int, username, password, mode string) *SMTPMailer {
	return &SMTPMailer{Host: host, Port: port, Username: username, Password: password, Mode: mode}
}

// SendMail verbindet sich mit dem SMTP-Server und verschickt die Mail.
func (m *SMTPMailer) SendMail(from string, to []string, subject, body string) error {
	addr := net.JoinHostPort(m.Host, strconv.Itoa(m.Port))

	var conn net.Conn
	var err error
	if m.Mode == "tls" {
		conn, err = tls.Dial("tcp", addr, &tls.Config{ServerName: m.Host})
	} else {
		conn, err = net.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("smtp: dial %s: %w", addr, err)
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return fmt.Errorf("smtp: client: %w", err)
	}
	defer c.Quit()

	if m.Mode == "starttls" {
		if err := c.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
			return fmt.Errorf("smtp: starttls: %w", err)
		}
	}
	if m.Username != "" {
		auth := smtp.PlainAuth("", m.Username, m.Password, m.Host)
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("smtp: auth: %w", err)
		}
	}
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("smtp: mail from: %w", err)
	}
	for _, rcpt := range to {
		if err := c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp: rcpt %s: %w", rcpt, err)
		}
	}
	wc, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}
	msg := buildMIME(from, to, subject, body, time.Now())
	if _, err := wc.Write(msg); err != nil {
		return fmt.Errorf("smtp: write: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp: close data: %w", err)
	}
	return nil
}

// buildMIME baut die RFC-822-Nachricht (pure; Date kommt als Parameter für
// Tests). Der Subject wird per mime.BEncoding codiert (RFC 2047 — Umlaute
// sicher); reine ASCII-Strings lässt die Stdlib unverändert.
func buildMIME(from string, to []string, subject, body string, now time.Time) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(to, ", "))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.BEncoding.Encode("utf-8", subject))
	fmt.Fprintf(&b, "Date: %s\r\n", now.Format(time.RFC1123Z))
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(body)
	return b.Bytes()
}
