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
		NetDialer: &net.Dialer{Timeout: 5 * time.Second},
		Config:    &tls.Config{ServerName: t.Host, MinVersion: tls.VersionTLS10}, // #nosec G402 -- se audita la versión, no se impone
	}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(t.Host, "443"))
	if err != nil {
		return []Finding{{"tls", "Certificado SSL/TLS", "high", "No hay HTTPS válido: " + err.Error(), "Instala un certificado gratuito (Let's Encrypt)."}}
	}
	st := conn.(*tls.Conn).ConnectionState()
	conn.Close()
	return tlsFindings(st.PeerCertificates[0].NotAfter, st.Version)
}

func tlsFindings(notAfter time.Time, version uint16) []Finding {
	var f []Finding
	days := int(time.Until(notAfter).Hours() / 24)
	switch {
	case days < 0:
		f = append(f, Finding{"cert", "Vencimiento del certificado", "high", "El certificado está vencido.", "Renueva el certificado."})
	case days < 15:
		f = append(f, Finding{"cert", "Vencimiento del certificado", "medium", fmt.Sprintf("Vence en %d días.", days), "Activa la renovación automática."})
	default:
		f = append(f, Finding{"cert", "Vencimiento del certificado", "ok", fmt.Sprintf("Válido por %d días más.", days), ""})
	}
	if version < tls.VersionTLS12 {
		f = append(f, Finding{"tlsver", "Versión de TLS", "high", "Usa TLS antiguo (<1.2).", "Desactiva TLS 1.0/1.1."})
	} else {
		f = append(f, Finding{"tlsver", "Versión de TLS", "ok", "Usa TLS 1.2 o superior.", ""})
	}
	return f
}
