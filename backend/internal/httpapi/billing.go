package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/billing"
)

// Payments crea sesiones de Stripe Checkout y del Customer Portal (lo implementa *billing.Stripe).
type Payments interface {
	CreateCheckout(ctx context.Context, a billing.Account, plan, interval string) (string, error)
	CreatePortal(ctx context.Context, customerID string) (string, error)
}

// WebhookHandler verifica y procesa los webhooks de Stripe (lo implementa *billing.Webhook).
type WebhookHandler interface {
	Handle(ctx context.Context, payload []byte, sigHeader string) error
}

// BillingStore es lo que la API necesita de la base de datos para planes y claves.
type BillingStore interface {
	AccountByID(ctx context.Context, userID string) (billing.Account, error)
	StartTrial(ctx context.Context, userID string, now time.Time, days int) (time.Time, error)
	CreateAPIKey(ctx context.Context, userID, prefix, hash string) error
	UserByAPIKey(ctx context.Context, hash string, now time.Time) (string, error)
}

// SetBilling habilita planes por cuenta, Checkout, Portal, prueba gratis y el webhook.
func (s *Server) SetBilling(b BillingStore, p Payments, w WebhookHandler) {
	s.bstore, s.pay, s.hook = b, p, w
}

// identity resuelve quién llama: cuenta (sesión o API key propia) y su plan efectivo.
// Sin cuenta, cae a las claves de entorno temporales y, si no, a gratis.
func (s *Server) identity(r *http.Request) (userID, plan string) {
	if s.bstore != nil {
		now := time.Now()
		if k := r.Header.Get("X-Api-Key"); k != "" {
			if id, err := s.bstore.UserByAPIKey(r.Context(), auth.HashToken(k), now); err == nil {
				return id, s.accountPlan(r.Context(), id, now)
			}
		} else if c, err := r.Cookie("ss_session"); err == nil && s.accounts != nil {
			if id, err := s.accounts.UserBySession(r.Context(), auth.HashToken(c.Value), now); err == nil {
				return id, s.accountPlan(r.Context(), id, now)
			}
		}
	}
	return "", s.keyPlan(r)
}

func (s *Server) accountPlan(ctx context.Context, id string, now time.Time) string {
	a, err := s.bstore.AccountByID(ctx, id)
	if err != nil {
		return billing.PlanFree
	}
	return a.EffectivePlan(now)
}

type planReq struct {
	Plan     string `json:"plan"`
	Interval string `json:"interval"`
}

// handleCheckout devuelve la URL de Stripe Checkout para el plan elegido.
func (s *Server) handleCheckout(w http.ResponseWriter, r *http.Request) {
	id, ok := s.billingUser(w, r)
	if !ok {
		return
	}
	var req planReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Solicitud inválida")
		return
	}
	if req.Interval == "" {
		req.Interval = "month"
	}
	acc, err := s.bstore.AccountByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Cuenta no encontrada")
		return
	}
	url, err := s.pay.CreateCheckout(r.Context(), acc, req.Plan, req.Interval)
	if err != nil {
		slog.Error("checkout falló", "err", err)
		writeError(w, http.StatusBadRequest, "No se pudo iniciar el pago con ese plan")
		return
	}
	_ = s.accounts.Audit(r.Context(), id, "billing.checkout", []byte(`{}`))
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// handlePortal devuelve la URL del Customer Portal (cancelar o cambiar de plan).
func (s *Server) handlePortal(w http.ResponseWriter, r *http.Request) {
	id, ok := s.billingUser(w, r)
	if !ok {
		return
	}
	acc, err := s.bstore.AccountByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Cuenta no encontrada")
		return
	}
	url, err := s.pay.CreatePortal(r.Context(), acc.CustomerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

// handleTrial inicia la prueba de Pro de 7 días, sin tarjeta, una sola vez.
func (s *Server) handleTrial(w http.ResponseWriter, r *http.Request) {
	id, ok := s.billingUser(w, r)
	if !ok {
		return
	}
	end, err := s.bstore.StartTrial(r.Context(), id, time.Now(), billing.TrialDays)
	if errors.Is(err, billing.ErrTrialUsed) {
		writeError(w, http.StatusConflict, "La prueba gratis ya se usó o tu cuenta ya tiene un plan.")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo iniciar la prueba")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plan": billing.PlanPro, "trialEndsAt": end})
}

// handleBillingStatus informa el plan efectivo y sus límites.
func (s *Server) handleBillingStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := s.billingUser(w, r)
	if !ok {
		return
	}
	acc, err := s.bstore.AccountByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Cuenta no encontrada")
		return
	}
	p := acc.EffectivePlan(time.Now())
	writeJSON(w, http.StatusOK, map[string]any{
		"email": acc.Email, "plan": p, "limits": billing.LimitsFor(p),
		"trialEndsAt": acc.TrialEndsAt, "hasSubscription": acc.CustomerID != "",
	})
}

// handleAPIKey crea una API key (solo Agency); se muestra una única vez.
func (s *Server) handleAPIKey(w http.ResponseWriter, r *http.Request) {
	id, ok := s.billingUser(w, r)
	if !ok {
		return
	}
	if !billing.LimitsFor(s.accountPlan(r.Context(), id, time.Now())).APIKey {
		writeError(w, http.StatusForbidden, "Las API keys son del plan Agency.")
		return
	}
	plain, prefix, hash, err := auth.NewAPIKey()
	if err == nil {
		err = s.bstore.CreateAPIKey(r.Context(), id, prefix, hash)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo crear la clave")
		return
	}
	_ = s.accounts.Audit(r.Context(), id, "apikey.create", []byte(`{}`))
	writeJSON(w, http.StatusCreated, map[string]string{"key": plain, "prefix": prefix})
}

// handleStripeWebhook recibe eventos firmados de Stripe (sin cookies ni CSRF; la firma es la autenticación).
func (s *Server) handleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	if s.hook == nil {
		writeError(w, http.StatusServiceUnavailable, "Pagos no configurados")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "Cuerpo demasiado grande")
		return
	}
	err = s.hook.Handle(r.Context(), body, r.Header.Get("Stripe-Signature"))
	switch {
	case errors.Is(err, billing.ErrBadSignature):
		writeError(w, http.StatusBadRequest, "Firma inválida")
	case err != nil:
		slog.Error("webhook de Stripe falló", "err", err)
		writeError(w, http.StatusInternalServerError, "Error procesando el evento") // Stripe reintenta
	default:
		w.WriteHeader(http.StatusOK)
	}
}

// billingUser exige sesión y facturación configurada.
func (s *Server) billingUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	if s.bstore == nil || s.pay == nil {
		writeError(w, http.StatusServiceUnavailable, "Pagos no configurados")
		return "", false
	}
	return s.sessionUser(w, r)
}
