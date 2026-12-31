package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/steuerlexi/pactpilot/internal/core"
)

// WebhookNotifier verschickt Erinnerungen per HTTP-POST an eine externe URL (REQ-051).
type WebhookNotifier struct {
	URL    string
	Client *http.Client
}

// NewWebhookNotifier erstellt einen Webhook-Notifier.
func NewWebhookNotifier(url string) *WebhookNotifier {
	return &WebhookNotifier{
		URL:    url,
		Client: &http.Client{},
	}
}

// webhookPayload ist das JSON, das per POST gesendet wird.
type webhookPayload struct {
	ContractID int64   `json:"contract_id"`
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Cost       float64 `json:"cost"`
	Cycle      string  `json:"cycle"`
	DueDate    string  `json:"due_date"`
	Message    string  `json:"message"`
}

// Notify sendet die Erinnerung per Webhook.
func (n *WebhookNotifier) Notify(ctx context.Context, m core.Message) error {
	payload := webhookPayload{
		ContractID: m.Contract.ID,
		Name:       m.Contract.Name,
		Category:   m.Contract.Category,
		Cost:       m.Contract.Cost,
		Cycle:      string(m.Contract.Cycle),
		DueDate:    m.DueDate.Format("2006-01-02"),
		Message:    m.Text,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("webhook: json-marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", n.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("webhook: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.Client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook: status %d", resp.StatusCode)
	}

	return nil
}
