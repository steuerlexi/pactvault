# Story K-01 — E-Mail-Notifier (SMTP) für Fälligkeitserinnerungen

Status: Erledigt
Traceability: REQ-054, REQ-103, REQ-104 → Design §19

## Definition
Die App soll Fälligkeitserinnerungen auch per **E-Mail** versenden können —
als dritten Kanal neben Webhook und Telegram. Konfiguration ausschließlich
per Env-Variablen (Konsistenz mit `NOTIFY_TELEGRAM_*`/`NOTIFY_WEBHOOK_URL`),
TLS-Modus flexibel wählbar (`starttls`/`tls`/`off`), da der SMTP-Server noch
offen ist. Kein Frontend, keine UI, keine neue Dependency.

## Entwicklungsziel
- `notify.EmailNotifier` implements `core.Notifier` und verschickt dieselbe
  Reminder-Message (`core.Message.Text`) wie Telegram/Webhook.
- SMTP-Transport hinter `Mailer`-Interface + `FakeMailer` — Tests laufen ohne
  echten SMTP-Server.
- Betreff `PactVault: <Name> - fällig am <TT.MM.JJJJ>`, MIME-codiert
  (Umlaute sicher); Body `text/plain; charset=utf-8`.
- Config: `NOTIFY_SMTP_HOST/PORT/USER/PASS/FROM/TO/MODE` mit Validierung
  (Startfehler bei ungültigen Werten; HOST ohne FROM/TO → Fehler).
- Wiring in `cmd/pactvault/main.go`: Notifier nur anlegen, wenn HOST gesetzt.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/adapters/notify/email.go`: `Mailer`-Interface,
      `EmailNotifier` (Notifier-Impl, delegiert an Mailer),
      `SMTPMailer` (net/smtp + crypto/tls, Modi off/starttls/tls,
      PlainAuth wenn USER gesetzt), pure Funktionen `buildEmailMessage` +
      `buildMIME` (Date als Parameter)
- [x] `internal/adapters/notify/fakes.go`: `FakeMailer` (recordt
      `Calls []SentMail`, `Err`-Injection) — Compile-Check
      `Mailer`-Interface
- [x] `internal/adapters/notify/email_test.go`: Betreff-Format (ASCII uncodiert,
      Umlaut codiert + Decodiert-Gegenprobe), Body = Text, Notify via
      FakeMailer (from/to/subject/body), Error-Propagation, buildMIME-Header
- [x] `internal/adapters/config/config.go`: 7 neue Felder
      (`NotifySMTPHost/Port/User/Pass/From/To/Mode`), Validierung in `Load()`
      (Port 1–65535 Default 587; Mode ∈ {off,starttls,tls} Default starttls;
      HOST ⇒ FROM+TO Pflicht), `Config.SMTPRecipients()` (KOMMA-Parsing)
- [x] `internal/adapters/config/config_test.go`: Defaults, ungültiger Port,
      ungültiger Mode, HOST ohne FROM/TO, SMTPRecipients-Parsing
- [x] `cmd/pactvault/main.go`: Wiring (HOST gesetzt → EmailNotifier an Kette)
- [x] Doku: `docs/requirements.md` (REQ-054 aktiv, REQ-103/104 neu),
      `docs/design.md` (§19 + Kette + Test-Strategie), `STORIES.md` (Phase K),
      `.env.example` + `docker-compose.yml` + `README.md` (Env-Tabelle)

## Akzeptanzkriterien (prüft QA-Manager)
- [x] Bei gesetzttem `NOTIFY_SMTP_HOST` verschickt der Scheduler Erinnerungen
      per SMTP (gleicher Text wie Telegram/Webhook).
- [x] Nicht konfiguriert (HOST leer) → kein Notifier, kein Fehler, Scheduler
      unverändert (REQ-051-Muster).
- [x] Umlautige Betreff-Zeilen sind MIME-codiert und dekodieren korrekt
      zurück (RFC 2047).
- [x] Ungültige `NOTIFY_SMTP_PORT`/`NOTIFY_SMTP_MODE` → Startfehler mit
      klarer Meldung; HOST ohne FROM/TO → Startfehler.
- [x] Alle Tests grün **ohne** echten SMTP-Server (FakeMailer).
- [x] QA-Gate: `gofmt -l .` leer, `go vet`, `go test ./...`, `npm test`,
      `npm run build` — alle grün.

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- `TestBuildEmailMessage` — Betreff-Format (roh: `PactVault: <Name> - fällig am <TT.MM.JJJJ>`, Umlaute erhalten) + Body = `m.Text`
- `TestBuildMIME` — Subject-MIME-Encoding (decode-Gegenprobe via `mime.WordDecoder`) + Header (From/To/Date/Content-Type) + Body + Date aus Parameter
- `TestEmailNotifierNotify` — FakeMailer recordiert from/to/subject/body
- `TestEmailNotifierNotifyError` — Mailer-Fehler wird propagiert
- `TestConfigSMTPDefaults` — Port 587, Mode starttls
- `TestConfigSMTPInvalidPort` / `TestConfigSMTPInvalidMode` — Fehler
- `TestConfigSMTPHostRequiresFromTo` — Fehler wenn HOST ohne FROM oder TO
- `TestConfigSMTPRecipients` — Kommagetrenntes Parsing + Trim + leere raus