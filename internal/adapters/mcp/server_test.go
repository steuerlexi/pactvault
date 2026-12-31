package mcp

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/steuerlexi/pactvault/internal/core"
	"github.com/steuerlexi/pactvault/internal/core/fakes"
)

// connect verbindet einen Test-Client mit dem MCP-Server (InMemory-Transport).
func connect(t *testing.T, deps Deps) (*sdk.ClientSession, *sdk.ServerSession) {
	t.Helper()
	ctx := context.Background()
	server := NewServer(deps)
	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "v1"}, nil)

	st, ct := sdk.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	clientSession, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Wait()
	})
	return clientSession, serverSession
}

func callTool(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	return res
}

// textOutput liest den Text aus dem Ergebnis (für Fehlersuche).
func textOutput(t *testing.T, res *sdk.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		return ""
	}
	tc, ok := res.Content[0].(*sdk.TextContent)
	if !ok {
		return ""
	}
	return tc.Text
}

func TestNewServer_RegistersAllTools(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})

	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	want := []string{
		"list_contracts", "get_contract", "create_contract", "update_contract",
		"delete_contract", "list_categories", "create_category", "stats",
	}
	have := map[string]bool{}
	for _, tool := range res.Tools {
		have[tool.Name] = true
	}
	for _, name := range want {
		if !have[name] {
			t.Errorf("Tool %q fehlt", name)
		}
	}
}

func TestListContracts(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(core.Contract{Name: "Netflix", Category: "Streaming", Cost: 15, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "Sparkasse", Category: "Finanzen", Cost: 5, Cycle: core.CycleYearly, Status: core.StatusActive})

	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})
	res := callTool(t, cs, "list_contracts", map[string]any{})

	// Ergebnis ist strukturiert: []Contract
	list, ok := res.StructuredContent.([]any)
	if !ok {
		t.Fatalf("erwartete []any, bekam %T", res.StructuredContent)
	}
	if len(list) != 2 {
		t.Fatalf("erwartet 2 Contracts, bekam %d", len(list))
	}
}

func TestCreateContract(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})

	res := callTool(t, cs, "create_contract", map[string]any{
		"name":     "Testabo",
		"category": "Abo",
		"cost":     9.99,
		"cycle":    "monatlich",
	})
	if res.IsError {
		t.Fatalf("Fehler: %s", textOutput(t, res))
	}

	list, _ := repo.List(context.Background(), core.Filter{})
	if len(list) != 1 || list[0].Name != "Testabo" {
		t.Fatalf("Contract nicht angelegt: %+v", list)
	}
}

func TestCreateContract_ValidationError(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})

	res := callTool(t, cs, "create_contract", map[string]any{
		"name":  "", // fehlt → Validierungsfehler
		"cost":  5,
		"cycle": "monatlich",
	})
	if !res.IsError {
		t.Fatal("erwartete Validierungsfehler, bekam kein isError")
	}
}

func TestUpdateContract(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	created := repo.Seed(core.Contract{Name: "Alt", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})

	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})
	res := callTool(t, cs, "update_contract", map[string]any{
		"id":   created.ID,
		"cost": 12.5,
	})
	if res.IsError {
		t.Fatalf("Fehler: %s", textOutput(t, res))
	}

	got, _ := repo.Get(context.Background(), created.ID)
	if got.Cost != 12.5 {
		t.Fatalf("erwartet cost 12.5, bekam %v", got.Cost)
	}
}

func TestDeleteContract(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	created := repo.Seed(core.Contract{Name: "Weg", Category: "Abo", Cost: 5, Cycle: core.CycleMonthly, Status: core.StatusActive})

	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})
	res := callTool(t, cs, "delete_contract", map[string]any{"id": created.ID})
	if res.IsError {
		t.Fatalf("Fehler: %s", textOutput(t, res))
	}

	if _, err := repo.Get(context.Background(), created.ID); err == nil {
		t.Fatal("erwartete ErrNotFound nach Delete")
	}
}

func TestGetContract_NotFound(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Now())})

	res := callTool(t, cs, "get_contract", map[string]any{"id": 999})
	if !res.IsError {
		t.Fatal("erwartete Fehler für unbekannte ID")
	}
}

func TestListCategories(t *testing.T) {
	catRepo := fakes.NewFakeCategoryRepo()
	cs, _ := connect(t, Deps{Contracts: fakes.NewFakeContractRepo(), Categories: catRepo, Clock: fakes.NewFakeClock(time.Now())})

	res := callTool(t, cs, "list_categories", map[string]any{})
	list, ok := res.StructuredContent.([]any)
	if !ok {
		t.Fatalf("erwartete []any, bekam %T", res.StructuredContent)
	}
	// Defaults (8) + keine Custom → 8
	if len(list) != 8 {
		t.Fatalf("erwartet 8 Default-Kategorien, bekam %d", len(list))
	}
}

func TestCreateCategory(t *testing.T) {
	catRepo := fakes.NewFakeCategoryRepo()
	cs, _ := connect(t, Deps{Contracts: fakes.NewFakeContractRepo(), Categories: catRepo, Clock: fakes.NewFakeClock(time.Now())})

	res := callTool(t, cs, "create_category", map[string]any{
		"name":  "Gaming",
		"icon":  "mdi:gamepad",
		"color": "#ff0000",
	})
	if res.IsError {
		t.Fatalf("Fehler: %s", textOutput(t, res))
	}

	list, _ := catRepo.List(context.Background())
	found := false
	for _, c := range list {
		if c.Name == "Gaming" {
			found = true
		}
	}
	if !found {
		t.Fatal("Kategorie Gaming nicht angelegt")
	}
}

func TestStats(t *testing.T) {
	repo := fakes.NewFakeContractRepo()
	repo.Seed(core.Contract{Name: "A", Category: "Abo", Cost: 10, Cycle: core.CycleMonthly, Status: core.StatusActive})
	repo.Seed(core.Contract{Name: "B", Category: "Abo", Cost: 30, Cycle: core.CycleQuarterly, Status: core.StatusActive})

	cs, _ := connect(t, Deps{Contracts: repo, Categories: fakes.NewFakeCategoryRepo(), Clock: fakes.NewFakeClock(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC))})
	res := callTool(t, cs, "stats", map[string]any{"months": 3})
	if res.IsError {
		t.Fatalf("Fehler: %s", textOutput(t, res))
	}

	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("erwartete map, bekam %T", res.StructuredContent)
	}
	// 10 + 10 (30/3) = 20 — der Wert kann als float64 oder json.Number ankommen.
	var total float64
	switch v := m["monthly_total"].(type) {
	case float64:
		total = v
	case json.Number:
		total, _ = v.Float64()
	default:
		t.Fatalf("unerwarteter Typ für monthly_total: %T", m["monthly_total"])
	}
	if total != 20 {
		t.Fatalf("erwartet monthly_total 20, bekam %v", total)
	}
}
