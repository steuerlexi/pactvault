// Package mcp baut den MCP-Server (Model Context Protocol) für PactVault.
//
// Der Server stellt dieselbe Domäne wie die REST-API (httpapi) als MCP-Tools
// bereit, damit KI-Clients (OpenCode, Claude, …) direkt gegen den Server
// arbeiten können. Es gibt bewusst KEINE neue Geschäftslogik — die Tools sind
// dünne Wrapper um die bestehenden core-Repos (analog httpapi).
package mcp

import (
	"context"
	"errors"
	"fmt"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/steuerlexi/pactvault/internal/core"
)

// Deps bündelt die Abhängigkeiten des MCP-Servers (Repos + Uhr).
type Deps struct {
	Contracts  core.ContractRepo
	Categories core.CategoryRepo
	Clock      core.Clock
}

// NewServer baut den MCP-Server mit allen PactVault-Tools.
func NewServer(deps Deps) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{
		Name:    "pactvault",
		Version: "1.0.2",
	}, nil)

	addContractTools(server, deps)
	addCategoryTools(server, deps)
	addStatsTool(server, deps)

	return server
}

// ---------------------------------------------------------------------------
// Contract-Tools
// ---------------------------------------------------------------------------

type listContractsInput struct {
	Category string `json:"category,omitempty" jsonschema:"Filter nach Kategorie (leer = alle)"`
	Status   string `json:"status,omitempty" jsonschema:"Filter nach Status: active, cancelled, pending (leer = alle)"`
	Query    string `json:"query,omitempty" jsonschema:"Freitextsuche über Name und Anbieter"`
}

type contractInput struct {
	Name        string  `json:"name" jsonschema:"Name des Vertrags"`
	Category    string  `json:"category" jsonschema:"Kategorie des Vertrags"`
	Provider    string  `json:"provider,omitempty" jsonschema:"Anbieter"`
	Cost        float64 `json:"cost" jsonschema:"Kosten pro Zahlungszyklus (muss > 0 sein)"`
	Cycle       string  `json:"cycle" jsonschema:"Zahlungszyklus: monatlich, vierteljaehrlich, halbjahrlich, jaehrlich"`
	NextPayment string  `json:"next_payment,omitempty" jsonschema:"Nächste Zahlung als YYYY-MM-DD"`
	Details     string  `json:"details,omitempty" jsonschema:"Notizen"`
	Status      string  `json:"status,omitempty" jsonschema:"Status: active, cancelled, pending (Default: active)"`
}

type idInput struct {
	ID int64 `json:"id" jsonschema:"ID des Vertrags"`
}

type updateContractInput struct {
	ID          int64    `json:"id" jsonschema:"ID des Vertrags"`
	Name        *string  `json:"name,omitempty" jsonschema:"Neuer Name"`
	Category    *string  `json:"category,omitempty" jsonschema:"Neue Kategorie"`
	Provider    *string  `json:"provider,omitempty" jsonschema:"Neuer Anbieter"`
	Cost        *float64 `json:"cost,omitempty" jsonschema:"Neue Kosten pro Zyklus"`
	Cycle       *string  `json:"cycle,omitempty" jsonschema:"Neuer Zahlungszyklus"`
	NextPayment *string  `json:"next_payment,omitempty" jsonschema:"Neue nächste Zahlung als YYYY-MM-DD"`
	Details     *string  `json:"details,omitempty" jsonschema:"Neue Notizen"`
	Status      *string  `json:"status,omitempty" jsonschema:"Neuer Status: active, cancelled, pending"`
}

func addContractTools(server *sdk.Server, deps Deps) {
	sdk.AddTool(server, &sdk.Tool{
		Name:        "list_contracts",
		Description: "Listet Verträge/Abos auf, optional gefiltert nach Kategorie, Status oder Freitext.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in listContractsInput) (*sdk.CallToolResult, []core.Contract, error) {
		list, err := deps.Contracts.List(context.Background(), core.Filter{
			Category: in.Category,
			Status:   in.Status,
			Query:    in.Query,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("Verträge konnten nicht gelistet werden: %w", err)
		}
		return nil, list, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_contract",
		Description: "Liefert einen einzelnen Vertrag anhand seiner ID.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in idInput) (*sdk.CallToolResult, core.Contract, error) {
		c, err := deps.Contracts.Get(context.Background(), in.ID)
		if err != nil {
			return nil, core.Contract{}, err
		}
		return nil, c, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "create_contract",
		Description: "Legt einen neuen Vertrag/ein neues Abo an.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in contractInput) (*sdk.CallToolResult, core.Contract, error) {
		c, err := toContract(in)
		if err != nil {
			return nil, core.Contract{}, err
		}
		created, err := deps.Contracts.Create(context.Background(), c)
		if err != nil {
			return nil, core.Contract{}, err
		}
		return nil, created, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "update_contract",
		Description: "Aktualisiert einen bestehenden Vertrag (nur angegebene Felder werden geändert).",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in updateContractInput) (*sdk.CallToolResult, core.Contract, error) {
		c, err := deps.Contracts.Get(context.Background(), in.ID)
		if err != nil {
			return nil, core.Contract{}, err
		}
		applyUpdate(&c, in)
		if err := core.Validate(c); err != nil {
			return nil, core.Contract{}, err
		}
		updated, err := deps.Contracts.Update(context.Background(), c)
		if err != nil {
			return nil, core.Contract{}, err
		}
		return nil, updated, nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "delete_contract",
		Description: "Löscht einen Vertrag anhand seiner ID.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in idInput) (*sdk.CallToolResult, map[string]any, error) {
		if err := deps.Contracts.Delete(context.Background(), in.ID); err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"deleted": true, "id": in.ID}, nil
	})
}

// toContract mappt das Tool-Eingabe-Struct auf ein core.Contract (inkl.
// Validierung und optionalem next_payment).
func toContract(in contractInput) (core.Contract, error) {
	c := core.Contract{
		Name:     in.Name,
		Category: in.Category,
		Provider: in.Provider,
		Cost:     in.Cost,
		Cycle:    core.Cycle(in.Cycle),
		Details:  in.Details,
		Status:   core.StatusActive,
	}
	if in.Status != "" {
		c.Status = core.Status(in.Status)
	}
	if in.NextPayment != "" {
		t, err := time.Parse("2006-01-02", in.NextPayment)
		if err != nil {
			return core.Contract{}, fmt.Errorf("next_payment muss YYYY-MM-DD sein: %w", err)
		}
		c.NextPayment = &t
	}
	if err := core.Validate(c); err != nil {
		return core.Contract{}, err
	}
	return c, nil
}

// applyUpdate wendet nur die gesetzten (zeiger-basierten) Felder auf den
// bestehenden Contract an.
func applyUpdate(c *core.Contract, in updateContractInput) {
	if in.Name != nil {
		c.Name = *in.Name
	}
	if in.Category != nil {
		c.Category = *in.Category
	}
	if in.Provider != nil {
		c.Provider = *in.Provider
	}
	if in.Cost != nil {
		c.Cost = *in.Cost
	}
	if in.Cycle != nil {
		c.Cycle = core.Cycle(*in.Cycle)
	}
	if in.NextPayment != nil {
		if *in.NextPayment == "" {
			c.NextPayment = nil
		} else if t, err := time.Parse("2006-01-02", *in.NextPayment); err == nil {
			c.NextPayment = &t
		}
	}
	if in.Details != nil {
		c.Details = *in.Details
	}
	if in.Status != nil {
		c.Status = core.Status(*in.Status)
	}
}

// ---------------------------------------------------------------------------
// Category-Tools
// ---------------------------------------------------------------------------

type categoryInput struct {
	Name  string `json:"name" jsonschema:"Name der Kategorie"`
	Icon  string `json:"icon,omitempty" jsonschema:"Icon-Name (z.B. mdi:shield-check)"`
	Color string `json:"color,omitempty" jsonschema:"Farbcode als Hex (z.B. #4caf50)"`
}

func addCategoryTools(server *sdk.Server, deps Deps) {
	sdk.AddTool(server, &sdk.Tool{
		Name:        "list_categories",
		Description: "Listet alle Kategorien (Standard + benutzerdefiniert).",
	}, func(_ context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, []core.Category, error) {
		var custom []core.Category
		if deps.Categories != nil {
			var err error
			custom, err = deps.Categories.List(context.Background())
			if err != nil {
				return nil, nil, fmt.Errorf("Kategorien konnten nicht gelistet werden: %w", err)
			}
		}
		return nil, core.MergeCategories(core.DefaultCategories(), custom), nil
	})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "create_category",
		Description: "Legt eine benutzerdefinierte Kategorie an (oder aktualisiert eine bestehende).",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in categoryInput) (*sdk.CallToolResult, core.Category, error) {
		c := core.Category{Name: in.Name, Icon: in.Icon, Color: in.Color}
		if err := core.ValidateCategory(c); err != nil {
			return nil, core.Category{}, err
		}
		if deps.Categories == nil {
			return nil, core.Category{}, errors.New("Kategorien nicht verfügbar")
		}
		if err := deps.Categories.Upsert(context.Background(), c); err != nil {
			return nil, core.Category{}, err
		}
		return nil, c, nil
	})
}

// ---------------------------------------------------------------------------
// Stats-Tool
// ---------------------------------------------------------------------------

type statsInput struct {
	Months int `json:"months,omitempty" jsonschema:"Anzahl Prognose-Monate (1..36, Default 6)"`
}

type statsOutput struct {
	MonthlyTotal float64             `json:"monthly_total" jsonschema:"Normierte Monatsgesamtkosten aller aktiven Verträge"`
	ByCategory   []core.CategoryStat `json:"by_category" jsonschema:"Monatskosten pro Kategorie, absteigend sortiert"`
	Forecast     []core.MonthBucket  `json:"forecast" jsonschema:"Zahlungsprognose für die nächsten Monate"`
}

func addStatsTool(server *sdk.Server, deps Deps) {
	sdk.AddTool(server, &sdk.Tool{
		Name:        "stats",
		Description: "Liefert Monats-Gesamtkosten, Kategorie-Aufschlüsselung und Zahlungsprognose.",
	}, func(_ context.Context, _ *sdk.CallToolRequest, in statsInput) (*sdk.CallToolResult, statsOutput, error) {
		contracts, err := deps.Contracts.List(context.Background(), core.Filter{})
		if err != nil {
			return nil, statsOutput{}, fmt.Errorf("Statistik fehlgeschlagen: %w", err)
		}
		months := in.Months
		if months <= 0 {
			months = 6
		}
		if months > 36 {
			months = 36
		}
		now := deps.Clock.Now()
		return nil, statsOutput{
			MonthlyTotal: core.MonthlyTotal(contracts),
			ByCategory:   core.CategoryBreakdown(contracts),
			Forecast:     core.PaymentForecast(contracts, now, months),
		}, nil
	})
}
