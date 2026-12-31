package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/steuerlexi/pactvault/internal/adapters/config"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// headerRT injiziert Header in jede ausgehende Request (für Test-Clients,
// die keinen Hook für Authorization-Header haben).
type headerRT struct {
	base   http.RoundTripper
	header http.Header
}

func (rt headerRT) RoundTrip(req *http.Request) (*http.Response, error) {
	for k, v := range rt.header {
		req.Header[k] = v
	}
	return rt.base.RoundTrip(req)
}

func mcpTestServer(t *testing.T, cfg config.Config) *httptest.Server {
	t.Helper()
	srv := New(cfg, fakes.NewFakeSessionStore(), fakes.NewFakeClock(time.Now()), fakeVerifier{}).
		WithDeps(Deps{
			Contracts:  fakes.NewFakeContractRepo(),
			Categories: fakes.NewFakeCategoryRepo(),
		})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

func TestMCP_Unauthorized(t *testing.T) {
	ts := mcpTestServer(t, config.Config{}) // kein MCPToken, keine Session

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v1"}, nil)
	_, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: ts.URL + "/mcp"}, nil)
	if err == nil {
		t.Fatal("erwartete Auth-Fehler, bekam keine")
	}
}

func TestMCP_WithStaticToken(t *testing.T) {
	ts := mcpTestServer(t, config.Config{MCPToken: "secret-token"})

	httpClient := &http.Client{Transport: headerRT{
		base:   http.DefaultTransport,
		header: http.Header{"Authorization": []string{"Bearer secret-token"}},
	}}
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint:   ts.URL + "/mcp",
		HTTPClient: httpClient,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	// Tool aufrufen → muss funktionieren
	res, err := session.CallTool(context.Background(), &sdk.CallToolParams{
		Name:      "list_contracts",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if res.IsError {
		t.Fatalf("Tool-Fehler: %v", res.Content)
	}
}

func TestMCP_WrongToken(t *testing.T) {
	ts := mcpTestServer(t, config.Config{MCPToken: "secret-token"})

	httpClient := &http.Client{Transport: headerRT{
		base:   http.DefaultTransport,
		header: http.Header{"Authorization": []string{"Bearer falsches-token"}},
	}}
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "v1"}, nil)
	_, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{
		Endpoint:   ts.URL + "/mcp",
		HTTPClient: httpClient,
	}, nil)
	if err == nil {
		t.Fatal("erwartete Auth-Fehler bei falschem Token, bekam keine")
	}
}
