// Package mail SENDS PLAIN TEXT EMAILS
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

const (
	ResendURL   = "https://api.resend.com/emails"
	sendTimeout = 10 * time.Second
	// ONLY THIS MUCH OF AN ERROR ANSWER IS KEPT FOR THE LOG
	maxErrorBytes = 512
)

// Message IS ONE EMAIL TO ONE ADDRESS
type Message struct {
	To      string
	Subject string
	Text    string
}

// Console WRITES THE EMAIL TO THE LOG, FOR LOCAL USE ONLY BECAUSE THE LOG THEN HOLDS THE RESET LINK
type Console struct{}

func (Console) Send(_ context.Context, m Message) error {
	slog.Info("email tidak dikirim (MAIL_DRIVER=console)", "to", m.To, "subject", m.Subject, "text", m.Text)
	return nil
}

// Resend SENDS THE EMAIL THROUGH THE RESEND HTTP API
type Resend struct {
	url    string
	apiKey string
	from   string
	client *http.Client
}

func NewResend(url, apiKey, from string) Resend {
	return Resend{url: url, apiKey: apiKey, from: from, client: &http.Client{Timeout: sendTimeout}}
}

func (r Resend) Send(ctx context.Context, m Message) error {
	// BUILD THE REQUEST
	body, err := json.Marshal(map[string]any{"from": r.from, "to": []string{m.To}, "subject": m.Subject, "text": m.Text})
	if err != nil {
		return fmt.Errorf("encode email: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build email request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	// SEND IT
	res, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= http.StatusMultipleChoices {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBytes))
		return fmt.Errorf("resend answered %d: %s", res.StatusCode, detail)
	}
	return nil
}
