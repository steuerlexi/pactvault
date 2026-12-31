package httpapi

import (
	"net/http"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/steuerlexi/pactvault/internal/adapters/mcp"
)

// mcpHandler baut den /mcp-Endpoint (Streamable-HTTP-Transport). Der
// MCP-Server wird pro Request bereitgestellt; er ist zustandslos und
// greift auf dieselben Repos wie die REST-API zu.
func (s *Server) mcpHandler() http.Handler {
	server := mcp.NewServer(mcp.Deps{
		Contracts:  s.deps.Contracts,
		Categories: s.deps.Categories,
		Clock:      s.clock,
	})

	handler := sdk.NewStreamableHTTPHandler(func(r *http.Request) *sdk.Server {
		return server
	}, nil)

	return s.requireMCPAuth(handler)
}

// requireMCPAuth schützt /mcp. Erlaubt sind zwei Wege:
//  1. Statischer MCP-Token via Env PACTVAULT_MCP_TOKEN (Bearer-Header) —
//     praktisch für MCP-Clients, die keinen Login durchlaufen wollen.
//  2. Gültige Session (Bearer-Token oder Cookie) — wie bei der REST-API.
func (s *Server) requireMCPAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.MCPToken != "" && bearerToken(r) == s.cfg.MCPToken {
			next.ServeHTTP(w, r)
			return
		}
		s.requireAuth(next).ServeHTTP(w, r)
	})
}
