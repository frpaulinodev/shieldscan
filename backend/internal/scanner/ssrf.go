package scanner

import (
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"time"
)

const maxRedirects = 5

var errBlocked = errors.New("dirección privada o reservada no permitida")

// Rangos extra que net.IP no clasifica como privados. by FR · FRPROGRAMITY
var extraBlocked = mustCIDRs(
	"0.0.0.0/8",       // "esta red"
	"100.64.0.0/10",   // CGNAT
	"169.254.0.0/16",  // link-local / metadatos de nube
	"192.0.0.0/24",    // IETF
	"192.0.2.0/24",    // TEST-NET-1
	"198.18.0.0/15",   // benchmarking
	"198.51.100.0/24", // TEST-NET-2
	"203.0.113.0/24",  // TEST-NET-3
	"240.0.0.0/4",     // reservado
	"64:ff9b::/96",    // NAT64
	"2001:db8::/32",   // documentación IPv6
	"fe80::/10",       // link-local IPv6
	"fc00::/7",        // ULA IPv6
)

func mustCIDRs(list ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(list))
	for _, c := range list {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

// isBlocked indica si la IP no es de internet público (SSRF).
func isBlocked(a net.IP) bool {
	if a == nil {
		return true
	}
	if v4 := a.To4(); v4 != nil {
		a = v4
	}
	if a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() ||
		a.IsUnspecified() || a.IsMulticast() || a.IsInterfaceLocalMulticast() {
		return true
	}
	for _, n := range extraBlocked {
		if n.Contains(a) {
			return true
		}
	}
	return false
}

// allowForTest permite a los tests alcanzar un servidor local concreto. Siempre nil en producción.
var allowForTest func(ip net.IP, port int) bool

// Ganchos solo para tests (nil en producción): reescribir la dirección de destino,
// confiar en la CA del servidor de prueba y simular la resolución DNS.
var (
	testRewrite func(addr string) string
	testRoots   *x509.CertPool
	lookupIP    = net.DefaultResolver.LookupIPAddr
)

// tlsAddr es la dirección HTTPS del host.
func tlsAddr(host string) string {
	a := net.JoinHostPort(host, "443")
	if testRewrite != nil {
		a = testRewrite(a)
	}
	return a
}

// safeControl se ejecuta DENTRO del dial, con la IP ya resuelta: evita el DNS rebinding.
func safeControl(_, address string, _ syscall.RawConn) error {
	host, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if allowForTest != nil && allowForTest(ip, port) {
		return nil
	}
	if port != 80 && port != 443 {
		return fmt.Errorf("puerto %d no permitido", port)
	}
	if isBlocked(ip) {
		return errBlocked
	}
	return nil
}

func safeDialer() *net.Dialer {
	return &net.Dialer{Timeout: 5 * time.Second, Control: safeControl}
}

// checkRedirect limita a 5 saltos y valida esquema y puerto de cada redirección
// (la IP se valida en el dial).
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("demasiadas redirecciones")
	}
	if s := req.URL.Scheme; s != "http" && s != "https" {
		return errors.New("esquema de redirección no permitido")
	}
	if p := req.URL.Port(); p != "" && p != "80" && p != "443" && allowForTest == nil {
		return errors.New("puerto de redirección no permitido")
	}
	return nil
}
