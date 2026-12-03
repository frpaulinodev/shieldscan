# PROGRESS — ShieldScan · by FR · FRPROGRAMITY

## Fase 1 — Estructura y calidad
- [x] Backend en cmd/api + internal/{scanner,httpapi,store,billing,auth,config}; interfaz `Check`; slog JSON; config por env
- [x] Flutter por features (core/, features/scan|legal); Makefile (dev/test/lint/build)
- [ ] Verificación: `go`, `flutter` y `make` NO están instalados en esta máquina → tests/lint sin ejecutar

**Resumen:**
1. Backend reorganizado con interfaz `Check`, slog JSON y config por entorno (net/http; chi llega en la Fase 3).
2. Flutter dividido en `core/` y `features/` sin cambiar el comportamiento; Makefile agregado.
3. No se pudo correr `make test`/`make lint` (faltan Go/Flutter/make): ver `docs/PENDIENTE-DUENO.md`.

## Fase 2 — Estructura de datos
- [x] Migración goose `00001_init.sql` (8 tablas, índices `scans(user_id,created_at)` y `monitors(last_run_at)`, Down limpio)
- [x] `internal/store` (database/sql): HashIP con sal, usuarios, escaneos, uso diario, audit, `Cleanup` (anónimos 7 d, IPs 30 d), `DeleteUser` en cascada
- [ ] Verificación: Go/Postgres no instalados → tests sin ejecutar (unit en `store_test.go`; integración con `-tags integration` y `TEST_DATABASE_URL`)

**Resumen:**
1. Migración goose con las 8 tablas, índices y borrado en cascada.
2. Store con hash de IP salado y job de limpieza (`Cleanup`) de 7/30 días; falta cablear el job en `cmd/api`.
3. Tests escritos pero NO ejecutados (sin Go/Postgres); ver `docs/PENDIENTE-DUENO.md`.

## Fase 3 — Seguridad
- [x] SSRF: validación de IP y puerto (80/443) dentro de `net.Dialer.Control`, máx. 5 redirecciones, rangos CGNAT/link-local/IPv6 privadas, sin proxy; tests (localhost, 127.0.0.1, 10.x, [::1], DNS→IP privada, redirect→IP privada)
- [x] Límite por IP con token bucket y `Retry-After` (429); API keys `ss_live_` con SHA-256; cookie de sesión HttpOnly/Secure/Lax; CSRF; bloqueo tras 5 fallos
- [x] Cabeceras de seguridad propias, CORS sin `*` en producción, `SECURITY.md`, `/.well-known/security.txt`, CI con gosec/govulncheck/flutter analyze
- [ ] Pendiente: argon2id (requiere `golang.org/x/crypto`), límite en BD/Redis, rutas de login/registro, y ejecutar tests (Go no instalado)

**Resumen:**
1. SSRF cerrado en el dial (anti DNS-rebinding), redirecciones y puertos validados, con tests de tabla.
2. Auth base (API keys hash, sesión, CSRF, lockout), rate limit con Retry-After, cabeceras/CORS estrictos, SECURITY.md + security.txt + CI.
3. NO ejecutado (Go no instalado); faltan argon2id y límites en BD: ver `docs/PENDIENTE-DUENO.md`.

## Verificación Fases 1–3 (go mod tidy / test / lint)
- [x] `go mod tidy` (pgx v5 agregado; goose se usa como CLI, no como dependencia del código)
- [x] `go vet ./...`, `gofmt -l .` y `go test ./...` pasan en `backend/` (auth, config, httpapi, scanner, store)
- [x] fix: `server.go` no compilaba (cadena multilínea en `security.txt`); `tlsFindings` marcaba "vence en 0 días" un certificado ya vencido por truncar a días
- [ ] `go test -race` y `flutter test/analyze (ya ejecutados, ver sección Flutter)`: no se pudieron ejecutar (sin gcc/cgo ni Flutter en el PATH), ver `docs/PENDIENTE-DUENO.md`

## Fase 4 — Nuevas funciones del escáner (solo chequeos; ver pendientes)
- [x] Chequeos pasivos: SPF, DMARC, CAA, DNSSEC (DoH), security.txt, contenido mixto, SameSite, calidad de CSP (unsafe-inline y `*`), cadena/emisor del certificado
- [x] Cada hallazgo no-OK lleva `guides` (Nginx, Apache, Cloudflare, Vercel, WordPress) y `docs`; `go vet` y `go test ./...` pasan
- [ ] Pendiente (fuera de "lo esencial"): historial con fl_chart, PDF, worker de monitoreo + email, badge SVG, mostrar `guides` en Flutter

**Resumen:**
1. Nueve chequeos pasivos nuevos, cada uno como `Check` independiente registrado en `DefaultChecks`.
2. Guías de arreglo por plataforma y enlace a docs vía `Enrich`; `Finding` pasó a literales con campos nombrados.
3. Tests unitarios sin red (DoH con `httptest`); producto (PDF, monitoreo, badge, gráfico) queda para la siguiente iteración.

## Fase 4 (cierre) — Producto en el backend Go (sin Flutter)
Plan:
- [x] `internal/mailer`: interfaz `Sender`, `Mock`, `LogSender` (dev) y `Resend` (HTTP, sin claves reales)
- [x] `Finding.DaysLeft` para el certificado (alerta < 14 días sin parsear texto)
- [x] `internal/store`: monitores vencidos, guardar corrida, nota previa, nota pública para el badge
- [x] `internal/monitor`: worker (semanal/diario), alerta si baja la nota o el certificado vence en < 14 días
- [x] `internal/report`: PDF propio sin dependencias (marca; Agency: nombre/color/logo JPEG)
- [x] `internal/badge` + `GET /badge/{host}.svg` público
- [x] `POST /api/report` (PDF) con bloqueo por plan en el backend
- [x] Cablear en `cmd/api` (solo si hay `DATABASE_URL`), tests, `go vet`/`gofmt`
- [ ] Historial con fl_chart y mostrar `guides`: Flutter, fuera de alcance de esta tarea

**Resumen (cierre de la Fase 4 en el backend):**
1. Worker de monitoreo (semanal/diario) con alerta por email si baja la nota o el certificado vence en < 14 días; proveedor tras la interfaz `mailer.Sender` (Mock en tests, LogSender sin clave, Resend listo para poner la clave).
2. Reporte PDF propio (Pro; Agency con nombre, color y logo JPEG) en `POST /api/report` y badge SVG público en `GET /badge/{host}.svg`, con el bloqueo por plan aplicado en el backend.
3. `go vet`, `gofmt` y `go test ./...` pasan (monitor 85 %, report 95 %, badge 100 %, httpapi 96 %). NO ejecutados: tests de SQL de monitores/badge (`-tags integration`, sin Postgres), `-race` (sin gcc) y todo lo de Flutter (fuera de alcance).

**Auto-revisión:**
1. Duplicación/funciones > 50 líneas: `report.PDF` y `assemble` superan 50 líneas; se pueden partir en cabecera/hallazgos/pie en una siguiente pasada.
2. Estados vacío/error: no aplica (solo backend).
3. Textos de arreglo: los hallazgos del certificado no traen `Guides`; conviene agregarlos.
4. Tests: faltan los de `cmd/api` (cableado) y los de SQL contra Postgres real.
5. Mejoras de mayor impacto: (a) CRUD de monitores + límites por plan tras implementar auth/sesiones; (b) historial con fl_chart y mostrar `guides` en Flutter; (c) limitar el endpoint del badge por IP y cachear la nota en memoria.

## Flutter — Fases 1–4 (verificación y guías)
- [x] `flutter create . --platforms=web`, `flutter pub get`: agregados `flutter_test` y `flutter_lints` como dev_dependencies (faltaban)
- [x] `flutter analyze`: 0 hallazgos; `flutter test`: 3 tests pasan
- [x] Mostrar `guides` y `docs` de cada hallazgo: pestañas Nginx/Apache/Cloudflare/Vercel/WordPress con `CodeSnippet` (botón copiar) en `features/scan/finding_guides.dart`
- [x] Test de ejemplo del contador reemplazado por tests reales (orden de guías, pantalla inicial, cambio de pestaña)
- Decisión: se mantiene `package:flutter/material.dart` (deprecado en Flutter 3.50, solo `info`) porque `google_fonts` aún no es compatible con `material_ui`; se silencia con `ignore_for_file: deprecated_member_use`
- [x] Historial con fl_chart (`features/history`): en memoria por sesión hasta tener auth; `flutter analyze` 0 hallazgos, `flutter test` 6 tests pasan
- [ ] `flutter build web` no ejecutado

## Fase 4 — Cierre total
**Resumen (3 líneas):**
1. Chequeos pasivos (SPF/DMARC/CAA/DNSSEC, security.txt, contenido mixto, SameSite, CSP, cadena) con guías Nginx/Apache/Cloudflare/Vercel/WordPress y docs, ahora también para TLS/certificado.
2. Producto: PDF (Pro/Agency), worker de monitoreo con alertas por email (mock/Resend), badge SVG e historial con gráfico fl_chart.
3. `go vet`, `gofmt`, `go test ./...` y `flutter analyze/test` pasan; pendiente: historial persistente (requiere auth), `-race` (sin gcc) y tests SQL con Postgres.

## Fase 5 — Diseño, estética y colores
Plan / estado:
- [x] Sistema de diseño en `lib/core/theme/` (tokens claro/oscuro, severidades, espaciado 4 px, radio 14, glow, Space Grotesk/Inter/JetBrains Mono) y preferencia de tema persistida (shared_preferences)
- [x] Riverpod + go_router; rutas: Landing, Resultado, Login/Registro, Panel, Precios, Cuenta, Facturación, Legal
- [x] Componentes: `ScoreGauge` (cuenta 0→N), `FindingCard` (cascada), `SeverityChip` (icono+texto), `PlanCard`, `EmptyState`, `CodeSnippet`, `RadarScan`; todo respeta "reducir movimiento"
- [x] Responsive (<600 móvil con drawer, tablet, escritorio, ancho máx. 1100), objetivos táctiles 48 px, `Semantics`, botones de texto con contraste AA
- [x] Estados de carga (radar), error y vacío en landing, resultado, panel y facturación
- [x] Tests: 20 widget/flujo + 20 goldens (5 pantallas × móvil/escritorio × claro/oscuro); `flutter analyze` 0 y `flutter test` 40 pasan
- Decisiones: `percent_indicator` reemplazado por `ScoreGauge` propio; no se borraron archivos viejos (`core/theme.dart` y `scan_page.dart` se reutilizaron); auth/export/borrado/portal de Stripe son solo UI hasta conectar el backend (ver PENDIENTE-DUENO); goldens usan la fuente de prueba (Ahem) y `fonts:false`, regenerar con `flutter test --update-goldens`.

**Resumen (3 líneas):**
1. Sistema de diseño completo (tokens claro/oscuro, tipografías, toggle persistente) con Riverpod y go_router, y 8 pantallas responsive y accesibles.
2. Componentes reutilizables con animaciones (medidor 0→N, cascada, radar) que respetan "reducir movimiento".
3. `flutter analyze` 0 hallazgos, 40 tests pasan, incluidos 20 goldens (móvil/escritorio × claro/oscuro); falta `flutter build web` y conectar auth/Stripe reales.

**Auto-revisión:** (1) `_ScanPageState.build` y `AuthPage` rondan 50+ líneas: partir en widgets; (2) estados carga/error/vacío cubiertos; (3) textos de arreglo intactos; (4) tests añadidos; (5) mejoras: conectar auth real, i18n, `integration_test` del flujo completo.

## Fase 6 — Monetización
- [x] Stripe Checkout, Customer Portal y webhooks firmados e idempotentes (`checkout.session.completed`, `subscription.updated/deleted`, `invoice.payment_failed`)
- [x] Límites por plan en el backend: escaneos (Gratis 3/día por IP o usuario), PDF, marca, monitores (Pro 3 semanales, Agency 25 diarios), API key
- [x] Prueba de Pro 7 días sin tarjeta + email 2 días antes del fin; registro/login argon2id con bloqueo
- [x] Modo test por defecto (`sk_live_` rechazada); Flutter conectado a portal y prueba; CTA "Lo arreglo por ti" y afiliados anotados
- Sin ejecutar (ver PENDIENTE-DUENO): claves/productos de Stripe, webhook real, test SQL con Postgres.

**Resumen (3 líneas):**
1. La API ahora tiene registro/login, Checkout, Portal, webhook idempotente, prueba de 7 días y avisos, todo conectado a Postgres y a `main.go` en modo test.
2. Los límites de cada plan se aplican en el backend (escaneos, PDF, marca, monitores, API key) con tests de tabla; Flutter llama al portal y a la prueba.
3. `go vet`, `go test ./...` y `flutter analyze` (0) / `flutter test` (62) pasan; pendiente: productos y claves de Stripe test, webhook y probar con Postgres.

**Auto-revisión:** (1) sin funciones nuevas >50 líneas; (2) la facturación tiene estado de ocupado y errores; (3) mensajes de límite indican qué plan lo desbloquea; (4) tests añadidos Go y Flutter; (5) mejoras: pantalla de planes que llame a `checkout`, leer `/api/billing/status` en Facturación, tests SQL de `store/billing.go`.

## Fase 7 — Términos, privacidad y legal
- [x] `legal/`: Términos, Privacidad, Reembolsos, Cookies, Uso Aceptable y Divulgación responsable (aviso de plantilla al inicio + © 2026 ShieldScan · by FR · FRPROGRAMITY); copias en `app/assets/legal/` (un test comprueba que son idénticas)
- [x] App: ruta `/legal/:doc` con visor Markdown (carga, error, vacío) y pie de página con los 6 enlaces
- [x] Casilla obligatoria "Acepto los Términos y la Política de Privacidad" (ya validada en el formulario) + backend: migración `00003_terms.sql` y `CreateUserWithConsent` (rechaza sin aceptar, guarda fecha y versión)
- [x] Exportar mis datos (`GET /api/account/export`) y borrar mi cuenta (`DELETE /api/account`, CSRF) en backend y en la pantalla Cuenta; auditoría sin datos personales
- [x] Tests: Go (httpapi, store, integración SQL) y Flutter (legal, cuenta, goldens legal/cuenta)

**Resumen (3 líneas):**
1. Seis documentos legales en `legal/` mostrados en la app con pie de página, aviso de plantilla y crédito de FRPROGRAMITY.
2. Consentimiento de términos guardado (fecha y versión), y exportación/borrado de cuenta funcionando en la API y conectados a la pantalla Cuenta.
3. `go vet`, `gofmt`, `go test ./...`, `flutter analyze` (0) y `flutter test` (54, con goldens nuevos) pasan; pendiente: login real/CSRF desde Flutter, tests SQL con Postgres y revisión por un abogado.

**Auto-revisión:** (1) `_AccountPage.build` supera 50 líneas: partir en tarjetas; (2) legal con carga/error; cuenta con mensajes de error; (3) textos claros, con huecos `[a definir por el dueño]`; (4) tests añadidos; (5) mejoras: auth/sesiones reales en Flutter, i18n de los documentos, enlaces internos clicables en el visor Markdown.

## Fase 8 — Pruebas
- [x] Go: tests de chequeos con `httptest.NewTLSServer`, SSRF (tabla, DNS rebinding, redirecciones), webhooks de Stripe; cobertura scanner 96 %, billing 100 %
- [x] Flutter: widget tests, 20+ goldens, `integration_test/flow_test.dart` + copia ejecutable `test/flow_test.dart` (escanear → resultado → registro con términos → pago modo test)
- [x] E2E Playwright (`e2e/`), carga k6 p95 < 3 s (`loadtest/k6.js`), `scripts/selfscan.sh` (exige nota A)
- [x] Seguridad: `gosec` y `govulncheck` sin hallazgos; CI (`.github/workflows/ci.yml`) con lint, `-race`, cobertura ≥ 80 %, build, Postgres, gosec, govulncheck y job de staging
- [x] Reparada la referencia corrupta `refs/heads/master` (bytes nulos); historial recuperado desde el commit 949503a
- No ejecutado localmente (ver PENDIENTE-DUENO): `-race` (sin gcc), k6, Playwright, selfscan (sin staging), `integration_test` en dispositivo (la app es solo web; el mismo flujo corre como widget test).

**Resumen (3 líneas):**
1. Cobertura Go ≥ 80 % en scanner (96 %) y billing (100 %), tests SSRF/webhooks, 55 tests Flutter con goldens y el flujo completo escanear→registro→pago en modo test.
2. Scripts listos para E2E (Playwright), carga (k6, p95 < 3 s) y autoescaneo con nota A; CI bloqueante con lint, race, cobertura, gosec, govulncheck, Postgres y build.
3. `go vet`, `gofmt`, `go test ./...`, `flutter analyze` (0) y `flutter test` (55) pasan; pendiente de ejecutar en tu entorno: `-race`, k6, Playwright y selfscan contra staging.

## Fase 9 — Despliegue
- [x] `backend/Dockerfile` multi-stage (distroless `nonroot`), `.dockerignore`
- [x] `fly.toml` (+ `deploy/fly.staging.toml`) y `render.yaml`; PostgreSQL gestionado y secretos en el proveedor, nunca en el repo
- [x] Firebase Hosting: `firebase.json` con HSTS, CSP, nosniff, X-Frame-Options, Referrer/Permissions-Policy; `.firebaserc`; `security.txt` en la web
- [x] `/health` (ya existía) como healthcheck; UptimeRobot y dominio/HTTPS documentados en `docs/DEPLOY.md`
- [x] Entornos staging (push a `main`) y production (solo manual con aprobación) en `.github/workflows/deploy.yml`
- Sin ejecutar (ver PENDIENTE-DUENO): `docker build` (sin Docker), cuentas, dominio y despliegue real.

**Resumen (3 líneas):**
1. Dockerfile distroless no-root, `fly.toml`/`render.yaml` y workflow de despliegue con staging automático y producción con aprobación manual.
2. Firebase Hosting con cabeceras de seguridad, `/health`, `security.txt` y guía `docs/DEPLOY.md` (dominio, HTTPS, UptimeRobot).
3. `go build`, `go vet` y `go test ./...` pasan; nada desplegado: faltan cuentas, claves, dominio y probar la imagen con Docker.

## Fase 10 — Impacto, métricas y lanzamiento
- [x] Analítica sin cookies (Plausible) en `app/web/index.html` + CSP de Firebase
- [x] KPIs en `docs/METRICS.md` (escaneos/día, conversión gratis→Pro, MRR, cancelaciones, nota media)
- [x] Impacto: `GET /api/impact` + migración `00004`, contadores en la landing ("fallos detectados", "sitios que mejoraron"), tests Go y Flutter
- [x] SEO: título, meta, Open Graph, canonical, JSON-LD, `sitemap.xml`, `robots.txt` y 8 guías ("Cómo agregar HSTS en Nginx", etc.)
- [x] `docs/LAUNCH.md`: Product Hunt, r/webdev, r/SideProject, Indie Hackers, DACC y LinkedIn; `CHANGELOG.md` 0.10.0
- Sin ejecutar (ver PENDIENTE-DUENO): cuenta de Plausible, dominio real, publicar el lanzamiento, test SQL con Postgres.

**Resumen (3 líneas):**
1. Contador público de impacto (API + landing) que guarda solo agregados y hashes con sal, más KPIs documentados en `docs/METRICS.md`.
2. SEO completo (meta, Open Graph, sitemap, robots, 8 guías estáticas) y analítica Plausible sin cookies; plan de lanzamiento en `docs/LAUNCH.md`.
3. `go vet`, `go test ./...`, `flutter analyze` (0) y `flutter test` (58, goldens de landing regenerados) pasan; pendiente: dominio, cuenta de analítica y publicar.

**Auto-revisión:** (1) sin funciones nuevas >50 líneas; (2) el contador tiene estado de carga y se oculta si falla la API; (3) las guías incluyen pasos y enlace a docs; (4) tests añadidos (Go, Flutter, integración SQL); (5) mejoras: enlazar `/guias/` desde el pie de la app, i18n/inglés, evento de analítica `scan` y panel interno de KPIs.

## Fase 11 — Mejoras automáticas (continuas)
- [x] Dependabot (Go, Flutter/pub, GitHub Actions, Docker) — `.github/dependabot.yml`
- [x] Workflow semanal `weekly.yml`: govulncheck, auditoría de dependencias, autoescaneo y issue automático si la nota < A
- [x] Auto-revisión (abajo) y refactor de `report.PDF` (100 → <50 líneas por función)
- [x] `CHANGELOG.md` con versionado semántico (0.11.0)
- Sin ejecutar (ver PENDIENTE-DUENO): el workflow y Dependabot requieren push a GitHub y variables del repo.

**Resumen (3 líneas):**
1. Dependabot semanal para Go, pub, Actions y Docker, y workflow programado con govulncheck, auditoría y autoescaneo que abre un issue si la nota baja de A.
2. Refactor de `report.PDF` en funciones pequeñas y CHANGELOG 0.11.0.
3. `go vet`, `gofmt`, `go test ./...`, `flutter analyze` (0) y `flutter test` (58) pasan; pendiente: push, variables `STAGING_API_URL`/`SELF_HOST`.

**Auto-revisión:** (1) única función Go >50 líneas refactorizada; quedan 2 `build()` de Flutter (anotado en DECISIONS); (2) pantallas con carga/error/vacío ya cubiertas; (3) textos de arreglo revisados en fases previas; (4) sin código nuevo que requiera tests (solo CI/config; PDF cubierto por tests existentes); (5) mejoras: extraer widgets de `result_page`/`app_shell`, i18n inglés, panel interno de KPIs.

## Fase 12 — Documentación y portafolio
- [x] `README.md` actualizado: capturas (`docs/img`), arquitectura en Mermaid, stack y cómo correrlo
- [x] `docs/PORTFOLIO.md`: problema, solución, stack, retos (SSRF, pagos, monitoreo), métricas y demo
- [x] `docs/ARCHITECTURE.md`: flujo request → scanner → store → worker → email
- [x] `CHANGELOG.md` 0.12.0
- Sin ejecutar (ver PENDIENTE-DUENO): GIF de demo y enlace a la demo (requieren app desplegada/corriendo).

**Resumen (3 líneas):**
1. README con capturas, diagrama Mermaid, stack y comandos `make`; nuevos `docs/ARCHITECTURE.md` y `docs/PORTFOLIO.md`.
2. Solo documentación: `go vet` y `go test ./...` pasan; Flutter sin cambios.
3. Pendiente del dueño: GIF de demo y enlace a la demo desplegada.
