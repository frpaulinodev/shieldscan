package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/store"
)

// AccountStore es lo que necesitan los endpoints de cuenta (lo implementa *store.Store).
type AccountStore interface {
	UserBySession(ctx context.Context, tokenHash string, now time.Time) (string, error)
	ExportUser(ctx context.Context, userID string) (*store.UserExport, error)
	DeleteUser(ctx context.Context, userID string) error
	Audit(ctx context.Context, userID, action string, metaJSON []byte) error
}

// SetAccountStore habilita exportar y borrar la cuenta.
func (s *Server) SetAccountStore(a AccountStore) { s.accounts = a }

// sessionUser autentica por la cookie de sesión; escribe el error y devuelve false si falla.
func (s *Server) sessionUser(w http.ResponseWriter, r *http.Request) (string, bool) {
	if s.accounts == nil {
		writeError(w, http.StatusServiceUnavailable, "Cuentas no disponibles")
		return "", false
	}
	c, err := r.Cookie("ss_session")
	if err != nil || c.Value == "" {
		writeError(w, http.StatusUnauthorized, "Inicia sesión")
		return "", false
	}
	id, err := s.accounts.UserBySession(r.Context(), auth.HashToken(c.Value), time.Now())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "Sesión inválida o vencida")
		return "", false
	}
	return id, true
}

// handleExport devuelve todos los datos del usuario como JSON descargable.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	exp, err := s.accounts.ExportUser(r.Context(), id)
	if err != nil {
		slog.Error("export falló", "err", err)
		writeError(w, http.StatusInternalServerError, "No se pudo exportar")
		return
	}
	_ = s.accounts.Audit(r.Context(), id, "account.export", []byte(`{}`))
	w.Header().Set("Content-Disposition", `attachment; filename="shieldscan-mis-datos.json"`)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, exp)
}

// handleDeleteAccount borra la cuenta y, por cascada, escaneos, sesiones, claves y monitores.
func (s *Server) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionUser(w, r)
	if !ok {
		return
	}
	// El audit_log conserva la acción sin datos personales (user_id pasa a NULL al borrar).
	_ = s.accounts.Audit(r.Context(), id, "account.delete", []byte(`{}`))
	if err := s.accounts.DeleteUser(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Cuenta no encontrada")
			return
		}
		slog.Error("borrado de cuenta falló", "err", err)
		writeError(w, http.StatusInternalServerError, "No se pudo borrar la cuenta")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "ss_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}
