package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"shieldscan/internal/mailer"
)

// WebhookTolerance es la antigüedad máxima aceptada de una firma (anti repetición).
const WebhookTolerance = 5 * time.Minute

// VerifySignature valida la cabecera Stripe-Signature ("t=...,v1=...") con HMAC-SHA256.
func VerifySignature(payload []byte, header, secret string, now time.Time) error {
	var ts string
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		switch {
		case !ok:
		case k == "t":
			ts = v
		case k == "v1":
			sigs = append(sigs, v)
		}
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if secret == "" || err != nil || len(sigs) == 0 {
		return ErrBadSignature
	}
	if d := now.Sub(time.Unix(sec, 0)); d > WebhookTolerance || d < -WebhookTolerance {
		return ErrBadSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	want := hex.EncodeToString(mac.Sum(nil))
	for _, s := range sigs {
		if hmac.Equal([]byte(s), []byte(want)) {
			return nil
		}
	}
	return ErrBadSignature
}

// SignPayload genera una cabecera válida (para tests y para `stripe trigger` locales).
func SignPayload(payload []byte, secret string, at time.Time) string {
	ts := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	return "t=" + ts + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

// Store es lo que el procesador de webhooks necesita de la base de datos.
type Store interface {
	// BeginEvent registra el evento; first=false si ya se había procesado (idempotencia).
	BeginEvent(ctx context.Context, id, typ string) (first bool, err error)
	// ForgetEvent deshace BeginEvent para que Stripe pueda reintentar si el procesamiento falló.
	ForgetEvent(ctx context.Context, id string) error
	UserIDByCustomer(ctx context.Context, customerID string) (string, error)
	// UpsertSubscription guarda la suscripción y fija users.plan = sub.GrantedPlan().
	UpsertSubscription(ctx context.Context, sub Subscription) error
	AccountByID(ctx context.Context, userID string) (Account, error)
}

// Webhook procesa eventos de Stripe de forma verificada e idempotente.
type Webhook struct {
	Secret string
	Store  Store
	Mail   mailer.Sender
	Now    func() time.Time
}

type event struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}

type object struct {
	ID                string            `json:"id"`
	Customer          string            `json:"customer"`
	Subscription      string            `json:"subscription"`
	ClientReferenceID string            `json:"client_reference_id"`
	Status            string            `json:"status"`
	CurrentPeriodEnd  int64             `json:"current_period_end"`
	Metadata          map[string]string `json:"metadata"`
}

// Handle verifica la firma y procesa el evento. Devuelve ErrBadSignature si no es auténtico.
// Un evento repetido se ignora sin error (Stripe espera 2xx).
func (w *Webhook) Handle(ctx context.Context, payload []byte, sigHeader string) error {
	now := time.Now
	if w.Now != nil {
		now = w.Now
	}
	if err := VerifySignature(payload, sigHeader, w.Secret, now()); err != nil {
		return err
	}
	var ev event
	if err := json.Unmarshal(payload, &ev); err != nil || ev.ID == "" {
		return fmt.Errorf("webhook: evento ilegible")
	}
	first, err := w.Store.BeginEvent(ctx, ev.ID, ev.Type)
	if err != nil {
		return err
	}
	if !first {
		slog.Info("webhook duplicado ignorado", "event", ev.ID, "type", ev.Type)
		return nil
	}
	if err := w.process(ctx, ev); err != nil {
		_ = w.Store.ForgetEvent(ctx, ev.ID)
		return err
	}
	return nil
}

func (w *Webhook) process(ctx context.Context, ev event) error {
	var o object
	if err := json.Unmarshal(ev.Data.Object, &o); err != nil {
		return fmt.Errorf("webhook: objeto ilegible: %w", err)
	}
	switch ev.Type {
	case "checkout.session.completed":
		if o.ClientReferenceID == "" || o.Subscription == "" {
			return nil // pago único u otro producto: nada que hacer
		}
		return w.Store.UpsertSubscription(ctx, Subscription{
			UserID: o.ClientReferenceID, CustomerID: o.Customer, SubID: o.Subscription,
			Status: "active", Plan: o.Metadata["plan"],
		})
	case "customer.subscription.updated", "customer.subscription.deleted":
		uid := o.Metadata["user_id"]
		if uid == "" {
			var err error
			if uid, err = w.Store.UserIDByCustomer(ctx, o.Customer); err != nil {
				return err
			}
		}
		sub := Subscription{UserID: uid, CustomerID: o.Customer, SubID: o.ID, Status: o.Status, Plan: o.Metadata["plan"]}
		if ev.Type == "customer.subscription.deleted" {
			sub.Status = "canceled"
		}
		if o.CurrentPeriodEnd > 0 {
			t := time.Unix(o.CurrentPeriodEnd, 0).UTC()
			sub.PeriodEnd = &t
		}
		return w.Store.UpsertSubscription(ctx, sub)
	case "invoice.payment_failed":
		return w.paymentFailed(ctx, o)
	}
	return nil // evento que no usamos
}

func (w *Webhook) paymentFailed(ctx context.Context, o object) error {
	uid, err := w.Store.UserIDByCustomer(ctx, o.Customer)
	if err != nil {
		return err
	}
	acc, err := w.Store.AccountByID(ctx, uid)
	if err != nil {
		return err
	}
	if w.Mail == nil {
		return nil
	}
	return w.Mail.Send(ctx, mailer.Message{
		To:      acc.Email,
		Subject: "No pudimos cobrar tu suscripción de ShieldScan",
		Text: "Hola,\n\nEl último cobro de tu plan falló. Stripe lo reintentará, pero puedes " +
			"actualizar tu método de pago desde Facturación → Administrar suscripción.\n\n" +
			"ShieldScan · by FR · FRPROGRAMITY\n",
	})
}
