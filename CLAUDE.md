# CLAUDE.md — ShieldScan · by FR · FRPROGRAMITY

Eres el ingeniero principal de **ShieldScan**, un micro-SaaS que analiza la seguridad pública de sitios web
(HTTPS, certificado, cabeceras, cookies, DNS) y explica cómo arreglar cada problema.
**Objetivo de negocio:** llegar a ≥ $1,000 de ingresos en 12 meses (unos 15 suscriptores Pro).

---

## 0. Reglas de trabajo (obligatorias)

1. **Trabaja fase por fase**, en el orden de este archivo. No empieces la siguiente fase hasta cumplir el
   "Criterio de terminado" de la actual.
2. Al empezar cada fase, escribe un plan corto en `docs/PROGRESS.md`. Al terminarla, marca cada punto como hecho.
3. **Después de cada cambio:** compila, corre el linter y los tests. Si algo falla, arréglalo antes de seguir.
4. **Un commit por cada tarea**, con mensajes en español: `feat:`, `fix:`, `test:`, `docs:`, `style:`, `sec:`.
5. **MODO AUTÓNOMO — el dueño está durmiendo. NO hagas preguntas ni esperes respuestas.**
   - Si algo es ambiguo, elige la opción más razonable, anota la decisión en `docs/DECISIONS.md` y sigue.
   - **Nunca hagas (sáltalo y anótalo en `docs/PENDIENTE-DUENO.md`):** gastar dinero, desplegar a producción,
     crear cuentas, usar claves reales de Stripe, `git push`, borrar datos o archivos que no creaste tú.
   - Lo que necesite cuentas externas (Stripe, Fly.io, Firebase, email) se programa completo en **modo test o con
     mocks**, con un `.env.example`, y se deja listo para que el dueño solo ponga sus claves.
   - Si falta una herramienta (k6, Playwright, Docker…), escribe el script o la configuración igual, anótalo como
     pendiente y continúa.
   - Si una tarea falla 3 veces, anótala en `docs/PENDIENTE-DUENO.md` con el error y pasa a la siguiente.
6. **Nunca** subas secretos (claves de Stripe, tokens, `.env`) a git. Usa `.env.example` con valores de ejemplo.
7. **Stack por capa** (la mejor herramienta para cada parte):
   - API: **Go** (`net/http` + `chi`), base de datos con `pgx` y migraciones con `goose`
   - App web/móvil: **Flutter** (Riverpod, go_router, flutter_animate, fl_chart, google_fonts)
   - Base de datos: **PostgreSQL** (SQLite en desarrollo local)
   - Pagos: **Stripe**
   - Infra: **Docker**, Fly.io o Render (API), Firebase Hosting (web)
   - CI: **GitHub Actions**
8. Toda la interfaz va en **español** (con la opción de agregar inglés después mediante i18n).
9. Cada pantalla y cada documento lleva el crédito **"by FR · FRPROGRAMITY"**.
10. El escáner es **solo pasivo**: nunca hace fuerza bruta, fuzzing, explotación ni escaneo de puertos.

---

## Fase 1 — Estructura y calidad del código

- Reorganiza el backend:
  ```
  backend/
    cmd/api/main.go
    internal/scanner/    # un archivo por cada chequeo (tls.go, headers.go, cookies.go, dns.go…)
    internal/httpapi/    # handlers, middleware, errores
    internal/store/      # acceso a datos
    internal/billing/    # Stripe
    internal/auth/
    migrations/
  ```
- Define una interfaz `Check { ID() string; Run(ctx, target) []Finding }` para poder agregar chequeos nuevos sin
  tocar el núcleo.
- Usa `log/slog` para logs estructurados en JSON y configuración por variables de entorno (`internal/config`).
- Reorganiza Flutter por *features*:
  `lib/core/` (tema, router, api_client), `lib/features/scan|auth|history|billing|legal/`.
- Agrega `Makefile` con: `make dev`, `make test`, `make lint`, `make build`.

**Criterio de terminado:** la app funciona igual que antes, `make test` y `make lint` pasan.

---

## Fase 2 — Estructura de datos

Crea migraciones con `goose`:

| Tabla | Campos clave |
|---|---|
| `users` | id (uuid), email (único), password_hash (argon2id), plan (free/pro/agency), created_at, deleted_at |
| `sessions` | id, user_id, token_hash, expires_at |
| `api_keys` | id, user_id, key_hash, prefix, last_used_at, revoked_at |
| `scans` | id, user_id (nullable), target_host, score, grade, findings (jsonb), created_at |
| `monitors` | id, user_id, target_host, frequency (weekly/daily), last_run_at, alert_email |
| `subscriptions` | id, user_id, stripe_customer_id, stripe_sub_id, status, current_period_end |
| `usage_daily` | key (ip_hash o user_id), date, count |
| `audit_log` | id, user_id, action, metadata (jsonb), created_at |

- Las IPs se guardan **solo como hash con sal** y se borran a los 30 días (job de limpieza).
- Los escaneos anónimos se borran a los 7 días; los de usuarios, cuando el usuario lo pida o borre su cuenta.
- Agrega índices en `scans(user_id, created_at)` y `monitors(last_run_at)`.

**Criterio de terminado:** las migraciones suben y bajan limpias, y hay tests del store con una base de datos de
prueba.

---

## Fase 3 — Seguridad (crítica: es un producto de seguridad)

- **SSRF completo:** valida la IP **dentro del `DialContext`** usando `net.Dialer.Control`, no solo antes de
  resolver el dominio. Así se evita el DNS rebinding. Valida también cada redirección (máximo 5) y bloquea IPv6
  privadas, `169.254.0.0/16`, `100.64.0.0/10` y los puertos distintos de 80 y 443.
- **Límites de uso:** por IP y por usuario, con token bucket guardado en la base de datos o en Redis.
  Respuestas `429` con `Retry-After`.
- **Autenticación:** contraseñas con argon2id, sesiones en cookies `HttpOnly; Secure; SameSite=Lax`, protección
  CSRF y bloqueo temporal después de 5 intentos fallidos.
- **API keys:** se muestran una sola vez, se guardan como hash SHA-256 y usan el prefijo visible `ss_live_`.
- **La API se aplica a sí misma lo que recomienda:** HSTS, CSP, nosniff, Referrer-Policy y CORS solo para el
  dominio de la app (no `*` en producción).
- Valida la entrada con un tamaño máximo y aplica timeouts a todo.
- Corre `gosec`, `govulncheck` y `flutter analyze` en CI, con 0 hallazgos altos.
- Escribe `SECURITY.md` (cómo reportar vulnerabilidades) y `/.well-known/security.txt`.
- **El propio ShieldScan debe sacar nota A al escanearse a sí mismo.**

**Criterio de terminado:** los tests de SSRF (localhost, 127.0.0.1, 10.x, [::1], un DNS que resuelve a una IP
privada y una redirección hacia una IP privada) están todos bloqueados.

---

## Fase 4 — Nuevas funciones del escáner

Agrega chequeos pasivos:
- DNS: registros **SPF**, **DMARC**, **CAA** y DNSSEC
- `security.txt` presente
- Contenido mixto (recursos `http://` cargados en una página `https://`)
- Cookies con `SameSite`
- Calidad de la CSP: detectar `unsafe-inline` y `*`
- Cadena del certificado y emisor
- Cada hallazgo debe tener: severidad, explicación simple, **cómo arreglarlo con ejemplos para Nginx, Apache,
  Cloudflare, Vercel y WordPress**, y un enlace a documentación.

Funciones de producto:
- Historial de escaneos con un gráfico de la evolución de la nota (fl_chart)
- **Reporte en PDF** con marca, para usuarios Pro (el plan Agency lo puede personalizar con su logo)
- **Monitoreo** semanal o diario con un worker en Go y alertas por email (Resend o Postmark) cuando baja la nota
  o el certificado vence en menos de 14 días
- Badge público "Protegido por ShieldScan" (SVG) para que los clientes lo pongan en su web; sirve como marketing
  gratis

---

## Fase 5 — Diseño, estética y colores

**Sistema de diseño** en `lib/core/theme/`:

| Token | Oscuro (por defecto) | Claro |
|---|---|---|
| Fondo | `#0B1020` | `#F7F8FC` |
| Superficie | `#141A2E` | `#FFFFFF` |
| Primario (escudo) | `#00E5A8` | `#00B386` |
| Secundario | `#7C5CFF` | `#6A4DF5` |
| OK | `#00E5A8` | `#00A37A` |
| Bajo | `#FFC94D` | `#C98A00` |
| Medio | `#FF8A3D` | `#E06A12` |
| Alto | `#FF4D6D` | `#D92D4B` |
| Texto | `#E8ECF8` | `#141A2E` |

- Tipografía: **Space Grotesk** para títulos e **Inter** para el texto del cuerpo; **JetBrains Mono** para
  código y cabeceras.
- Espaciado en una escala de 4 px; bordes redondeados de 14 px; sombras suaves con glow del color primario en el
  modo oscuro.
- **Animaciones** con `flutter_animate`: medidor de la nota que cuenta de 0 a N, hallazgos que aparecen en
  cascada y un radar animado mientras escanea. Respeta "reducir movimiento" del sistema.
- **Pantallas:** Landing (hero + escáner + beneficios + precios + preguntas frecuentes), Resultado,
  Login/Registro, Dashboard (historial y monitores), Precios, Cuenta, Facturación, Legal.
- **Componentes reutilizables:** `ScoreGauge`, `FindingCard`, `SeverityChip`, `PlanCard`, `EmptyState`,
  `CodeSnippet` (con botón de copiar).
- **Responsive:** móvil (< 600), tablet y escritorio, con un ancho máximo de 1100.
- **Accesibilidad:** contraste AA, semántica para lectores de pantalla, objetivos táctiles de 48 px, y la
  severidad se indica también con un icono y un texto (no solo con el color).
- Botón de cambio entre tema claro y oscuro, que se guarda como preferencia.

**Criterio de terminado:** golden tests de las pantallas principales en móvil y escritorio, en claro y oscuro.

---

## Fase 6 — Monetización

| Plan | Precio | Incluye |
|---|---|---|
| Gratis | $0 | 3 escaneos al día, resultado básico |
| **Pro** | **$7/mes** o $59/año | Escaneos ilimitados, historial, PDF, 3 monitores semanales, alertas |
| Agency | $25/mes | 25 monitores diarios, PDF con su marca, API key, varios clientes |

- **Stripe Checkout** para pagar y el **Customer Portal** para cancelar o cambiar de plan.
- Webhooks (`checkout.session.completed`, `customer.subscription.updated/deleted`, `invoice.payment_failed`)
  verificados con la firma de Stripe e **idempotentes**.
- Bloqueo de funciones según el plan, aplicado **en el backend** (no solo ocultando botones).
- 7 días de prueba de Pro sin tarjeta; email de aviso 2 días antes de que termine.
- Estrategias de ingreso extra: servicio de "Lo arreglo por ti" (FRPROGRAMITY corrige los fallos por un precio
  fijo), un CTA en cada reporte malo, y un programa de afiliados más adelante.
- Usa **modo test de Stripe** hasta que el dueño apruebe pasar a producción.

---

## Fase 7 — Términos, privacidad y legal

Crea en `legal/` (en Markdown, mostrados en la app y con enlaces en el pie de página):
- **Términos y Condiciones:** uso aceptable (solo escanear sitios propios o con permiso), sin garantía, límite
  de responsabilidad, suspensión de cuentas por abuso, cambios en el servicio y ley aplicable (a definir por el
  dueño).
- **Política de Privacidad:** qué datos se recogen (email, escaneos, IP como hash), para qué, cuánto tiempo se
  guardan (ver Fase 2), terceros (Stripe, el proveedor de email, el hosting), derechos del usuario (acceso,
  borrado, exportación) y contacto.
- **Política de Reembolsos:** cancelación en cualquier momento y reembolso en los primeros 7 días.
- **Política de Cookies:** solo cookies esenciales; las analíticas sin cookies.
- **Uso Aceptable** y **Divulgación responsable** (SECURITY.md).
- Casilla obligatoria al registrarse: "Acepto los Términos y la Política de Privacidad".
- Funciones de **exportar mis datos** y **borrar mi cuenta** en la pantalla de Cuenta.
- Añade al inicio de cada documento: *"Plantilla generada; revisar con un abogado antes de lanzar."*
- Crédito: © 2026 ShieldScan · by FR · FRPROGRAMITY.

---

## Fase 8 — Pruebas

- **Go:** tests unitarios de cada chequeo usando `httptest.NewTLSServer` (sin salir a internet), tests de
  tabla para SSRF, tests de webhooks con payloads de ejemplo y `-race`. **Cobertura ≥ 80 %** en
  `internal/scanner` e `internal/billing`.
- **Flutter:** widget tests de los componentes, golden tests de las pantallas y `integration_test` del flujo
  completo (escanear → ver resultado → registrarse → pagar en modo test).
- **E2E:** Playwright contra la web desplegada en staging.
- **Carga:** script de `k6` que simule 50 usuarios y mida p95 < 3 s.
- **Seguridad:** `gosec`, `govulncheck`, y escanear el propio sitio con ShieldScan (debe sacar A).
- **CI (GitHub Actions):** en cada PR corre lint, tests, build y escaneo de seguridad. Bloquea el merge si algo
  falla.

---

## Fase 9 — Despliegue

- `Dockerfile` multi-stage para la API (imagen final `distroless`, usuario no root).
- `fly.toml` o `render.yaml`; PostgreSQL gestionado; secretos en el proveedor, nunca en el repo.
- Flutter web en Firebase Hosting, con cabeceras de seguridad en `firebase.json`.
- Dominio propio y HTTPS. Endpoint `/health` y monitoreo de uptime (UptimeRobot, gratis).
- Entornos `staging` y `production`. **Pide confirmación antes de desplegar a producción.**

---

## Fase 10 — Impacto, métricas y lanzamiento

- Analítica respetuosa con la privacidad (Plausible o Umami, sin cookies).
- KPIs en `docs/METRICS.md`: escaneos al día, conversión de gratis a Pro, MRR, cancelaciones y nota media de los
  sitios escaneados.
- **Impacto:** contador público de "fallos de seguridad detectados" y "sitios que mejoraron su nota".
- SEO de la landing: título, meta descripción, Open Graph, sitemap y páginas de guía ("Cómo agregar HSTS en
  Nginx", etc.) que atraigan tráfico.
- Plan de lanzamiento en `docs/LAUNCH.md`: Product Hunt, r/webdev, r/SideProject, Indie Hackers, comunidades de
  developers (DACC) y LinkedIn.

---

## Fase 11 — Mejoras automáticas (continuas)

- **Dependabot** para Go, Flutter y GitHub Actions.
- Workflow semanal programado en CI: `govulncheck`, auditoría de dependencias y escanear el propio sitio. Si la
  nota baja de A, abre un issue automáticamente.
- Después de cada fase, haz una **auto-revisión** y anota en `docs/PROGRESS.md`:
  1. ¿Hay código duplicado o funciones de más de 50 líneas? → refactoriza.
  2. ¿Hay pantallas sin estado de carga, error o vacío? → agrégalos.
  3. ¿Hay textos que no explican claramente cómo arreglar el problema? → mejóralos.
  4. ¿Faltan tests de algo nuevo? → escríbelos.
  5. Propón las 3 mejoras de mayor impacto para la siguiente iteración.
- Lleva un `CHANGELOG.md` con versionado semántico.

---

## Fase 12 — Documentación y portafolio

- `README.md` actualizado: capturas de pantalla, GIF de demo, arquitectura (diagrama en Mermaid), stack y cómo
  correrlo.
- `docs/PORTFOLIO.md`: el problema, la solución, el stack y por qué se eligió, los retos técnicos (SSRF, pagos,
  monitoreo), métricas e impacto, y enlaces a la demo. Escrito para mostrar a clientes de FRPROGRAMITY.
- `docs/ARCHITECTURE.md` con el flujo request → scanner → store → worker → email.

---

## Cómo arrancar

Lee este archivo completo, revisa el código actual, crea `docs/PROGRESS.md` con el plan de la **Fase 1** y
empieza. Al terminar cada fase, haz un resumen corto de lo hecho y de lo que sigue.
