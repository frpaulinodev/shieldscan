// Package mailer envía emails de alerta a través de un proveedor intercambiable. by FR · FRPROGRAMITY
package mailer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Message es un email de texto plano.
type Message struct {
	To      string
	Subject string
	Text    string
}

// Sender es el contrato del proveedor de email (Resend, Postmark, mock…).
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Mock guarda los mensajes en memoria (tests y desarrollo).
type Mock struct {
	mu   sync.Mutex
	sent []Message
	Err  error // si no es nil, Send falla con este error
}

func (m *Mock) Send(_ context.Context, msg Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Err != nil {
		return m.Err
	}
	m.sent = append(m.sent, msg)
	return nil
}

// Sent devuelve una copia de lo enviado.
func (m *Mock) Sent() []Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Message(nil), m.sent...)
}

// LogSender no envía nada: registra el asunto. Se usa cuando no hay clave de proveedor.
type LogSender struct{}

func (LogSender) Send(_ context.Context, m Message) error {
	slog.Info("email simulado (sin proveedor configurado)", "subject", m.Subject)
	return nil
}

// Resend envía por la API HTTP de Resend. La clave viene del entorno, nunca del repo.
type Resend struct {
	APIKey   string
	From     string
	Endpoint string       // por defecto https://api.resend.com/emails
	Client   *http.Client // por defecto con timeout de 10 s
}

func (r Resend) Send(ctx context.Context, m Message) error {
	if r.APIKey == "" || r.From == "" {
		return fmt.Errorf("mailer: falta APIKey o From")
	}
	ep := r.Endpoint
	if ep == "" {
		ep = "https://api.resend.com/emails"
	}
	c := r.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	body, err := json.Marshal(map[string]any{"from": r.From, "to": []string{m.To}, "subject": m.Subject, "text": m.Text})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+r.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("mailer: resend respondió %d: %s", resp.StatusCode, b)
	}
	return nil
}
