// Package billing: planes, límites, Stripe (Checkout, Portal, webhooks) y prueba gratis (Fase 6).
// by FR · FRPROGRAMITY
package billing

import (
	"errors"
	"time"
)

// Planes.
const (
	PlanFree   = "free"
	PlanPro    = "pro"
	PlanAgency = "agency"
)

// TrialDays es la duración de la prueba de Pro sin tarjeta; TrialWarnBefore, el aviso previo.
const (
	TrialDays       = 7
	TrialWarnBefore = 48 * time.Hour
)

// Limits son las capacidades de un plan; se aplican en el backend, no solo en la interfaz.
type Limits struct {
	DailyScans   int // 0 = ilimitado
	Monitors     int
	DailyMonitor bool // permite frecuencia diaria
	PDF          bool
	Brand        bool // PDF con marca propia
	APIKey       bool
}

// LimitsFor devuelve los límites de un plan (desconocido = gratis).
func LimitsFor(plan string) Limits {
	switch plan {
	case PlanPro:
		return Limits{Monitors: 3, PDF: true}
	case PlanAgency:
		return Limits{Monitors: 25, DailyMonitor: true, PDF: true, Brand: true, APIKey: true}
	}
	return Limits{DailyScans: 3}
}

// Account es el usuario visto desde la facturación.
type Account struct {
	ID          string
	Email       string
	Plan        string
	TrialEndsAt *time.Time
	CustomerID  string // cliente de Stripe, vacío si nunca pagó
}

// EffectivePlan aplica la prueba: un usuario gratis con prueba vigente cuenta como Pro.
func (a Account) EffectivePlan(now time.Time) string {
	if (a.Plan == PlanFree || a.Plan == "") && a.TrialEndsAt != nil && now.Before(*a.TrialEndsAt) {
		return PlanPro
	}
	if a.Plan == "" {
		return PlanFree
	}
	return a.Plan
}

// Subscription es el estado de una suscripción de Stripe.
type Subscription struct {
	UserID     string
	CustomerID string
	SubID      string
	Status     string
	PeriodEnd  *time.Time
	Plan       string // plan de ShieldScan que otorga mientras esté vigente
}

// Entitled indica si el estado de Stripe da acceso al plan de pago.
// past_due conserva el acceso (periodo de gracia mientras Stripe reintenta el cobro).
func Entitled(status string) bool {
	switch status {
	case "active", "trialing", "past_due":
		return true
	}
	return false
}

// GrantedPlan es el plan que corresponde a la suscripción ahora mismo.
func (s Subscription) GrantedPlan() string {
	if Entitled(s.Status) && (s.Plan == PlanPro || s.Plan == PlanAgency) {
		return s.Plan
	}
	return PlanFree
}

// Errores comunes.
var (
	ErrBadSignature  = errors.New("billing: firma de webhook inválida")
	ErrTrialUsed     = errors.New("billing: la prueba gratis ya se usó")
	ErrNotConfigured = errors.New("billing: Stripe no está configurado")
)
