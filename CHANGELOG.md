# Changelog · ShieldScan · by FR · FRPROGRAMITY
Formato [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versionado semántico.

## [0.13.0] - 2026-12-03
### Añadido
- Fase 6: Checkout, Portal, webhooks idempotentes, prueba de 7 días con aviso, límites por plan en la API, registro/login argon2id y API keys Agency.

## [0.12.0] - 2026-12-02
### Añadido
- README renovado (capturas, diagrama Mermaid, stack, cómo correrlo), `docs/ARCHITECTURE.md` y `docs/PORTFOLIO.md`.

## [0.11.0] - 2026-12-02
### Añadido
- Dependabot semanal (Go, pub, GitHub Actions, Docker) en `.github/dependabot.yml`.
- Workflow `weekly.yml`: govulncheck, auditoría de dependencias Go/Flutter y autoescaneo; abre un issue si la nota baja de A.
### Cambiado
- `report.PDF` dividido en funciones pequeñas (sin cambio de comportamiento).

## [0.10.0] - 2026-12-02
### Añadido
- Contador público de impacto: `GET /api/impact` (fallos detectados, sitios que mejoraron) y tarjetas en la landing; migración `00004_impact.sql` (agregados; dominios solo como hash con sal).
- SEO: meta descripción, Open Graph, canonical, JSON-LD, `sitemap.xml`, `robots.txt` y 8 guías estáticas (HSTS en Nginx/Apache/Cloudflare/Vercel/WordPress, CSP, cookies, SPF/DMARC) generadas con `scripts/gen_guides.py`.
- Analítica sin cookies (Plausible) y CSP de Firebase actualizada.
- `docs/METRICS.md` y `docs/LAUNCH.md`; variable `IP_HASH_SALT`.

## [0.9.0] - Despliegue: Dockerfile distroless, Fly/Render, Firebase Hosting, workflow staging/producción.
## [0.8.0] - Pruebas: cobertura Go, goldens, E2E, k6 y CI.
## [0.7.0] - Documentos legales, consentimiento, exportar y borrar cuenta.
## [0.5.0] - Sistema de diseño y pantallas.
## [0.4.0] - Nuevos chequeos, PDF, monitoreo y badge.
