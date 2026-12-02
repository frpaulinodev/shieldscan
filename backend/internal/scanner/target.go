package scanner

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Target es el sitio a analizar; guarda en caché la respuesta HTTPS compartida entre chequeos.
type Target struct {
	URL  *url.URL
	Host string

	once sync.Once
	resp *Response
	err  error
}

// Response es lo mínimo que los chequeos necesitan de la respuesta HTTPS.
type Response struct {
	Header  http.Header
	Cookies []*http.Cookie
}

func NewTarget(raw string) (*Target, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("URL inválida")
	}
	return &Target{URL: u, Host: u.Hostname()}, nil
}

// Fetch obtiene (una sola vez) la respuesta HTTPS del sitio.
func (t *Target) Fetch(ctx context.Context) (*Response, error) {
	t.once.Do(func() {
		get := func(u string) (*Response, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
			if err != nil {
				return nil, err
			}
			r, err := newClient(true).Do(req)
			if err != nil {
				return nil, err
			}
			r.Body.Close()
			return &Response{Header: r.Header, Cookies: r.Cookies()}, nil
		}
		t.resp, t.err = get("https://" + t.Host + t.URL.EscapedPath())
		if t.err != nil {
			t.resp, t.err = get(t.URL.String())
		}
	})
	return t.resp, t.err
}

func newClient(follow bool) *http.Client {
	c := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 5 * time.Second},
	}
	if !follow {
		c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return c
}

// CheckPublicHost es la protección SSRF actual (resolución previa). Se endurece en la Fase 3.
func CheckPublicHost(ctx context.Context, host string) error {
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return errors.New("no se pudo resolver el dominio")
	}
	for _, ip := range ips {
		if isBlocked(ip.IP) {
			return errors.New("dirección privada o reservada no permitida")
		}
	}
	return nil
}

func isBlocked(a net.IP) bool {
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsUnspecified() || a.IsMulticast()
}
