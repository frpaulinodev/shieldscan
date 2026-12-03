package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/billing"
	"shieldscan/internal/store"
)

const sessionTTL = 30 * 24 * time.Hour

// UserStore es lo que necesitan registro, login y logout (lo implementa *store.Store).
type UserStore interface {
	CreateUserWithConsent(ctx context.Context, email, passwordHash string, accepted bool, now time.Time) (string, error)
	UserByEmail(ctx context.Context, email string) (id, hash string, err error)
	CreateSession(ctx context.Context, userID, tokenHash string, expires time.Time) error
	DeleteSession(ctx context.Context, tokenHash string) error
}

// MonitorStore es lo que necesitan los endpoints de monitores.
type MonitorStore interface {
	CountMonitors(ctx context.Context, userID string) (int, error)
	CreateMonitor(ctx context.Context, userID, host, freq, email string) (string, error)
}

// SetUsers habilita registro, login y logout.
func (s *Server) SetUsers(u UserStore) { s.users = u }

// SetMonitors habilita la creación de monitores con límites por plan.
func (s *Server) SetMonitors(m MonitorStore) { s.monitors = m }

// billingRoutes registra auth, facturación y monitores (todas las que cambian estado llevan CSRF).
func (s *Server) billingRoutes(mux *http.ServeMux) {
	post := func(path string, h http.HandlerFunc) { mux.Handle("POST "+path, auth.CSRF(h)) }
	post("/api/auth/register", s.handleRegister)
	post("/api/auth/login", s.handleLogin)
	post("/api/auth/logout", s.handleLogout)
	post("/api/billing/checkout", s.handleCheckout)
	post("/api/billing/portal", s.handlePortal)
	post("/api/billing/trial", s.handleTrial)
	post("/api/account/apikey", s.handleAPIKey)
	post("/api/monitors", s.handleCreateMonitor)
	mux.HandleFunc("GET /api/billing/status", s.handleBillingStatus)
	mux.HandleFunc("POST /api/billing/webhook", s.handleStripeWebhook)
}

type credentials struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	AcceptTerms bool   `json:"acceptTerms"`
}

func (s *Server) readCreds(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var c credentials
	if s.users == nil {
		writeError(w, http.StatusServiceUnavailable, "Cuentas no disponibles")
		return c, false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, "Solicitud inválida")
		return c, false
	}
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	if _, err := mail.ParseAddress(c.Email); err != nil || len(c.Email) > 254 {
		writeError(w, http.StatusBadRequest, "Email inválido")
		return c, false
	}
	return c, true
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID string) bool {
	tok, err := auth.NewToken()
	if err == nil {
		err = s.users.CreateSession(r.Context(), userID, auth.HashToken(tok), time.Now().Add(sessionTTL))
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "No se pudo iniciar sesión")
		return false
	}
	http.SetCookie(w, auth.SessionCookie(tok, sessionTTL))
	return true
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	c, ok := s.readCreds(w, r)
	if !ok {
		return
	}
	if len(c.Password) < 10 || len(c.Password) > 200 {
		writeError(w, http.StatusBadRequest, "La contraseña debe tener entre 10 y 200 caracteres")
		return
	}
	if !c.AcceptTerms {
		writeError(w, http.StatusBadRequest, store.ErrTermsNotAccepted.Error())
		return
	}
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Error interno")
		return
	}
	id, err := s.users.CreateUserWithConsent(r.Context(), c.Email, hash, true, time.Now())
	if err != nil {
		// Mensaje genérico: no revela si el email ya existe.
		slog.Warn("registro falló", "err", err)
		writeError(w, http.StatusBadRequest, "No se pudo crear la cuenta con esos datos")
		return
	}
	if s.startSession(w, r, id) {
		writeJSON(w, http.StatusCreated, map[string]string{"email": c.Email})
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	c, ok := s.readCreds(w, r)
	if !ok {
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	for _, k := range []string{"e:" + c.Email, "ip:" + ip} {
		if locked, until := s.lock.Locked(k); locked {
			w.Header().Set("Retry-After", strconv.Itoa(int(time.Until(until).Seconds())+1))
			writeError(w, http.StatusTooManyRequests, "Demasiados intentos. Espera unos minutos.")
			return
		}
	}
	id, hash, err := s.users.UserByEmail(r.Context(), c.Email)
	good := false
	if err == nil {
		good, _ = auth.CheckPassword(c.Password, hash)
	}
	if !good {
		s.lock.Fail("e:" + c.Email)
		s.lock.Fail("ip:" + ip)
		writeError(w, http.StatusUnauthorized, "Email o contraseña incorrectos")
		return
	}
	s.lock.Success("e:" + c.Email)
	if s.startSession(w, r, id) {
		writeJSON(w, http.StatusOK, map[string]string{"email": c.Email})
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("ss_session"); err == nil && s.users != nil {
		_ = s.users.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: "ss_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

type monitorReq struct {
	Host      string `json:"host"`
	Frequency string `json:"frequency"`
	Email     string `json:"email"`
}

// handleCreateMonitor aplica en el backend los límites de monitores y frecuencia de cada plan.
func (s *Server) handleCreateMonitor(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionUser(w, r)
	if !ok || s.monitors == nil || s.bstore == nil {
		if ok {
			writeError(w, http.StatusServiceUnavailable, "Monitores no disponibles")
		}
		return
	}
	var req monitorReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Solicitud inválida")
		return
	}
	req.Host = strings.ToLower(strings.TrimSpace(req.Host))
	if !hostRe.MatchString(req.Host) || (req.Frequency != "weekly" && req.Frequency != "daily") {
		writeError(w, http.StatusBadRequest, "Dominio o frecuencia inválidos")
		return
	}
	acc, err := s.bstore.AccountByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Cuenta no encontrada")
		return
	}
	if req.Email == "" {
		req.Email = acc.Email
	}
	lim := billing.LimitsFor(acc.EffectivePlan(time.Now()))
	n, err := s.monitors.CountMonitors(r.Context(), id)
	switch {
	case err != nil:
		writeError(w, http.StatusInternalServerError, "Error interno")
	case n >= lim.Monitors:
		writeError(w, http.StatusPaymentRequired, "Llegaste al límite de monitores de tu plan.")
	case req.Frequency == "daily" && !lim.DailyMonitor:
		writeError(w, http.StatusForbidden, "El monitoreo diario es del plan Agency.")
	default:
		mid, err := s.monitors.CreateMonitor(r.Context(), id, req.Host, req.Frequency, req.Email)
		if err == nil {
			writeJSON(w, http.StatusCreated, map[string]string{"id": mid})
			return
		}
		writeError(w, http.StatusInternalServerError, "No se pudo crear el monitor")
	}
}
