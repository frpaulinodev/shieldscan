# ShieldScan — caso de estudio · by FR · FRPROGRAMITY

## El problema
Muchos negocios pequeños publican sitios con HTTPS mal configurado, cabeceras ausentes o certificados a punto de
vencer, y no tienen quien se los explique en lenguaje simple.

## La solución
ShieldScan analiza de forma pasiva un dominio, da una nota A–F y, por cada fallo, explica el riesgo y cómo
corregirlo en Nginx, Apache, Cloudflare, Vercel y WordPress. Incluye historial, monitoreo con alertas por email,
reporte PDF con marca y un badge para el sitio del cliente. Modelo: Gratis / Pro $7 / Agency $25.

## Stack y por qué
- **Go**: un binario pequeño, concurrencia simple para escanear y un worker de monitoreo.
- **Flutter**: un código para web, Android e iOS, con goldens para evitar regresiones visuales.
- **PostgreSQL + goose**: migraciones reversibles; **Stripe** para pagos; **Docker distroless** y **GitHub Actions**.

## Retos técnicos
- **SSRF**: la IP se valida dentro de `net.Dialer.Control` (evita DNS rebinding), cada redirección (máx. 5), puertos 80/443,
  IPv6 privadas, `169.254/16` y `100.64/10`. Tests con localhost, 10.x, `[::1]`, DNS hacia IP privada y redirección privada.
- **Pagos**: webhooks verificados por firma e idempotentes (`stripe_events`); permisos por plan aplicados en el backend.
- **Monitoreo**: worker con lotes e intervalos, alertas solo cuando baja la nota o el certificado vence <14 días.
- **Privacidad**: IPs como hash con sal, purga a 7/30 días, exportar y borrar cuenta.

## Métricas e impacto
Contador público de fallos detectados y sitios que mejoraron su nota (`GET /api/impact`); KPIs en
[`METRICS.md`](METRICS.md). Calidad: tests Go con `-race`, 58 tests Flutter, E2E Playwright y carga con k6.
Meta de negocio: ≥ $1,000 en 12 meses (~15 suscriptores Pro).

## Demo
Pendiente de desplegar (requiere cuentas del dueño): ver [`DEPLOY.md`](DEPLOY.md) y `PENDIENTE-DUENO.md`.
Código: este repositorio.

---
© 2026 ShieldScan · by FR · FRPROGRAMITY
