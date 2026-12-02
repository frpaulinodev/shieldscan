package scanner

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

func TestIsBlockedRanges(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1": true, "10.1.2.3": true, "172.16.0.1": true, "192.168.1.1": true,
		"169.254.169.254": true, "100.64.0.1": true, "0.0.0.0": true, "::1": true,
		"fe80::1": true, "fd00::1": true, "::ffff:10.0.0.1": true, "224.0.0.1": true,
		"8.8.8.8": false, "1.1.1.1": false, "2606:4700:4700::1111": false,
	}
	for ip, want := range cases {
		if got := isBlocked(net.ParseIP(ip)); got != want {
			t.Errorf("isBlocked(%s)=%v, quería %v", ip, got, want)
		}
	}
}

func TestScanBlocksPrivateTargets(t *testing.T) {
	for _, target := range []string{"localhost", "127.0.0.1", "10.0.0.5", "[::1]", "https://169.254.169.254/latest"} {
		if _, err := Scan(context.Background(), target, nil); err == nil {
			t.Errorf("%s debió bloquearse", target)
		}
	}
}

func TestControlBlocksPortsAndDNSRebinding(t *testing.T) {
	// "localhost" resuelve a una IP privada: el bloqueo ocurre dentro del dial, tras resolver.
	for _, addr := range []string{"localhost:80", "localhost:443", "8.8.8.8:22", "8.8.8.8:8080"} {
		c, err := safeDialer().DialContext(context.Background(), "tcp", addr)
		if err == nil {
			c.Close()
			t.Errorf("dial a %s debió fallar", addr)
		}
	}
}

func TestRedirectToPrivateIPBlocked(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Redirect(w, r, "http://10.0.0.1/admin", http.StatusFound)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	allowForTest = func(ip net.IP, p int) bool { return ip.IsLoopback() && p == port }
	defer func() { allowForTest = nil }()

	if _, err := newClient(true).Get(srv.URL); err == nil {
		t.Fatal("la redirección a 10.0.0.1 debió bloquearse")
	}
	if hits != 1 {
		t.Fatalf("hits=%d", hits)
	}
}

func TestRedirectLimitAndPort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	allowForTest = func(ip net.IP, p int) bool { return ip.IsLoopback() && p == port }
	defer func() { allowForTest = nil }()
	if _, err := newClient(true).Get(srv.URL + "/a"); err == nil {
		t.Fatal("debió fallar por exceso de redirecciones")
	}
	allowForTest = nil
	req, _ := http.NewRequest("GET", "http://example.com:8080/", nil)
	if checkRedirect(req, nil) == nil {
		t.Fatal("puerto 8080 debió bloquearse")
	}
}
