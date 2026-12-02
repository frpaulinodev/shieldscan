// Package httpapi expone la API HTTP: handlers, middleware y errores. by FR · FRPROGRAMITY
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"shieldscan/internal/config"
	"shieldscan/internal/scanner"
)

type Server struct {
	cfg    config.Config
	checks []scanner.Check
	lim    *limiter
}

func New(cfg config.Config, checks []scanner.Check) *Server {
	return &Server{cfg: cfg, checks: checks, lim: &limiter{count: map[string]int{}}}
}

// Handler devuelve el router con middleware aplicado.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.HandleFunc("POST /api/scan", s.handleScan)
	return s.logging(s.cors(mux))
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
	pro := s.cfg.ProKey != "" && r.Header.Get("X-Api-Key") == s.cfg.ProKey
	if !pro && !s.lim.allow(ip, s.cfg.FreeDailyMax) {
		writeError(w, http.StatusTooManyRequests, "Límite gratis de 3 escaneos/día. Pásate a Pro.")
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	rep, err := scanner.Scan(ctx, body.URL, s.checks)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", s.cfg.AllowOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Api-Key")
		if r.Method == http.MethodOptions {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "ms", time.Since(start).Milliseconds())
	})
}

// limiter: límite gratuito de N escaneos por IP al día (en memoria; Fase 3 lo mueve a BD).
type limiter struct {
	mu    sync.Mutex
	count map[string]int
	day   int
}

func (l *limiter) allow(ip string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if d := time.Now().YearDay(); d != l.day {
		l.day, l.count = d, map[string]int{}
	}
	l.count[ip]++
	return l.count[ip] <= max
}
