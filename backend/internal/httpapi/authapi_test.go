package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/config"
	"shieldscan/internal/store"
)

type fakeUsers struct {
	hash     string
	sessions []string
	logout   int
}

func (f *fakeUsers) CreateUserWithConsent(_ context.Context, email, h string, ok bool, _ time.Time) (string, error) {
	if !ok {
		return "", store.ErrTermsNotAccepted
	}
	f.hash = h
	return "u1", nil
}
func (f *fakeUsers) UserByEmail(_ context.Context, e string) (string, string, error) {
	if e == "a@b.com" {
		return "u1", f.hash, nil
	}
	return "", "", store.ErrNotFound
}
func (f *fakeUsers) CreateSession(_ context.Context, _, h string, _ time.Time) error {
	f.sessions = append(f.sessions, h)
	return nil
}
func (f *fakeUsers) DeleteSession(context.Context, string) error { f.logout++; return nil }

func authCall(s *Server, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.RemoteAddr = "1.2.3.4:5"
	req.AddCookie(&http.Cookie{Name: "ss_csrf", Value: "t"})
	req.Header.Set("X-CSRF-Token", "t")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	return rec
}

func TestRegistroYLogin(t *testing.T) {
	s := New(config.Config{}, nil)
	fu := &fakeUsers{}
	s.SetUsers(fu)
	reg := `{"email":"A@b.com","password":"una-clave-larga-1","acceptTerms":true}`
	r := authCall(s, "/api/auth/register", reg)
	if r.Code != 201 || !strings.Contains(r.Header().Get("Set-Cookie"), "HttpOnly") || !strings.Contains(r.Header().Get("Set-Cookie"), "Secure") {
		t.Fatalf("registro: %d %v", r.Code, r.Header())
	}
	if !strings.HasPrefix(fu.hash, "$argon2id$") {
		t.Error("la contraseña debe guardarse con argon2id")
	}
	if r := authCall(s, "/api/auth/register", `{"email":"x@b.com","password":"una-clave-larga-1"}`); r.Code != 400 {
		t.Errorf("sin aceptar términos: %d", r.Code)
	}
	if r := authCall(s, "/api/auth/register", `{"email":"x@b.com","password":"corta","acceptTerms":true}`); r.Code != 400 {
		t.Errorf("contraseña corta: %d", r.Code)
	}
	if r := authCall(s, "/api/auth/register", `{"email":"nada","password":"una-clave-larga-1","acceptTerms":true}`); r.Code != 400 {
		t.Errorf("email inválido: %d", r.Code)
	}
	if r := authCall(s, "/api/auth/login", `{"email":"a@b.com","password":"una-clave-larga-1"}`); r.Code != 200 {
		t.Errorf("login: %d", r.Code)
	}
	if r := authCall(s, "/api/auth/logout", ``); r.Code != 204 || fu.logout != 0 {
		t.Errorf("logout sin cookie: %d", r.Code)
	}
}

func TestLoginBloqueoTras5Fallos(t *testing.T) {
	s := New(config.Config{}, nil)
	fu := &fakeUsers{}
	h, _ := auth.HashPassword("la-buena-clave-1")
	fu.hash = h
	s.SetUsers(fu)
	for i := 0; i < 5; i++ {
		if r := authCall(s, "/api/auth/login", `{"email":"a@b.com","password":"mala"}`); r.Code != 401 {
			t.Fatalf("intento %d: %d", i, r.Code)
		}
	}
	r := authCall(s, "/api/auth/login", `{"email":"a@b.com","password":"la-buena-clave-1"}`)
	if r.Code != 429 || r.Header().Get("Retry-After") == "" {
		t.Errorf("bloqueo: %d", r.Code)
	}
}

func TestAuthSinCSRFYSinBD(t *testing.T) {
	s := New(config.Config{}, nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/auth/login", strings.NewReader("{}")))
	if rec.Code != 403 {
		t.Errorf("sin CSRF: %d", rec.Code)
	}
	if r := authCall(s, "/api/auth/login", `{}`); r.Code != 503 {
		t.Errorf("sin BD: %d", r.Code)
	}
}
