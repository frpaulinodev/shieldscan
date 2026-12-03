package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"shieldscan/internal/badge"
	"shieldscan/internal/report"
)

// Planes temporales por clave de API, hasta tener autenticación real + Stripe (ver PENDIENTE-DUENO).
const (
	planFree   = "free"
	planPro    = "pro"
	planAgency = "agency"
)

func keyMatches(got, want string) bool {
	return want != "" && subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// plan resuelve el plan de la petición (cuenta real o clave de entorno). El bloqueo se hace en el backend.
func (s *Server) plan(r *http.Request) string {
	_, p := s.identity(r)
	return p
}

// keyPlan: planes temporales por clave de entorno, para cuando no hay base de datos.
func (s *Server) keyPlan(r *http.Request) string {
	k := r.Header.Get("X-Api-Key")
	switch {
	case keyMatches(k, s.cfg.AgencyKey):
		return planAgency
	case keyMatches(k, s.cfg.ProKey):
		return planPro
	}
	return planFree
}

// BadgeSource entrega la nota pública de un host (lo implementa *store.Store).
type BadgeSource interface {
	PublicGrade(ctx context.Context, host string) (grade string, ok bool, err error)
}

// SetBadgeSource habilita las notas reales del badge; sin fuente muestra "sin verificar".
func (s *Server) SetBadgeSource(b BadgeSource) { s.badges = b }

var hostRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// handleBadge sirve el SVG público. Nunca escanea: solo lee la última nota guardada.
func (s *Server) handleBadge(w http.ResponseWriter, r *http.Request) {
	host := strings.ToLower(strings.TrimSuffix(r.PathValue("host"), ".svg"))
	if len(host) > 253 || !hostRe.MatchString(host) {
		writeError(w, http.StatusBadRequest, "Dominio inválido")
		return
	}
	grade, known := "", false
	if s.badges != nil {
		g, ok, err := s.badges.PublicGrade(r.Context(), host)
		if err != nil {
			slog.Error("badge: consulta falló", "err", err)
		} else if ok && badge.Valid(g) {
			grade, known = g, true
		}
	}
	h := w.Header()
	h.Set("Content-Type", "image/svg+xml; charset=utf-8")
	h.Set("Cache-Control", "public, max-age=3600")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin") // se incrusta en webs de terceros
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'none'; sandbox")
	_, _ = w.Write(badge.SVG(grade, known))
}

type reportRequest struct {
	URL   string `json:"url"`
	Brand *struct {
		Name  string `json:"name"`
		Color string `json:"color"`    // #rrggbb
		Logo  string `json:"logoJpeg"` // base64
	} `json:"brand"`
}

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// handleReport escanea y devuelve el PDF. Solo Pro/Agency; la marca propia solo Agency.
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	plan := s.plan(r)
	if plan == planFree {
		writeError(w, http.StatusPaymentRequired, "El reporte PDF es del plan Pro.")
		return
	}
	var req reportRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil || len(req.URL) > 2048 {
		writeError(w, http.StatusBadRequest, "Solicitud inválida")
		return
	}
	var b report.Branding
	if req.Brand != nil {
		if plan != planAgency {
			writeError(w, http.StatusForbidden, "La marca personalizada es del plan Agency.")
			return
		}
		var err error
		if b, err = parseBrand(req.Brand.Name, req.Brand.Color, req.Brand.Logo); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	rep, err := s.scan(ctx, req.URL, s.checks)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	pdf, err := report.PDF(rep, b)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="shieldscan-report.pdf"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
	_, _ = w.Write(pdf)
}

type errString string

func (e errString) Error() string { return string(e) }

func parseBrand(name, color, logoB64 string) (report.Branding, error) {
	var b report.Branding
	b.Name = strings.TrimSpace(name)
	if len([]rune(b.Name)) > 60 {
		return b, errString("El nombre de marca admite hasta 60 caracteres")
	}
	if color != "" {
		if !colorRe.MatchString(color) {
			return b, errString("El color debe ser #rrggbb")
		}
		for i := 0; i < 3; i++ {
			v, _ := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
			b.Color[i] = float64(v) / 255
		}
		if b.Color == [3]float64{} {
			b.Color[2] = 1.0 / 255 // negro: el valor cero significa "color por defecto"
		}
	}
	if logoB64 != "" {
		raw, err := base64.StdEncoding.DecodeString(logoB64)
		if err != nil {
			return b, errString("El logo debe ir en base64")
		}
		b.LogoJPEG = raw
	}
	return b, nil
}
