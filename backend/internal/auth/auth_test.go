package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAPIKey(t *testing.T) {
	plain, prefix, hash, err := NewAPIKey()
	if err != nil || !strings.HasPrefix(plain, "ss_live_") || !strings.HasPrefix(plain, prefix) {
		t.Fatalf("key inválida: %q %q %v", plain, prefix, err)
	}
	if hash != HashToken(plain) || len(hash) != 64 || strings.Contains(hash, plain) {
		t.Fatal("hash SHA-256 incorrecto")
	}
}

func TestSessionCookieFlags(t *testing.T) {
	c := SessionCookie("tok", time.Hour)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("flags: %+v", c)
	}
}

func TestLockout(t *testing.T) {
	l := NewLockout(5, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := 0; i < 4; i++ {
		l.Fail("a@b.c")
	}
	if locked, _ := l.Locked("a@b.c"); locked {
		t.Fatal("no debía bloquear con 4 fallos")
	}
	l.Fail("a@b.c")
	if locked, _ := l.Locked("a@b.c"); !locked {
		t.Fatal("debía bloquear con 5 fallos")
	}
	now = now.Add(2 * time.Minute)
	if locked, _ := l.Locked("a@b.c"); locked {
		t.Fatal("el bloqueo debía expirar")
	}
}

func TestCSRF(t *testing.T) {
	h := CSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	ck := rec.Result().Cookies()
	if len(ck) != 1 {
		t.Fatal("GET debía emitir cookie CSRF")
	}

	post := func(token string, withCookie bool) int {
		r := httptest.NewRequest("POST", "/", nil)
		if withCookie {
			r.AddCookie(ck[0])
		}
		if token != "" {
			r.Header.Set("X-CSRF-Token", token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Code
	}
	if post("", true) != 403 || post("mal", true) != 403 || post(ck[0].Value, false) != 403 {
		t.Fatal("POST sin token válido debía dar 403")
	}
	if post(ck[0].Value, true) != 204 {
		t.Fatal("POST con token válido debía pasar")
	}
}
