// Package httpapi expone la API HTTP: handlers, middleware y errores. by FR · FRPROGRAMITY
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"shieldscan/internal/auth"
	"shieldscan/internal/config"
	"shieldscan/internal/scanner"
)

type Server struct {
	cfg        config.Config
	checks     []scanner.Check
	lim        *limiter
	badges     BadgeSource
	accounts   AccountStore
	impact     ImpactSource
	bstore     BillingStore
	pay        Payments
	hook       WebhookHandler
	users      UserStore
	monitors   MonitorStore
	lock       *auth.Lockout
	impactSalt string
	scan       scanFunc // inyectable en tests
}

type scanFunc func(ctx context.Context, raw string, checks []scanner.Check) (*scanner.Report, error)

func New(cfg config.Config, checks []scanner.Check) *Server {
	return &Server{cfg: cfg, checks: checks, lim: newLimiter(), lock: auth.NewLockout(5, 15*time.Minute), scan: scanner.Scan}
}

// Handler devuelve el router con middleware aplicado.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("GET /.well-known/security.txt", handleSecurityTxt)
	mux.HandleFunc("POST /api/scan", s.handleScan)
	mux.HandleFunc("POST /api/report", s.handleReport)
	mux.HandleFunc("GET /api/impact", s.handleImpact)
	mux.HandleFunc("GET /badge/{host}", s.handleBadge)
	mux.HandleFunc("GET /api/account/export", s.handleExport)
	mux.Handle("DELETE /api/account", auth.CSRF(http.HandlerFunc(s.handleDeleteAccount)))
	s.billingRoutes(mux)
	return s.logging(s.secureHeaders(s.cors(mux)))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	uid, plan := s.identity(r)
	if plan == planFree {
		key := ip
		if uid != "" {
			key = "u:" + uid
		}
		if ok, wait := s.lim.allow(key, s.cfg.FreeDailyMax); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			writeError(w, http.StatusTooManyRequests, "Límite gratis de 3 escaneos/día. Pásate a Pro.")
			return
		}
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil || len(body.URL) > 2048 {
		writeError(w, http.StatusBadRequest, "Solicitud inválida")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	rep, err := s.scan(ctx, body.URL, s.checks)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if h := hostOf(rep.URL); h != "" {
		s.recordImpact(ctx, h, rep.Score, len(rep.Findings))
	}
	writeJSON(w, http.StatusOK, rep)
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o := r.Header.Get("Origin")
		switch {
		case s.cfg.AllowOrigin == "*":
			w.Header().Set("Access-Control-Allow-Origin", "*")
		case o != "" && o == s.cfg.AllowOrigin:
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Api-Key, X-CSRF-Token")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// secureHeaders: la API se aplica a sí misma lo que recomienda.
func (s *Server) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Cross-Origin-Resource-Policy", "same-site")
		next.ServeHTTP(w, r)
	})
}

func handleSecurityTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("Contact: mailto:security@shieldscan.example\n" +
		"Expires: 2027-12-31T23:59:59.000Z\n" +
		"Preferred-Languages: es, en\n" +
		"Policy: https://shieldscan.example/SECURITY.md\n" +
		"# ShieldScan · by FR · FRPROGRAMITY\n"))
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "ms", time.Since(start).Milliseconds())
	})
}

// limiter: token bucket por clave (IP). Capacidad = máximo diario; se rellena de forma continua
// en 24 h. En memoria; migrar a BD/Redis al conectar pgx (ver PENDIENTE-DUENO).
type limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter() *limiter { return &limiter{buckets: map[string]*bucket{}, now: time.Now} }

// allow consume un token; si no hay, devuelve cuánto esperar (Retry-After).
func (l *limiter) allow(key string, max int) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: float64(max), last: now}
		l.buckets[key] = b
	}
	rate := float64(max) / (24 * time.Hour).Seconds() // tokens por segundo
	b.tokens = min(float64(max), b.tokens+now.Sub(b.last).Seconds()*rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / rate * float64(time.Second))
}
