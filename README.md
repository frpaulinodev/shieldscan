# 🛡️ ShieldScan — by FR · FRPROGRAMITY

Micro-SaaS que revisa la seguridad básica de cualquier sitio web en 10 segundos y explica cómo arreglar cada problema.

## Qué revisa
- Redirección HTTP → HTTPS
- Certificado SSL (validez y días hasta que vence) y versión de TLS
- 6 cabeceras de seguridad (HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy, Permissions-Policy)
- Versión del servidor expuesta
- Cookies sin `Secure` / `HttpOnly`

Resultado: nota de 0 a 100 y calificación de A a F, con la solución de cada fallo.

## Stack
| Parte | Tecnología | Por qué |
|---|---|---|
| API | **Go** (solo librería estándar) | Rápida, un único binario, fácil de desplegar |
| App | **Flutter** (web, Android, iOS) | Un solo código para todas las plataformas |
| Pagos (siguiente paso) | Stripe / Lemon Squeezy | Suscripción Pro |

## Cómo correrlo
```bash
# API
cd backend && go run .                     # http://localhost:8080

# App
cd app && flutter create . --platforms=web,android,ios   # genera las carpetas de plataforma (solo la primera vez)
flutter pub get
flutter run -d chrome --dart-define=API_URL=http://localhost:8080
```
Para usuarios Pro: define `SHIELDSCAN_PRO_KEY` en el servidor y envía `X-Api-Key` en las peticiones.

## Modelo de negocio
- **Gratis:** 3 escaneos al día por IP
- **Pro, $7/mes:** escaneos ilimitados, monitoreo semanal y alertas
- **Meta:** 12–15 suscriptores Pro, unos $1,000 al año

## Seguridad del propio producto
- Protección contra SSRF: bloquea IPs privadas, loopback y link-local
- Timeouts en todas las peticiones y límite de tamaño en la entrada
- Solo hace análisis pasivo: no ataca ni explota vulnerabilidades

## Legal
La política de privacidad y los términos de uso están dentro de la app (pie de página). Los términos exigen que solo se escaneen sitios propios o con permiso.

## Próximos pasos
1. Desplegar la API en Fly.io o Render (plan gratis) y la app en Firebase Hosting
2. Conectar Stripe Checkout para el plan Pro
3. Monitoreo semanal con cron y alertas por email
4. Publicarlo en Product Hunt, Reddit (r/webdev, r/SideProject) y en DACC

---
© 2026 FRPROGRAMITY · by FR
