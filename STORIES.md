# PactVault — Story-Index

Status-Workflow: `Geplant → In Arbeit → Erledigt`.
Jede Story = eigener Branch `feature/<id>-<slug>`, **Tests zuerst**, QA-Gate vor Merge.

- Template: [`docs/stories/_template.md`](docs/stories/_template.md)
- Requirements: [`docs/requirements.md`](docs/requirements.md) · Design: [`docs/design.md`](docs/design.md)

## Phasen & Stories

### Phase A — Foundation (sequenziell, Basis)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| A-01 | Projekt-Scaffold & Tooling | Erledigt | — |
| A-02 | Core-Domänenmodell + Ports + Fakes | Erledigt | A-01 |
| A-03 | SQLite-Adapter (Repos + Migration) | Erledigt | A-02 |
| A-04 | HTTP-Skeleton + Config + Health | Erledigt | A-02 |

### Phase B — Kern (nach A, teils parallel)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| B-01 | Auth (bcrypt, Session, Login/Logout, Middleware) | Erledigt | A-04 |
| B-02 | Contract-CRUD-API | Erledigt | A-03, B-01 |
| B-03 | Kategorie- & Filter-API | Erledigt | A-03, B-01 |
| B-04 | Cost/Summary-Core + Endpoint | Erledigt | A-02, B-01 |

### Phase C — Frontend (parallel zu B, sobald API-Vertrag steht)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| C-01 | SPA-Skeleton + Router + API-Client + go:embed | Erledigt | B-02 (Vertrag) |
| C-02 | Grid + Kategorie/Status-Filter + Suche | Erledigt | C-01 |
| C-03 | Detail-Ansicht + Markdown | Erledigt | C-01 |
| C-04 | Anlegen/Bearbeiten-Formular | Erledigt | C-01, B-02 |
| C-05 | i18n + Dark Mode + Summary-Leiste | Erledigt | C-01 |

### Phase D — Extras
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| D-01 | Statistiken (Core + API + Frontend) | Erledigt | B-04, C-01 |
| D-02 | Import/Export (CSV + JSON) | Erledigt | B-02 |
| D-03 | Reminder-Scheduler + Notifier | Erledigt | A-03, B-01 |

### Phase E — Deploy & Polish
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| E-01 | Docker-Multi-Stage + Compose + Doku | Erledigt | alle |

### Phase F — Mobil (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| F-01 | Android-APK (Capacitor) + Token-Auth/CORS | Erledigt | E-01 |
| F-02 | Android Safe Area + Nav-Overflow | Erledigt | F-01 |
| F-03 | Update-Check (GitHub-Releases) | Erledigt | F-01 |
| F-04 | APK-Update: direkter Download aus dem GitHub-Release | Erledigt | F-03 |

### Phase G — Integration (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| G-01 | MCP-Zugriff auf den Server (/mcp) | Erledigt | E-01 |
| G-02 | OIDC-Login (generisch, Docker-Env) | Erledigt | E-01 |

### Phase H — UX (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| H-01 | Iconify-Icons (Picker + Rendering) | Erledigt | E-01 |

### Phase I — Vertrag-Attribute (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| I-01 | Vertrag-Attribute: Backend (Core + Persistenz + API) | Erledigt | E-01 |
| I-02 | Vertrag-Attribute: Frontend (Editor + Detail + Duplikat-Hinweis) | Erledigt | I-01 |

### Phase J — Vertrag-UX (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| J-01 | Vertrag direkt editierbar öffnen + Markdown-Editor mit Live-Vorschau | Erledigt | I-02 |

### Phase K — Kommunikation (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| K-01 | E-Mail-Notifier (SMTP) für Fälligkeitserinnerungen | Erledigt | — |

### Phase L — Kündigungsfrist & Duplikate (Nacherweiterung)
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| L-01 | Kündigungsfrist-Tracking (Feld + Deadline + Erinnerung) | Erledigt | — |
| L-02 | Globaler Duplikat-Report (Gruppe-Ansicht) | Erledigt | — |

### Phase M — Google Kalender Integration
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| M-01 | Core: Kalender-Events + Reconciliation | Erledigt | — |
| M-02 | Google-Adapter (Service Account) + Mapping-Repo | Erledigt | M-01 |
| M-03 | CalendarSyncer + Trigger + Config | Erledigt | M-02 |
| M-04 | API, Settings-UI, Deployment-Doku | Erledigt | M-03 |

### Phase N — Dateianhänge
| ID | Titel | Status | Abhängig von |
|----|-------|--------|--------------|
| N-01 | Core: Attachment-Modell + SQLite-Repo | Erledigt | — |
| N-02 | FileStore + HTTP-Endpoints + Kaskade | Erledigt | N-01 |
| N-03 | Frontend (Formular + Badge) + Doku | Erledigt | N-02 |

## Parallelsierung
- Nach **A-02** können A-03 und A-04 parallel laufen (unterschiedliche Dateien).
- Nach **B-01** können B-02/B-03/B-04 parallel laufen.
- **Phase C** startet parallel zu B, sobald der API-Vertrag (B-02) fixes JSON hat.
- Max. 3 parallele Developer, keine zwei Agenten auf derselben Datei.