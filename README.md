# 🛡️ ShieldScan — by FR · FRPROGRAMITY

Micro-SaaS que revisa la seguridad pública de un sitio web (HTTPS, certificado, cabeceras, cookies, DNS) en segundos
y explica cómo arreglar cada problema (Nginx, Apache, Cloudflare, Vercel, WordPress). Solo análisis **pasivo**.

## Capturas
| Landing (escritorio, oscuro) | Landing (móvil, claro) |
|---|---|
| ![Landing](docs/img/landing_escritorio_oscuro.png) | ![Landing móvil](docs/img/landing_movil_claro.png) |

| Panel con historial | Precios |
|---|---|
| ![Panel](docs/img/panel_escritorio_oscuro.png) | ![Precios](docs/img/precios_escritorio_claro.png) |

> GIF de demo: pendiente de grabar con la app corriendo (ver `docs/PENDIENTE-DUENO.md`). Las capturas son los golden tests.

## Arquitectura
```mermaid
flowchart LR
  U[Usuario / Flutter web] -->|POST /api/scan| API[API Go · httpapi]
  API --> RL[Límites + auth + CSRF]
  API --> SC[scanner: checks pasivos + SSRF guard]
  SC -->|HTTPS/DNS| T[(Sitio objetivo)]
  API --> ST[(store · PostgreSQL)]
  W[Worker monitor] --> ST
  W --> SC
  W -->|alertas| M[Mailer · Resend]
  API <-->|Checkout + webhooks| S[Stripe]
```
Detalle en [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).

## Stack
| Capa | Tecnología |
|---|---|
| API | Go (`net/http`), `pgx`, `goose` |
| App web/móvil | Flutter (Riverpod, go_router, flutter_animate, fl_chart) |
| Datos | PostgreSQL (SQLite en local) |
| Pagos | Stripe (modo test) |
| Infra / CI | Docker distroless, Fly.io/Render, Firebase Hosting, GitHub Actions |

## Qué revisa
Redirección HTTP→HTTPS, certificado y cadena, TLS, cabeceras de seguridad, filtración de versión del servidor,
cookies (`Secure`/`HttpOnly`/`SameSite`), calidad de la CSP, contenido mixto, `security.txt`, DNS (SPF, DMARC, CAA, DNSSEC).
Resultado: nota 0–100 y A–F, con solución para cada fallo.

## Cómo correrlo
```bash
cp .env.example .env        # si existe; ver backend/internal/config para las variables
make dev                    # API en http://localhost:8080
cd app && flutter pub get
flutter run -d chrome --dart-define=API_URL=http://localhost:8080
make test                   # go test -race + flutter test
make lint                   # go vet, gofmt, flutter analyze
make build                  # binario Go + flutter build web
```

## Planes
Gratis (3 escaneos/día) · Pro $7/mes o $59/año · Agency $25/mes. Aplicado en el backend.

## Más documentación
[`ARCHITECTURE`](docs/ARCHITECTURE.md) · [`PORTFOLIO`](docs/PORTFOLIO.md) · [`DEPLOY`](docs/DEPLOY.md) ·
[`METRICS`](docs/METRICS.md) · [`LAUNCH`](docs/LAUNCH.md) · [`SECURITY`](SECURITY.md) · [`CHANGELOG`](CHANGELOG.md)

---
© 2026 ShieldScan · by FR · FRPROGRAMITY
