package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"sync"
	"time"
)

// APIKeyPrefix es el prefijo visible de las API keys.
const APIKeyPrefix = "ss_live_"

// NewAPIKey genera una key; el texto plano se muestra UNA sola vez y solo se guarda el hash.
func NewAPIKey() (plain, prefix, hash string, err error) {
	b := make([]byte, 24)
	if _, err = rand.Read(b); err != nil {
		return
	}
	plain = APIKeyPrefix + hex.EncodeToString(b)
	return plain, plain[:len(APIKeyPrefix)+4], HashToken(plain), nil
}

// HashToken devuelve el SHA-256 en hexadecimal (API keys y tokens de sesión).
func HashToken(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// NewToken genera un token aleatorio de 256 bits (sesiones, CSRF).
func NewToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// SessionCookie crea la cookie de sesión: HttpOnly; Secure; SameSite=Lax.
func SessionCookie(token string, ttl time.Duration) *http.Cookie {
	return &http.Cookie{
		Name: "ss_session", Value: token, Path: "/", MaxAge: int(ttl.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
}

const (
	csrfCookie = "ss_csrf"
	csrfHeader = "X-CSRF-Token"
)

// CSRF aplica doble envío de cookie: los métodos que cambian estado deben traer el
// header X-CSRF-Token igual a la cookie ss_csrf. Las peticiones con X-Api-Key no usan cookies y se eximen.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			if _, err := r.Cookie(csrfCookie); err != nil {
				if t, err := NewToken(); err == nil {
					http.SetCookie(w, &http.Cookie{Name: csrfCookie, Value: t, Path: "/", Secure: true, SameSite: http.SameSiteLaxMode})
				}
			}
		default:
			if r.Header.Get("X-Api-Key") == "" {
				c, err := r.Cookie(csrfCookie)
				h := r.Header.Get(csrfHeader)
				if err != nil || h == "" || subtle.ConstantTimeCompare([]byte(c.Value), []byte(h)) != 1 {
					http.Error(w, `{"error":"CSRF inválido"}`, http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Lockout bloquea temporalmente tras N intentos fallidos.
type Lockout struct {
	mu       sync.Mutex
	max      int
	duration time.Duration
	fails    map[string]int
	until    map[string]time.Time
	now      func() time.Time
}

func NewLockout(max int, d time.Duration) *Lockout {
	return &Lockout{max: max, duration: d, fails: map[string]int{}, until: map[string]time.Time{}, now: time.Now}
}

// Locked indica si la clave (email o IP) está bloqueada y hasta cuándo.
func (l *Lockout) Locked(key string) (bool, time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if u, ok := l.until[key]; ok {
		if l.now().Before(u) {
			return true, u
		}
		delete(l.until, key)
		delete(l.fails, key)
	}
	return false, time.Time{}
}

// Fail registra un intento fallido; al llegar al máximo bloquea la clave.
func (l *Lockout) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fails[key]++
	if l.fails[key] >= l.max {
		l.until[key] = l.now().Add(l.duration)
	}
}

// Success limpia los intentos fallidos.
func (l *Lockout) Success(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
	delete(l.until, key)
}
