# Story N-03 — Frontend + Doku

Status: Erledigt
Traceability: REQ-119 → Design §23 (Frontend)

## Definition
UI für Anhänge im Vertrag-Formular (Liste, Upload, Löschen) + 📎-Badge
auf der Kachel + Doku (README, .env.example, Guide).

## Entwicklungsziel
Nutzer kann Anhänge an bestehende und (nach erstem Speichern) an neue
Verträge anhängen, herunterladen und löschen; Badges zeigen die Anzahl.

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [ ] `web/src/lib/api.js` — `listAttachments`, `uploadAttachment` (FormData), `deleteAttachment`, `attachmentDownloadURL`
- [ ] `web/src/lib/views/ContractForm.svelte` — Abschnitt „Anhänge" (Liste + Upload + Löschen mit confirm(); bei unsaved deaktiviert + Auto-Upload nach Save)
- [ ] `web/src/lib/views/ContractTile.svelte` + `Home.svelte` — 📎-Badge aus `attachment_count`
- [ ] `README.md` + `.env.example` — `PACTVAULT_MAX_UPLOAD_MB` dokumentieren; Anhang-Feature in Featureliste
- [ ] `docs/guide/` — kein eigener Guide nötig (Feature ist self-explanatory); kurzer Abschnitt in README suffit → README-Abschnitt „Anhänge"

## Akzeptanzkriterien (prüft QA-Manager)
- [ ] Formular: Abschnitt erscheint nur für gespeicherte Verträge funktionsfähig; Upload zeigt Fortschritt/Fehler; Löschen fragt nach
- [ ] Nach `createContract` (neu) wird die ID übernommen und ein vorher gewähltes File automatisch hochgeladen
- [ ] Kachel zeigt 📎 nur wenn `attachment_count > 0`
- [ ] Download-Link öffnet die Datei (Cookie-/Token-Auth wie bisher)
- [ ] Doku: README-Featureliste + Env-Tabelle nennen das Feature bzw. die Variable
- [ ] `npm test` grün, `npm run build` grün, `web/dist/index.html` committet
- [ ] `go test ./...` grün (Regression), QA-Gate komplett

## Testkriterien (müssen VOR Implementierung existieren — mit Fake, ohne externe Systeme)
- [ ] Bestehende Web-Tests bleiben grün (22/22)
- [ ] Manueller Regressionslauf API 35/35 + E2E 55/55 nach Merge (QA)
- [ ] `go test ./...` grün