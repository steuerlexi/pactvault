package notify

// FakeMailer ist ein Fake-Mailer für Tests (REQ-104; Muster: core/fakes).
// Er recordt alle SendMail-Aufrufe in-memory, ohne Netzwerk zu öffnen —
// Tests für den E-Mail-Notifier laufen ohne echten SMTP-Server.
type FakeMailer struct {
	Calls []SentMail
	Err   error // wenn gesetzt, gibt SendMail diesen Fehler zurück
}

// SentMail recordt einen einzelnen Versandaufruf.
type SentMail struct {
	From    string
	To      []string
	Subject string
	Body    string
}

// Compile-Check: FakeMailer implementiert den Mailer-Port.
var _ Mailer = (*FakeMailer)(nil)

// SendMail recordt den Aufruf (oder gibt Err zurück).
func (f *FakeMailer) SendMail(from string, to []string, subject, body string) error {
	if f.Err != nil {
		return f.Err
	}
	f.Calls = append(f.Calls, SentMail{From: from, To: to, Subject: subject, Body: body})
	return nil
}
