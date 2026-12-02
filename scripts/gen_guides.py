"""Genera las páginas de guía SEO (HTML estático), sitemap.xml y robots.txt. by FR · FRPROGRAMITY
Uso: python -I scripts/gen_guides.py   (escribe en app/web/)"""
import html
import pathlib

SITE = "https://shieldscan.example"  # reemplazar por el dominio real
OUT = pathlib.Path(__file__).resolve().parent.parent / "app" / "web"

HSTS_DOCS = "https://developer.mozilla.org/docs/Web/HTTP/Headers/Strict-Transport-Security"
GUIDES = [
    dict(slug="hsts-nginx", title="Cómo agregar HSTS en Nginx",
         desc="Activa HSTS en Nginx paso a paso para obligar a usar HTTPS y subir tu nota de seguridad.",
         why="HSTS le dice al navegador que tu sitio solo debe abrirse por HTTPS. Sin él, un atacante en la misma red puede degradar la conexión a HTTP.",
         steps=[("Nginx", 'add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;'),
                ("Recarga", "sudo nginx -t && sudo systemctl reload nginx")],
         docs=HSTS_DOCS),
    dict(slug="hsts-apache", title="Cómo agregar HSTS en Apache",
         desc="Configura la cabecera HSTS en Apache con mod_headers.",
         why="Con HSTS el navegador recuerda usar HTTPS durante un año, aunque el usuario escriba http://.",
         steps=[("Activa el módulo", "sudo a2enmod headers"),
                ("VirtualHost 443", 'Header always set Strict-Transport-Security "max-age=31536000; includeSubDomains"'),
                ("Recarga", "sudo apachectl configtest && sudo systemctl reload apache2")],
         docs=HSTS_DOCS),
    dict(slug="hsts-cloudflare", title="Cómo activar HSTS en Cloudflare",
         desc="Activa HSTS desde el panel de Cloudflare en menos de un minuto.",
         why="Cloudflare añade la cabecera por ti, sin tocar el servidor de origen.",
         steps=[("Panel", "SSL/TLS → Edge Certificates → HTTP Strict Transport Security (HSTS) → Enable HSTS"),
                ("Valores recomendados", "Max-Age: 12 meses · Include subdomains: sí · No-Sniff: sí")],
         docs="https://developers.cloudflare.com/ssl/edge-certificates/additional-options/http-strict-transport-security/"),
    dict(slug="hsts-vercel", title="Cómo agregar HSTS en Vercel",
         desc="Añade HSTS y otras cabeceras de seguridad en vercel.json.",
         why="Vercel sirve HTTPS por defecto, pero no envía HSTS con tu preferencia salvo que lo configures.",
         steps=[("vercel.json", '{"headers":[{"source":"/(.*)","headers":[{"key":"Strict-Transport-Security","value":"max-age=31536000; includeSubDomains"}]}]}')],
         docs="https://vercel.com/docs/project-configuration#headers"),
    dict(slug="hsts-wordpress", title="Cómo agregar HSTS en WordPress",
         desc="Activa HSTS en WordPress con .htaccess o un plugin de seguridad.",
         why="WordPress no envía HSTS por defecto; se añade a nivel de servidor.",
         steps=[(".htaccess (Apache)", '<IfModule mod_headers.c>\n  Header always set Strict-Transport-Security "max-age=31536000; includeSubDomains"\n</IfModule>'),
                ("Alternativa", "Plugin de seguridad con opción HSTS (p. ej. Really Simple SSL → Ajustes → Recomendado)")],
         docs="https://developer.wordpress.org/advanced-administration/security/https/"),
    dict(slug="csp-nginx", title="Cómo configurar una Content-Security-Policy en Nginx",
         desc="Crea una CSP sin unsafe-inline ni comodines para frenar el XSS.",
         why="La CSP limita de dónde se cargan scripts y recursos. Evita 'unsafe-inline' y '*', que la vuelven casi inútil.",
         steps=[("Nginx", "add_header Content-Security-Policy \"default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'\" always;"),
                ("Pruébala primero", "add_header Content-Security-Policy-Report-Only \"default-src 'self'\" always;")],
         docs="https://developer.mozilla.org/docs/Web/HTTP/CSP"),
    dict(slug="cookies-seguras", title="Cómo proteger tus cookies: Secure, HttpOnly y SameSite",
         desc="Marca tus cookies de sesión con Secure, HttpOnly y SameSite para evitar robos de sesión y CSRF.",
         why="Una cookie sin estas banderas puede leerse con JavaScript, viajar por HTTP o enviarse desde otros sitios.",
         steps=[("Cabecera", "Set-Cookie: sesion=abc123; Path=/; Secure; HttpOnly; SameSite=Lax"),
                ("Nginx (proxy)", "proxy_cookie_flags ~ secure httponly samesite=lax;")],
         docs="https://developer.mozilla.org/docs/Web/HTTP/Cookies"),
    dict(slug="spf-dmarc", title="Cómo configurar SPF y DMARC en tu dominio",
         desc="Evita que suplanten tu correo con registros DNS SPF y DMARC.",
         why="SPF y DMARC indican qué servidores pueden enviar correo en nombre de tu dominio.",
         steps=[("SPF (TXT en @)", "v=spf1 include:_spf.tuproveedor.com -all"),
                ("DMARC (TXT en _dmarc)", "v=DMARC1; p=quarantine; rua=mailto:dmarc@tudominio.com")],
         docs="https://dmarc.org/overview/"),
]

CSS = ("body{font:16px/1.6 Inter,system-ui,sans-serif;background:#0B1020;color:#E8ECF8;margin:0}"
       "main{max-width:760px;margin:0 auto;padding:32px 20px}a{color:#00E5A8}"
       "pre{background:#141A2E;padding:16px;border-radius:14px;overflow:auto;font:14px/1.5 'JetBrains Mono',monospace}"
       "h1{font-family:'Space Grotesk',sans-serif}footer{opacity:.8;font-size:14px;margin-top:40px}")
CREDIT = "© 2026 ShieldScan · by FR · FRPROGRAMITY"


def esc(s):
    return html.escape(s, quote=True)


def page(g):
    steps = "".join(f"<h2>{esc(n)}</h2><pre><code>{esc(c)}</code></pre>" for n, c in g["steps"])
    url = f"{SITE}/guias/{g['slug']}.html"
    return f"""<!DOCTYPE html>
<html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{esc(g['title'])} · ShieldScan</title>
<meta name="description" content="{esc(g['desc'])}">
<link rel="canonical" href="{url}">
<meta property="og:type" content="article"><meta property="og:title" content="{esc(g['title'])}">
<meta property="og:description" content="{esc(g['desc'])}"><meta property="og:url" content="{url}">
<meta name="twitter:card" content="summary">
<style>{CSS}</style></head><body><main>
<p><a href="/">← ShieldScan</a> · <a href="/guias/">Guías</a></p>
<h1>{esc(g['title'])}</h1>
<p>{esc(g['why'])}</p>{steps}
<p>Documentación: <a href="{g['docs']}" rel="noopener">{g['docs']}</a></p>
<p><a href="/">Escanea tu sitio gratis</a> y comprueba si ya quedó arreglado.</p>
<footer>{CREDIT}</footer></main></body></html>"""


def index():
    items = "".join(f'<li><a href="/guias/{g["slug"]}.html">{esc(g["title"])}</a></li>' for g in GUIDES)
    return f"""<!DOCTYPE html>
<html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Guías de seguridad web · ShieldScan</title>
<meta name="description" content="Guías paso a paso para arreglar HSTS, CSP, cookies, SPF y DMARC en Nginx, Apache, Cloudflare, Vercel y WordPress.">
<link rel="canonical" href="{SITE}/guias/"><style>{CSS}</style></head><body><main>
<p><a href="/">← ShieldScan</a></p><h1>Guías de seguridad web</h1><ul>{items}</ul>
<footer>{CREDIT}</footer></main></body></html>"""


d = OUT / "guias"
d.mkdir(parents=True, exist_ok=True)
(d / "index.html").write_text(index(), encoding="utf-8")
for g in GUIDES:
    (d / f"{g['slug']}.html").write_text(page(g), encoding="utf-8")
urls = [f"{SITE}/", f"{SITE}/precios", f"{SITE}/guias/"] + [f"{SITE}/guias/{g['slug']}.html" for g in GUIDES]
(OUT / "sitemap.xml").write_text(
    '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n'
    + "".join(f"  <url><loc>{u}</loc></url>\n" for u in urls) + "</urlset>\n", encoding="utf-8")
(OUT / "robots.txt").write_text(f"User-agent: *\nAllow: /\nSitemap: {SITE}/sitemap.xml\n", encoding="utf-8")
print(f"{len(GUIDES)} guías generadas")
