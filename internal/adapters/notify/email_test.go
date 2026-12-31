// Tests für den E-Mail-Notifier (K-01, REQ-054/REQ-103/REQ-104).
// Alle Tests laufen mit FakeMailer — kein echter SMTP-Server nötig.
package notify

import (
	"context"
	"errors"
	"mime"
	"strings"
	"testing"
	"time"

	"github.com/steuerlexi/pactvault/internal/core"
)

// testMessage baut eine Beispiel-Erinnerung mit Umlaut im Namen.
func testMessage(name string, due time.Time, text string) core.Message {
	return core.Message{
		Contract: core.Contract{Name: name, Category: "Streaming", Cost: 9.99},
		DueDate:  due,
		Text:     text,
	}
}

// TestBuildEmailMessage: Betreff-Format (roh, Umlaute erhalten) + Body = Text.
func TestBuildEmailMessage(t *testing.T) {
	due := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	m := testMessage("Münze+", due, "PactVault: Münze+ ist am 15.01.2027 fällig")

	subject, body := buildEmailMessage(m)

	if want := "PactVault: Münze+ - fällig am 15.01.2027"; subject != want {
		t.Errorf("subject = %q, want %q", subject, want)
	}
	if body != m.Text {
		t.Errorf("body = %q, want %q", body, m.Text)
	}
}

// TestBuildMIME: Subject wird MIME-codiert (decode-Gegenprobe), Header und
// Body sitzen, Date kommt aus dem Parameter (pure).
func TestBuildMIME(t *testing.T) {
	now := time.Date(2027, 1, 10, 8, 30, 0, 0, time.UTC)
	rawSubject := "PactVault: Münze - fällig am 15.01.2027"

	msg := string(buildMIME("pv@example.com", []string{"ich@example.com", "du@example.com"}, rawSubject, "hallo welt", now))

	lines := strings.Split(msg, "\r\n")
	header := map[string]string{}
	for _, l := range lines {
		if i := strings.Index(l, ": "); i > 0 {
			header[l[:i]] = l[i+2:]
		}
	}

	if header["From"] != "pv@example.com" {
		t.Errorf("From = %q", header["From"])
	}
	if header["To"] != "ich@example.com, du@example.com" {
		t.Errorf("To = %q", header["To"])
	}
	if header["Content-Type"] != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q", header["Content-Type"])
	}
	if header["Date"] != now.Format(time.RFC1123Z) {
		t.Errorf("Date = %q, want %q", header["Date"], now.Format(time.RFC1123Z))
	}

	// Subject muss codiert sein (Umlaut) und per WordDecoder zurückdecodebar.
	subj := header["Subject"]
	if !strings.HasPrefix(subj, "=?") {
		t.Fatalf("Subject nicht MIME-codiert: %q", subj)
	}
	var wd mime.WordDecoder
	decoded, err := wd.DecodeHeader(subj)
	if err != nil {
		t.Fatalf("decode subject: %v", err)
	}
	if decoded != rawSubject {
		t.Errorf("decoded subject = %q, want %q", decoded, rawSubject)
	}

	// Body steht nach der leeren Trennzeile.
	parts := strings.SplitN(msg, "\r\n\r\n", 2)
	if len(parts) != 2 || parts[1] != "hallo welt" {
		t.Errorf("body = %q, want %q", msg, "hallo welt")
	}
}

// TestEmailNotifierNotify: EmailNotifier delegiert an den Mailer —
// from/to/subject/body werden recordiert (raw subject, codiert erst der Transport).
func TestEmailNotifierNotify(t *testing.T) {
	fm := &FakeMailer{}
	n := NewEmailNotifier(fm, "pv@example.com", []string{"ich@example.com", "du@example.com"})

	due := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	m := testMessage("Netflix", due, "erinnerungstext")

	if err := n.Notify(context.Background(), m); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if len(fm.Calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(fm.Calls))
	}
	call := fm.Calls[0]
	if call.From != "pv@example.com" {
		t.Errorf("from = %q", call.From)
	}
	if len(call.To) != 2 || call.To[0] != "ich@example.com" || call.To[1] != "du@example.com" {
		t.Errorf("to = %v", call.To)
	}
	if want := "PactVault: Netflix - fällig am 15.01.2027"; call.Subject != want {
		t.Errorf("subject = %q, want %q", call.Subject, want)
	}
	if call.Body != "erinnerungstext" {
		t.Errorf("body = %q", call.Body)
	}
}

// TestEmailNotifierNotifyError: Fehler des Mailers werden propagiert
// (der Scheduler loggt sie und fährt mit den anderen Sendern fort).
func TestEmailNotifierNotifyError(t *testing.T) {
	fm := &FakeMailer{Err: errors.New("smtp kaputt")}
	n := NewEmailNotifier(fm, "a@b.de", []string{"c@d.de"})

	err := n.Notify(context.Background(), testMessage("X", time.Now(), "text"))
	if err == nil {
		t.Fatal("erwarteter Fehler, bekam nil")
	}
	if err.Error() != "smtp kaputt" {
		t.Errorf("err = %v", err)
	}
}
