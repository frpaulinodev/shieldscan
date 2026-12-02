// ShieldScan API — escáner de seguridad web. by FR · FRPROGRAMITY
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type Finding struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Severity string `json:"severity"` // ok | low | medium | high
	Detail   string `json:"detail"`
	Fix      string `json:"fix,omitempty"`
}

type Report struct {
	URL       string    `json:"url"`
	Score     int       `json:"score"`
	Grade     string    `json:"grade"`
	ScannedAt time.Time `json:"scannedAt"`
	Findings  []Finding `json:"findings"`
}

var penalty = map[string]int{"ok": 0, "low": 4, "medium": 10, "high": 20}

// ---- Protección SSRF: nunca escanear redes privadas ----
func isPublicHost(ctx context.Context, host string) error {
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return errors.New("no se pudo resolver el dominio")
	}
	for _, ip := range ips {
		a := ip.IP
		if a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsUnspecified() || a.IsMulticast() {
			return errors.New("dirección privada o reservada no permitida")
		}
	}
	return nil
}

func normalize(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("URL inválida")
	}
	return u, nil
}

func client(follow bool) *http.Client {
	c := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 5 * time.Second},
	}
	if !follow {
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return c
}

func scan(ctx context.Context, u *url.URL) (*Report, error) {
	host := u.Hostname()
	if err := isPublicHost(ctx, host); err != nil {
		return nil, err
	}
	var f []Finding
	add := func(id, title, sev, detail, fix string) { f = append(f, Finding{id, title, sev, detail, fix}) }

	// 1. HTTP -> HTTPS
	if r, err := client(false).Get("http://" + host); err == nil {
		loc := r.Header.Get("Location")
		r.Body.Close()
		if r.StatusCode >= 300 && r.StatusCode < 400 && strings.HasPrefix(loc, "https://") {
			add("redirect", "Redirección a HTTPS", "ok", "HTTP redirige a HTTPS.", "")
		} else {
			add("redirect", "Redirección a HTTPS", "medium", "La versión HTTP no redirige a HTTPS.", "Configura un redirect 301 de http:// a https://.")
		}
	}

	// 2. TLS y certificado
	d := &net.Dialer{Timeout: 5 * time.Second}
	if conn, err := tls.DialWithDialer(d, "tcp", host+":443", &tls.Config{ServerName: host}); err != nil {
		add("tls", "Certificado SSL/TLS", "high", "No hay HTTPS válido: "+err.Error(), "Instala un certificado gratuito (Let's Encrypt).")
	} else {
		st := conn.ConnectionState()
		conn.Close()
		days := int(time.Until(st.PeerCertificates[0].NotAfter).Hours() / 24)
		switch {
		case days < 0:
			add("cert", "Vencimiento del certificado", "high", "El certificado está vencido.", "Renueva el certificado.")
		case days < 15:
			add("cert", "Vencimiento del certificado", "medium", fmt.Sprintf("Vence en %d días.", days), "Activa la renovación automática.")
		default:
			add("cert", "Vencimiento del certificado", "ok", fmt.Sprintf("Válido por %d días más.", days), "")
		}
		if st.Version < tls.VersionTLS12 {
			add("tlsver", "Versión de TLS", "high", "Usa TLS antiguo (<1.2).", "Desactiva TLS 1.0/1.1.")
		} else {
			add("tlsver", "Versión de TLS", "ok", "Usa TLS 1.2 o superior.", "")
		}
	}

	// 3. Cabeceras de seguridad
	resp, err := client(true).Get("https://" + host + u.EscapedPath())
	if err != nil {
		resp, err = client(true).Get(u.String())
	}
	if err != nil {
		return nil, errors.New("el sitio no respondió")
	}
	resp.Body.Close()
	h := resp.Header
	headers := []struct{ name, sev, fix string }{
		{"Strict-Transport-Security", "medium", "Añade: Strict-Transport-Security: max-age=31536000; includeSubDomains"},
		{"Content-Security-Policy", "medium", "Define una CSP, p. ej.: default-src 'self'"},
		{"X-Frame-Options", "low", "Añade: X-Frame-Options: DENY (evita clickjacking)"},
		{"X-Content-Type-Options", "low", "Añade: X-Content-Type-Options: nosniff"},
		{"Referrer-Policy", "low", "Añade: Referrer-Policy: strict-origin-when-cross-origin"},
		{"Permissions-Policy", "low", "Añade: Permissions-Policy: camera=(), microphone=(), geolocation=()"},
	}
	for _, hd := range headers {
		if h.Get(hd.name) != "" {
			add("hdr-"+hd.name, hd.name, "ok", "Presente.", "")
		} else {
			add("hdr-"+hd.name, hd.name, hd.sev, "Falta esta cabecera.", hd.fix)
		}
	}

	// 4. Fuga de información del servidor
	if s := h.Get("Server") + h.Get("X-Powered-By"); strings.ContainsAny(s, "0123456789") {
		add("leak", "Versión del servidor expuesta", "low", "Revela: "+s, "Oculta versiones (server_tokens off / quitar X-Powered-By).")
	}

	// 5. Cookies
	for _, c := range resp.Cookies() {
		if !c.Secure || !c.HttpOnly {
			add("cookie-"+c.Name, "Cookie insegura: "+c.Name, "medium", "Le falta Secure y/o HttpOnly.", "Marca las cookies con Secure; HttpOnly; SameSite=Lax.")
		}
	}

	score := 100
	for _, x := range f {
		score -= penalty[x.Severity]
	}
	if score < 0 {
		score = 0
	}
	grade := "F"
	for _, g := range []struct {
		min int
		g   string
	}{{90, "A"}, {80, "B"}, {65, "C"}, {50, "D"}} {
		if score >= g.min {
			grade = g.g
			break
		}
	}
	return &Report{URL: u.String(), Score: score, Grade: grade, ScannedAt: time.Now().UTC(), Findings: f}, nil
}

// ---- Límite gratuito: N escaneos por IP al día ----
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

func main() {
	lim := &limiter{count: map[string]int{}}
	proKey := os.Getenv("SHIELDSCAN_PRO_KEY") // los usuarios Pro no tienen límite

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("POST /api/scan", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		pro := proKey != "" && r.Header.Get("X-Api-Key") == proKey
		if !pro && !lim.allow(ip, 3) {
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{"error": "Límite gratis de 3 escaneos/día. Pásate a Pro."})
			return
		}
		var body struct{ URL string `json:"url"` }
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
		u, err := normalize(body.URL)
		if err == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			defer cancel()
			var rep *Report
			if rep, err = scan(ctx, u); err == nil {
				json.NewEncoder(w).Encode(rep)
				return
			}
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	})

	cors := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Api-Key")
			if r.Method == http.MethodOptions {
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("ShieldScan API by FR en :" + port)
	log.Fatal(http.ListenAndServe(":"+port, cors(mux)))
}
