# Story G-01 — MCP-Zugriff auf den Server

Status: Erledigt
Traceability: Erweiterung der bestehenden REST-API → neuer `/mcp`-Endpoint
(Streamable-HTTP-Transport), damit KI-Clients (OpenCode, Claude, …) direkt
gegen den Server arbeiten können.

## Definition
Die App hat eine REST-API (`/api/contracts`, `/api/categories`, `/api/stats`),
die von der SPA genutzt wird. Diese Story ergänzt eine **MCP-Schicht**
(Model Context Protocol) obendrauf: ein `/mcp`-Endpoint, der Tools für
Verträge, Kategorien und Statistik bereitstellt. So können MCP-Clients
direkt Daten lesen/schreiben, ohne die REST-API manuell ansprechen zu müssen.

## Entwicklungsziel
- Neuer Endpoint `POST/GET/DELETE /mcp` im Go-Server (Streamable-HTTP-Transport
  via offizielles Go-SDK `github.com/modelcontextprotocol/go-sdk`).
- Tools spiegeln die bestehende Domäne:
  - `list_contracts` (Filter: category, status, query)
  - `get_contract` (id)
  - `create_contract`
  - `update_contract`
  - `delete_contract`
  - `list_categories`
  - `create_category`
  - `stats` (months)
- Tools greifen auf die bestehenden `core.ContractRepo`/`core.CategoryRepo`
  zu — **keine neue Geschäftslogik**, nur ein dünner Adapter (analog httpapi).
- Auth: wie bei der REST-API — Bearer-Token (Session) ODER Cookie.
  Zusätzlich: optionaler statischer MCP-Token via Env `PACTVAULT_MCP_TOKEN`
  (für MCP-Clients, die kein Login durchlaufen wollen).

## Developer Targets (exakt, nicht mehr/nicht weniger)
- [x] `internal/adapters/mcp/server.go` — baut den `mcp.Server` mit den 8 Tools
      (typed In/Out-Handler, Schemas aus Struct-Tags)
- [x] `internal/adapters/mcp/server_test.go` — InMemory-Transport-Tests:
      List/Create/Update/Delete + Fehlerpfade gegen Fake-Repos
- [x] `internal/adapters/httpapi/mcp.go` — mountet den StreamableHTTPHandler
      unter `/mcp`, Auth-Wrapper (Session ODER statischer MCP-Token)
- [x] `internal/adapters/httpapi/mcp_test.go` — httptest + StreamableClient-
      Transport: ohne Token → Fehler, statischer Token → Tools erreichbar,
      falscher Token → Fehler
- [x] `internal/adapters/config/config.go` — `MCPToken`-Feld + Env-Lesung
- [x] `docker-compose.yml` — `PACTVAULT_MCP_TOKEN` als optionaler Env

## Akzeptanzkriterien (prüft QA-Manager)
- [x] `go test ./...` grün (inkl. neuer MCP-Tests)
- [x] gofmt/vet sauber
- [x] End-to-End: Streamable-Client verbindet sich gegen den echten Server
      (httptest) und listet/legt Verträge an
- [x] Auth: ohne Token → 401; mit gültigem Token → Tools erreichbar
- [x] Live-Check: initialize → Session-ID → tools/list (8 Tools) →
      create_contract (id 1) → ohne Token 401

## Testkriterien
- [x] InMemory-Transport-Tests (Client ↔ Server im Prozess)
- [x] HTTP-Test: `/mcp` ohne/gültige Auth (httptest + StreamableClientTransport)

## Hinweise / Bekannte Grenzen
- Der MCP-Endpoint nutzt den **Streamable-HTTP-Transport** des offiziellen
  Go-SDKs (`github.com/modelcontextprotocol/go-sdk` v1.9.1).
- Auth: `PACTVAULT_MCP_TOKEN` (statisch,Env) ODER Session-Token (Login).
- Der MCP-Server ist zustandslos und teilt sich die Repos mit der REST-API —
  keine doppelte Geschäftslogik.
- Clients konfigurieren: URL `http://<server>:8080/mcp`, Header
  `Authorization: Bearer <token>`.