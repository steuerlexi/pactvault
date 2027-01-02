# PactVault — Requirements

Status: **Freigegeben** (Dialog 2026-12-31). Quelle der Wahrheit gegen Chat-Drift.
Jedes Requirement hat eine ID für Traceability (→ `docs/design.md`, `STORIES.md`).

## Legende
- **M** = Muss (v1), **S** = Soll (v1, nachrangig), **K** = Kann (vielleicht später)

---

## 1. Daten & CRUD

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-001 | M | Ein Contract hat die Felder: `name` (spflicht), `category` (spflicht), `provider` (opt), `cost` (pflicht, > 0), `cycle` (pflicht, Enum), `next_payment` (opt, Datum ISO), `logo` (opt), `url` (opt), `details` (opt, Markdown), `status` (pflicht, Enum). |
| REQ-002 | M | `cycle`-Enum: `monatlich`, `vierteljaehrlich`, `halbjahrlich`, `jaehrlich`. |
| REQ-003 | M | `status`-Enum: `active`, `cancelled`, `pending`. |
| REQ-004 | M | Contract anlegen → wird in SQLite persistiert. |
| REQ-005 | M | Einzelnen Contract lesen; Liste aller Contracts mit Filtern. |
| REQ-006 | M | Contract aktualisieren. |
| REQ-007 | M | Contract löschen (UI mit Bestätigung). |
| REQ-008 | M | Validierung: Pflichtfelder, `cost > 0`, gültige Enums, gültiges Datumsformat. Ungültige Eingabe → HTTP 400 mit klarer Fehlermeldung. |

## 2. Kategorien

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-010 | M | Standard-Kategorien mit Icon + Farbe: Versicherung, Streaming, Cloud & IT, Wohnen, Mobilität, Finanzen, Abo, Sonstiges. |
| REQ-011 | S | Benutzerdefinierte Kategorien anlegen (Name + Icon + Farbe), persistiert. |
| REQ-012 | M | Filtern von Contracts nach Kategorie. |

## 3. Filter & Suche

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-013 | M | Filter nach Status. |
| REQ-014 | M | Freitext-Suche über `name` und `provider`. |

## 4. UI (Svelte-SPA)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-020 | M | Grid-Ansicht mit Kacheln: Logo, Name, Anbieter, Kosten, Zyklus, nächste Fälligkeit, Status-Indikator. |
| REQ-021 | M | Detail-Ansicht: Hero (Logo) + Meta-Grid + Markdown-gerenderte `details` + Aktion Buttons (Bearbeiten/Löschen/URL). |
| REQ-022 | M | Anlegen/Bearbeiten als Formular, beim Bearbeiten vorausgefüllt. |
| REQ-023 | M | Summary-Leiste: Zähler aktiv/gekündigt + **Monats-Gesamtkosten** (normiert). |
| REQ-024 | M | i18n: Deutsch (Standard) + Englisch, umschaltbar und persistiert (localStorage). |
| REQ-025 | M | Dark Mode: automatisch nach System + manueller Toggle. |
| REQ-026 | S | Responsive Layout (Mobile → Desktop). |

## 5. Kostenberechnung

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-030 | M | Zyklus-Monats-Normierung: monatlich=`cost`, vierteljährlich=`cost/3`, halbjährlich=`cost/6`, jährlich=`cost/12`. |
| REQ-031 | M | Monatssumme = Summe der normierten Kosten aller **aktiven** Contracts. |

## 6. Auth

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-040 | M | Single-User-Login per Passwort. Passwort liegt als bcrypt-Hash vor (Env `PACTVAULT_PASSWORD_HASH`). |
| REQ-041 | M | Session über `httpOnly` + `Secure` + `SameSite=Lax` Cookie; Logout entfernt sie. |
| REQ-042 | M | Alle API-Endpunkte außer `/healthz` und Login erfordern eine gültige Session. |

## 7. Fälligkeitserinnerungen

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-050 | M | Hintergrund-Scheduler prüft aktive Contracts, deren `next_payment` innerhalb `REMINDER_DAYS` (Default 3) liegt. |
| REQ-051 | M | Benachrichtigung über konfigurierbare Kanäle: **Webhook**, **Telegram**. Nicht konfigurierte Kanäle werden übersprungen (kein Fehler). |
| REQ-052 | M | Reminder-Logik ist mit `FakeClock` testbar (keine echte Zeitabhängigkeit im Core). |
| REQ-053 | S | Idempotenz: kein doppelter Reminder für denselben Contract am selben Tag (`last_reminder_date`). |
| REQ-054 | M | E-Mail-Notifier (SMTP): verschickt Erinnerungsmails via SMTP, wenn konfiguriert (`NOTIFY_SMTP_HOST` gesetzt). Nicht konfigurierte Kanäle werden übersprungen (REQ-051-Muster). |

## 8. Statistiken

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-060 | M | Monats-Gesamtkosten (normiert, nur aktive). |
| REQ-061 | M | Kostenaufschlüsselung pro Kategorie. |
| REQ-062 | S | Zahlungsprognose: für die nächsten N Monate (Default 6) — welche aktiven Verträge fallen in welchem Monat fällig + Monatssumme (Cash-Flow-Trend). |

## 9. Import / Export

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-070 | M | Export aller Contracts als JSON oder CSV. |
| REQ-071 | M | Import aus JSON oder CSV; Fehler pro Zeile melden, ganzer Import scheitert nicht an einer einzelnen kaputten Zeile. |

## 10. Betrieb & Deployment

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-080 | M | Docker-Image (Multi-Stage), Single Binary, SQLite in einem Volume. |
| REQ-081 | M | Konfiguration über Env-Variablen (siehe `AGENTS.md`). |
| REQ-082 | M | Health-Endpoint `/healthz`. |
| REQ-083 | M | Daten überleben Neustarts (SQLite im Volume). |

## 11. Qualität & Architektur

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-090 | M | `internal/core/` hat keine IO-/Framework-Imports; `internal/adapters/` sind dünne Wrapper. |
| REQ-091 | M | Fake-Interfaces für jede externe Abhängigkeit (`FakeContractRepo`, `FakeNotifier`, `FakeClock`, `FakeSessionStore`). |
| REQ-092 | M | Tests-first: `go test ./...` grün **ohne** echte DB/Netzwerk/Uhr. |
## 12. Vertrag-Attribute (Phase I)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-093 | M | Verträge haben eine geordnete Liste freier Attribute (`Schlüssel`, `Typ` ∈ {text, number, date}, `Wert`), maximal 20 pro Vertrag. |
| REQ-094 | M | Attribute werden in `core/` validiert: Schlüssel ≤ 40 und Wert ≤ 200 Zeichen (beide nicht leer), gültiger Typ, number-Wert als Zahl parsebar, date-Wert als `YYYY-MM-DD`, keine Doppel-Schlüssel (case-insensitiv) im selben Vertrag. |
| REQ-095 | M | Duplikat-Hinweis: Die Detail-Ansicht listet andere **aktive** Verträge, die dasselbe Attribut (Schlüssel case-insensitiv; Wert typsensitiv normalisiert: text case-insensitiv, number als Zahl, date exakt) teilen. |
| REQ-096 | M | Vertragsformular: Attribut-Editor mit Typ-Wahl, Schlüsseleingabe inkl. Auto-Vorschlägen bereits bekannter Schlüssel und typ-gerechter Werteingabe. |
| REQ-097 | M | JSON-Export/-Import enthält Attribute; CSV bleibt unverändert (keine Attribut-Spalten, dokumentiert). |
| REQ-098 | M | Bestandsdaten bleiben kompatibel: vorhandene Verträge haben leere Attribute; Migration ist idempotent. |

## 13. App-Update — APK-Download über GitHub (Phase F-04)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-099 | M | Der Update-Check (F-03) wertet die Assets des neuesten GitHub-Releases aus und stellt die APK-Download-URL bereit: das `.apk`-Asset (Endung case-insensitiv) mit Download-URL, bei mehreren nach Nameshalt „PactVault" bevorzugt. |
| REQ-100 | M | Banner und Einstellungen zeigen bei verfügbarem Update einen „APK laden"-Button, der den APK-Download im System-Browser (Android) bzw. im neuen Tab (Web) öffnet. Gibt es in der Release kein APK-Asset, greift der Fallback auf die Release-Seite. |

## 14. Vertrag-UX — direkt editierbar + Markdown-Editor (Phase J-01)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-101 | M | Ein Klick auf eine Vertrags-Kachel öffnet den Vertrag **direkt editierbar** (alle Felder inklusive Details im Editor-Zustand); es gibt keinen separaten read-only-Detail-Schritt und keinen großen „Bearbeiten"-Button mehr. Das Löschen bleibt möglich, ist aber eine dezente Icon-Ikone im Header (mit Rückfrage). |
| REQ-102 | M | Das Details-Feld ist ein **Markdown-Editor mit Live-Vorschau** (Text links, gerenderte Vorschau rechts; auf schmalen Screens gestapelt) inkl. Toolbar (Überschrift, Fett, Kursiv, Liste, Zitat, Code, Link). Die Toolbar-Transformationen sind pure Funktionen und unit-testbar. |

## 15. E-Mail-Notifier (Phase K-01)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-103 | M | SMTP-Konfiguration per Env: `NOTIFY_SMTP_HOST`, `NOTIFY_SMTP_PORT` (Default 587), `NOTIFY_SMTP_USER`, `NOTIFY_SMTP_PASS`, `NOTIFY_SMTP_FROM`, `NOTIFY_SMTP_TO` (kommagetrennt), `NOTIFY_SMTP_MODE` (`starttls` Default \| `tls` \| `off`). Ungültige Port-/Mode-Werte → Startfehler; bei gesetzttem HOST sind FROM und TO Pflicht. |
| REQ-104 | M | Mail-Inhalt: Betreff `PactVault: <Name> - fällig am <TT.MM.JJJJ>` (MIME-codiert, Umlaut-sicher), Body = Reminder-Text (`core.Message.Text`, identisch zu Telegram/Webhook), `text/plain; charset=utf-8`. Der Notifier ist mit einem `FakeMailer` testbar (kein echter SMTP-Server nötig). |

## 16. Kündigungsfrist (Phase L-01)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-105 | M | Verträge haben eine optionale Kündigungsfrist `notice_months` (Monate): `0` = nicht gesetzt (Default, Bestandsdaten bleiben kompatibel), sonst `1–24`. Validierung in `core/`; Migration idempotent. |
| REQ-106 | M | Kündigungs-Deadline = `next_payment − notice_months` (pure Core-Funktion, nur wenn beide Werte gesetzt sind — Annahme: `next_payment` ist der nächste Verlängerungstermin). Das Formular zeigt eine Live-Vorschau „kündbar bis", die Kachel die Deadline, sobald sie gesetzt ist. |
| REQ-107 | M | Kündigungs-Erinnerung: Env `REMINDER_CANCELLATION_DAYS` (Default `14`, ungültig → Startfehler). Der Scheduler prüft unabhängig von der Zahlungserinnerung mit eigener Idempotenz (`last_cancellation_reminder_date`), nutzt dieselbe Notifier-Kette; `Message.DueDate` = Deadline, Meldungstext nennt sie. |

## 17. Globaler Duplikat-Report (Phase L-02)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-108 | M | `GET /api/duplicates` gruppiert **alle aktiven** Verträge nach geteilten Attributen — gleiche Matching-Regeln wie REQ-095 (Schlüssel case-insensitiv; Wert typsensitiv normalisiert: text case-insensitiv, number als Zahl, datum exakt; Typ muss übereinstimmen). Gruppen mit weniger als 2 Contracts entfallen; determinierte Sortierung (Schlüssel → Typ → normalisierter Wert → Contract-ID). |
| REQ-109 | M | Frontend: Nav-Punkt „Duplikate" zeigt die Gruppen (Attribut + Contracts mit Link in den Editier-View); leerer Zustand bei keinen Duplikaten. Der bestehende Pro-Vertrag-Hinweis (REQ-095) bleibt unverändert. |

## 18. Google Kalender Integration (Phase M)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-110 | M | Pure Core-Logik: pro **aktivem** Vertrag mit `next_payment` genau ein Zahlungs-Event (Ganztags-Event am `next_payment`-Datum) und — falls `notice_months` gesetzt — ein Kündigungs-Event an der Deadline (REQ-105). Gekündigte Verträge und Termine ohne Datum werden übersprungen. Determinierte Reihenfolge (Datum → Contract-ID). |
| REQ-111 | M | Idempotente Reconciliation: Mapping (Contract-ID + Event-Art) → Google-Event-ID. Vergleich Soll-Ist ergibt `{Create, Update, Delete}`-Operationen; ein wiederholter Sync dupliziert nichts und behält Event-IDs (und damit Kalender-Erinnerungen). |
| REQ-112 | M | Google-Adapter über Service Account (Env `GOOGLE_SERVICE_ACCOUNT_FILE` als JSON-Datei-Pfad oder `GOOGLE_SERVICE_ACCOUNT_JSON` inline; `GOOGLE_CALENDAR_ID`, Default `primary`; leer = Integration deaktiviert). Nur ausgehende Schreibzugriffe; Events sind ganztägig (Titel/Description nach Design §22). |
| REQ-113 | M | Sync-Trigger: (a) stündlicher Scheduler-Hook, (b) bei Vertrags-Create/Update/Delete ein asynchroner Best-Effort-Sync, (c) manuell `POST /api/calendar/sync` (authentifiziert, liefert Sync-Ergebnis). Fehler werden geloggt, sabotieren nie den API-Request. |
| REQ-114 | M | Frontend: Abschnitt „Google Kalender" in den Einstellungen — Status (konfiguriert ja/nein, letzter Sync-Zeitpunkt + Ergebnis), Button „Jetzt synchronisieren", kurze Einrichtungs-Anleitung (Service Account + Kalender freigeben). |

## 19. Dateianhänge (Phase N)

| ID | Prio | Requirement |
|----|------|-------------|
| REQ-115 | M | Anhänge an Verträgen: `Attachment{ID, ContractID, Filename, StoredName, ContentType, Size, CreatedAt}`. Pro Vertrag maximal **20** Anhänge; pro Datei maximal `PACTVAULT_MAX_UPLOAD_MB` (Default **25**, ungültig → Startfehler). Alle Dateitypen erlaubt; nur Name/Größe/Anzahl werden geprüft. |
| REQ-116 | M | Speicherung: Dateien liegen außer der DB unter `<DB-Verzeichnis>/attachments/` (Container: `/data/attachments/`), Storage-Name ist immer eine **UUID** mit sicherer Extension — der Originalname wird nie als Pfadkomponente übernommen (kein Path-Traversal). Metadaten in SQLite-Tabelle `attachments` (idempotente Migration). |
| REQ-117 | M | API (alle authentifiziert): `POST /api/contracts/{id}/attachments` (multipart, Feld `file`; 404 unbekannter Vertrag, 409 Anzahl-Limit, 413 Größen-Limit), `GET /api/contracts/{id}/attachments` (Liste), `GET /api/attachments/{id}` (Download mit `Content-Disposition` + Originalname), `DELETE /api/attachments/{id}` (204; entfernt DB-Eintrag **und** Datei). |
| REQ-118 | M | Kaskade: Das Löschen eines Vertrags entfernt alle seine Anhänge (DB + Dateien). Der JSON/CSV-Export bleibt unverändert (Anhänge werden **nicht** exportiert). |
| REQ-119 | M | Frontend: Abschnitt „Anhänge" im Vertrag-Formular (Liste mit Name/Größe, Upload, Löschen mit Rückfrage; bei noch nicht gespeicherten Verträgen deaktiviert, auto-upload nach dem ersten Speichern). 📎-Badge mit Anzahl auf der Kachel, wenn Anhänge existieren. |
