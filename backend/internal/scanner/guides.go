package scanner

import "strings"

const docsMDN = "https://developer.mozilla.org/docs/Web/HTTP/Headers/"

func hdrGuides(name, val string) map[string]string {
	return map[string]string{
		"nginx":      "add_header " + name + ` "` + val + `" always;`,
		"apache":     "Header always set " + name + ` "` + val + `"`,
		"cloudflare": "Rules > Transform Rules > Modify Response Header > Set static: " + name + " = " + val,
		"vercel":     `vercel.json → "headers": [{"source":"/(.*)","headers":[{"key":"` + name + `","value":"` + val + `"}]}]`,
		"wordpress":  "Plugin 'HTTP Headers' o en functions.php: add_action('send_headers', fn() => header('" + name + ": " + val + "'));",
	}
}

type guide struct {
	g    map[string]string
	docs string
}

var guideByID = map[string]guide{
	"hdr-Strict-Transport-Security": {hdrGuides("Strict-Transport-Security", "max-age=31536000; includeSubDomains"), docsMDN + "Strict-Transport-Security"},
	"hdr-Content-Security-Policy":   {hdrGuides("Content-Security-Policy", "default-src 'self'"), docsMDN + "Content-Security-Policy"},
	"hdr-X-Frame-Options":           {hdrGuides("X-Frame-Options", "DENY"), docsMDN + "X-Frame-Options"},
	"hdr-X-Content-Type-Options":    {hdrGuides("X-Content-Type-Options", "nosniff"), docsMDN + "X-Content-Type-Options"},
	"hdr-Referrer-Policy":           {hdrGuides("Referrer-Policy", "strict-origin-when-cross-origin"), docsMDN + "Referrer-Policy"},
	"hdr-Permissions-Policy":        {hdrGuides("Permissions-Policy", "camera=(), microphone=(), geolocation=()"), docsMDN + "Permissions-Policy"},
	"redirect": {map[string]string{
		"nginx":      `server { listen 80; return 301 https://$host$request_uri; }`,
		"apache":     "RewriteEngine On\nRewriteCond %{HTTPS} off\nRewriteRule ^ https://%{HTTP_HOST}%{REQUEST_URI} [R=301,L]",
		"cloudflare": "SSL/TLS > Edge Certificates > activa 'Always Use HTTPS'",
		"vercel":     "Vercel redirige a HTTPS automáticamente; verifica que el dominio tenga certificado.",
		"wordpress":  "Ajustes > Generales: usa https:// en las dos URL y añade el redirect en .htaccess.",
	}, "https://developer.mozilla.org/docs/Web/Security/Transport_Layer_Security"},
	"csp-unsafe-inline": {hdrGuides("Content-Security-Policy", "script-src 'self' 'nonce-<aleatorio>'"), docsMDN + "Content-Security-Policy/script-src"},
	"csp-wildcard":      {hdrGuides("Content-Security-Policy", "default-src 'self' https://cdn.tudominio.com"), docsMDN + "Content-Security-Policy"},
	"tls":               {certGuides, docsTLS},
	"cert":              {certGuides, docsTLS},
	"chain":             {certGuides, docsTLS},
	"tlsver": {certGuide(
		"ssl_protocols TLSv1.2 TLSv1.3;",
		"SSLProtocol -all +TLSv1.2 +TLSv1.3",
		"SSL/TLS > Edge Certificates > Minimum TLS Version: 1.2",
		"Vercel solo sirve TLS 1.2 o superior; no requiere cambios.",
		"Pide a tu hosting desactivar TLS 1.0/1.1 (o hazlo en el panel del servidor).",
	), "https://developer.mozilla.org/docs/Web/Security/Transport_Layer_Security"},
	"securitytxt": {map[string]string{
		"nginx":      `location = /.well-known/security.txt { alias /var/www/security.txt; }`,
		"apache":     "Coloca el archivo en /.well-known/security.txt de tu DocumentRoot.",
		"cloudflare": "Crea el archivo en tu origen o usa un Worker que responda en /.well-known/security.txt.",
		"vercel":     "Guarda el archivo en public/.well-known/security.txt.",
		"wordpress":  "Sube security.txt a /.well-known/ con FTP o el plugin 'security.txt'.",
	}, "https://securitytxt.org/"},
}

func certGuide(nginx, apache, cf, vercel, wp string) map[string]string {
	return map[string]string{"nginx": nginx, "apache": apache, "cloudflare": cf, "vercel": vercel, "wordpress": wp}
}

var certGuides = certGuide(
	"sudo certbot --nginx -d tudominio.com && sudo certbot renew --dry-run",
	"sudo certbot --apache -d tudominio.com && sudo certbot renew --dry-run",
	"SSL/TLS > Overview: modo 'Full (strict)'; Cloudflare renueva el certificado de borde solo.",
	"Vercel emite y renueva el certificado solo; revisa Settings > Domains.",
	"Pide a tu hosting activar Let's Encrypt (cPanel > SSL/TLS Status > Run AutoSSL).",
)

const docsTLS = "https://letsencrypt.org/docs/"

var cookieGuide = hdrGuides("Set-Cookie", "sesion=...; Secure; HttpOnly; SameSite=Lax")

// Enrich añade guías por plataforma y enlace a la documentación.
func Enrich(fs []Finding) []Finding {
	for i, f := range fs {
		if f.Severity == "ok" {
			continue
		}
		if g, ok := guideByID[f.ID]; ok {
			fs[i].Guides, fs[i].Docs = g.g, g.docs
		} else if strings.HasPrefix(f.ID, "cookie-") || strings.HasPrefix(f.ID, "samesite-") {
			fs[i].Guides, fs[i].Docs = cookieGuide, docsMDN+"Set-Cookie"
		}
	}
	return fs
}
