package scanner

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"
)

type TLSCheck struct{}

func (TLSCheck) ID() string { return "tls" }

func (TLSCheck) Run(ctx context.Context, t *Target) []Finding {
	d := &tls.Dialer{
		NetDialer: safeDialer(),
		Config:    &tls.Config{ServerName: t.Host, MinVersion: tls.VersionTLS10}, // #nosec G402 -- se audita la versión, no se impone
	}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(t.Host, "443"))
	if err != nil {
		return []Finding{{ID: "tls", Title: "Certificado SSL/TLS", Severity: "high", Detail: "No hay HTTPS válido: " + err.Error(), Fix: "Instala un certificado gratuito (Let's Encrypt)."}}
	}
	st := conn.(*tls.Conn).ConnectionState()
	conn.Close()
	return tlsFindings(st.PeerCertificates[0].NotAfter, st.Version)
}

func tlsFindings(notAfter time.Time, version uint16) []Finding {
	var f []Finding
	days := int(time.Until(notAfter).Hours() / 24)
	switch {
	case time.Until(notAfter) < 0:
		f = append(f, Finding{ID: "cert", Title: "Vencimiento del certificado", Severity: "high", Detail: "El certificado está vencido.", Fix: "Renueva el certificado."})
	case days < 15:
		d := days
		f = append(f, Finding{ID: "cert", Title: "Vencimiento del certificado", Severity: "medium", Detail: fmt.Sprintf("Vence en %d días.", days), Fix: "Activa la renovación automática.", DaysLeft: &d})
	default:
		f = append(f, Finding{ID: "cert", Title: "Vencimiento del certificado", Severity: "ok", Detail: fmt.Sprintf("Válido por %d días más.", days), Fix: "", DaysLeft: &days})
	}
	if version < tls.VersionTLS12 {
		f = append(f, Finding{ID: "tlsver", Title: "Versión de TLS", Severity: "high", Detail: "Usa TLS antiguo (<1.2).", Fix: "Desactiva TLS 1.0/1.1."})
	} else {
		f = append(f, Finding{ID: "tlsver", Title: "Versión de TLS", Severity: "ok", Detail: "Usa TLS 1.2 o superior.", Fix: ""})
	}
	return f
}
