# Google Kalender Integration — Einrichtung

PactVault überträgt **Zahlungsfälligkeiten** (`next_payment`) und
**Kündigungs-Deadlines** (aus `notice_months`) als Ganztags-Events in einen
Google Kalender. Die Anbindung läuft über einen **Service Account** — nur
ausgehende API-Aufrufe, kein Login-Flow, keine Token-Expiry, funktioniert
auch im LAN ohne HTTPS.

## So funktioniert der Sync

- **Automatisch:** stündlich + sofort bei jeder Vertrags-Änderung
  (Anlegen/Bearbeiten/Löschen).
- **Manuell:** Einstellungen → Google Kalender → „Jetzt synchronisieren".
- **Idempotent:** jedes Event hat eine feste ID (Mapping in der Datenbank) —
  mehrfacher Sync dupliziert nichts und behält Erinnerungen.
- Gelöschte oder gekündigte Verträge entfernen ihre Events wieder.

## Schritt 1 — Google-Cloud-Projekt vorbereiten

1. [Google Cloud Console](https://console.cloud.google.com) öffnen →
   ein Projekt anlegen (oder bestehendes nutzen).
2. **APIs & Dienste → Bibliothek** → „Google Calendar API" suchen →
   **Aktivieren**.

## Schritt 2 — Service Account + JSON-Schlüssel

1. **IAM & Verwaltung → Dienstkonten → Dienstkonto erstellen**.
   Name egal (z. B. `pactvault`), keine Rollen nötig.
2. Beim Dienstkonto → **Schlüssel → Schlüssel hinzufügen → JSON**.
   Es lädt eine Datei wie `pactvault-abc123.json` herunter.
3. Die **Dienstkonto-E-Mail** notieren, sie sieht so aus:
   `pactvault@projekt-123.iam.gserviceaccount.com`

## Schritt 3 — Kalender freigeben

1. [Google Kalender](https://calendar.google.com) öffnen →
   beim Zielkalender (z. B. „Feiertage" oder einen eigenen
   „PactVault"-Kalender) → **Einstellungen**.
2. **Für bestimmte Personen freigeben** → die Dienstkonto-E-Mail aus
   Schritt 2 eintragen → Berechtigung **„Alle Ereignisse bearbeiten"**
   (nicht nur „Nur lesen"!).
3. Die **Kalender-ID** steht unter „Kalender-ID" im selben Dialog.
   Tipp: `primary` (der private Kalender) lässt sich einem Dienstkonto
   oft nicht freigeben — am besten einen **eigenen Kalender** („PactVault")
   anlegen und nach Schritt 3 freigeben; dessen ID dann in
   `GOOGLE_CALENDAR_ID` eintragen.

## Schritt 4 — PactVault konfigurieren

Variante A — **Datei** (empfohlen):

```bash
# Schlüssel ins Daten-Volume legen
docker compose cp pactvault-abc123.json pactvault:/data/google-key.json
```

```env
# .env
GOOGLE_SERVICE_ACCOUNT_FILE=/data/google-key.json
GOOGLE_CALENDAR_ID=primary   # oder die Kalender-ID aus Schritt 3
# optional: CALENDAR_REMINDER_DAYS=0,1440  (am Termin + 1 Tag vorher)
```

Variante B — **inline** (ohne Datei):

```env
GOOGLE_SERVICE_ACCOUNT_JSON='{"type":"service_account","project_id":"…",…}'
```

Danach: `docker compose up -d` (neu erstellen) und im UI unter
**Einstellungen → Google Kalender** auf „Jetzt synchronisieren" klicken.

## Troubleshooting

| Symptom | Ursache / Lösung |
|---------|------------------|
| Button meldet 503 | Env-Variablen fehlen — `GOOGLE_SERVICE_ACCOUNT_FILE` oder `…_JSON` setzen und Container neu erstellen |
| Sync-Fehler „notFound" | Kalender nicht (richtig) mit der Dienstkonto-E-Mail geteilt — Schritt 3, Berechtigung „Alle Ereignisse bearbeiten" |
| Events tauchen doppelt auf | Should-not-happen (Mapping in `calendar_sync`); falls doch: Tabelle `calendar_sync` in der DB leeren und neu syncen |
| Ereignisse ohne Erinnerung | `CALENDAR_REMINDER_DAYS` setzen (Minuten vor Termin) oder Erinnerung im Google Kalender als Standard hinterlegen |

## Was wird übertragen?

Pro **aktivem** Vertrag mit Fälligkeitsdatum:

- **Zahlungs-Event** am `next_payment`-Datum:
  `PactVault: <Name> — fällig am TT.MM.JJJJ`
- **Kündigungs-Event** (nur mit `notice_months`):
  `PactVault: <Name> — kündbar bis TT.MM.JJJJ`

Beschreibung enthält Anbieter, monatliche Kosten, Kategorie und URL.
Gekündigte Verträge erzeugen keine Events; bestehende werden beim
Kündigen/Löschen wieder entfernt.