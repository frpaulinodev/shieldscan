package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// StripeConfig: solo modo test salvo que se autorice explícitamente una clave live.
type StripeConfig struct {
	SecretKey     string
	WebhookSecret string
	PriceProMonth string
	PriceProYear  string
	PriceAgency   string
	SuccessURL    string
	CancelURL     string
	ReturnURL     string
	AllowLive     bool   // STRIPE_ALLOW_LIVE=true: solo cuando el dueño apruebe producción
	BaseURL       string // vacío = https://api.stripe.com (los tests apuntan a httptest)
}

// Stripe es un cliente mínimo (HTTP + formularios) de la API de Stripe, sin SDK.
type Stripe struct {
	cfg  StripeConfig
	http *http.Client
}

// NewStripe valida la configuración. Una clave sk_live_ se rechaza si AllowLive es false.
func NewStripe(cfg StripeConfig) (*Stripe, error) {
	if cfg.SecretKey == "" {
		return nil, ErrNotConfigured
	}
	if strings.HasPrefix(cfg.SecretKey, "sk_live_") && !cfg.AllowLive {
		return nil, errors.New("billing: clave live rechazada; usa sk_test_ hasta que el dueño apruebe producción")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.stripe.com"
	}
	return &Stripe{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}, nil
}

// PriceFor devuelve el precio de Stripe para un plan e intervalo ("month" | "year").
func (s *Stripe) PriceFor(plan, interval string) (string, error) {
	var p string
	switch {
	case plan == PlanPro && interval == "year":
		p = s.cfg.PriceProYear
	case plan == PlanPro:
		p = s.cfg.PriceProMonth
	case plan == PlanAgency && interval != "year":
		p = s.cfg.PriceAgency
	default:
		return "", errors.New("plan o intervalo no disponible")
	}
	if p == "" {
		return "", ErrNotConfigured
	}
	return p, nil
}

// CreateCheckout crea una sesión de Stripe Checkout (suscripción) y devuelve su URL.
func (s *Stripe) CreateCheckout(ctx context.Context, a Account, plan, interval string) (string, error) {
	price, err := s.PriceFor(plan, interval)
	if err != nil {
		return "", err
	}
	f := url.Values{}
	f.Set("mode", "subscription")
	f.Set("line_items[0][price]", price)
	f.Set("line_items[0][quantity]", "1")
	f.Set("success_url", s.cfg.SuccessURL)
	f.Set("cancel_url", s.cfg.CancelURL)
	f.Set("client_reference_id", a.ID)
	f.Set("metadata[plan]", plan)
	f.Set("subscription_data[metadata][user_id]", a.ID)
	f.Set("subscription_data[metadata][plan]", plan)
	if a.CustomerID != "" {
		f.Set("customer", a.CustomerID)
	} else {
		f.Set("customer_email", a.Email)
	}
	return s.post(ctx, "/v1/checkout/sessions", f)
}

// CreatePortal crea una sesión del Customer Portal (cancelar o cambiar de plan).
func (s *Stripe) CreatePortal(ctx context.Context, customerID string) (string, error) {
	if customerID == "" {
		return "", errors.New("todavía no tienes una suscripción")
	}
	f := url.Values{}
	f.Set("customer", customerID)
	f.Set("return_url", s.cfg.ReturnURL)
	return s.post(ctx, "/v1/billing_portal/sessions", f)
}

// post envía el formulario y devuelve el campo "url" de la respuesta.
func (s *Stripe) post(ctx context.Context, path string, f url.Values) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.BaseURL+path, strings.NewReader(f.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.cfg.SecretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out struct {
		URL   string `json:"url"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &out)
	if resp.StatusCode/100 != 2 || out.URL == "" {
		return "", fmt.Errorf("stripe %d: %s", resp.StatusCode, out.Error.Message)
	}
	return out.URL, nil
}
