package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/steuerlexi/pactvault/internal/core"
)

// TelegramNotifier verschickt Erinnerungen per Telegram-Bot-API (REQ-051).
type TelegramNotifier struct {
	BotToken string
	ChatID   string
	Client   *http.Client
}

// NewTelegramNotifier erstellt einen Telegram-Notifier.
func NewTelegramNotifier(botToken, chatID string) *TelegramNotifier {
	return &TelegramNotifier{
		BotToken: botToken,
		ChatID:   chatID,
		Client:   &http.Client{},
	}
}

// telegramMessage ist das Payload für die Telegram Bot API.
type telegramMessage struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
}

// Notify sendet die Erinnerung per Telegram.
func (n *TelegramNotifier) Notify(ctx context.Context, m core.Message) error {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", n.BotToken)

	payload := telegramMessage{
		ChatID:    n.ChatID,
		Text:      m.Text,
		ParseMode: "HTML",
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("telegram: json-marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("telegram: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.Client.Do(req)
	if err != nil {
		return fmt.Errorf("telegram: send: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram: status %d", resp.StatusCode)
	}

	var result struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("telegram: decode: %w", err)
	}

	if !result.OK {
		return fmt.Errorf("telegram: api error: %s", result.Description)
	}

	return nil
}

// EscapeHTML escape HTML-Sonderzeichen für Telegram ParseMode=HTML.
func EscapeHTML(s string) string {
	s = url.QueryEscape(s)
	s = strings.ReplaceAll(s, "+", " ")
	// Telegram HTML nur: <, >, &
	s = strings.ReplaceAll(s, "%3C", "&lt;")
	s = strings.ReplaceAll(s, "%3E", "&gt;")
	s = strings.ReplaceAll(s, "%26", "&amp;")
	return s
}
