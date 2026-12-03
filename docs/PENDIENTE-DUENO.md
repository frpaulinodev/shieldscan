# Pendiente del dueño
- Instalar Go 1.24+, Flutter y make; correr `make test` y `make lint` (Fase 1 sin verificar).
- Decidido: se mantiene `net/http` estándar (chi llega con las rutas de la Fase 3); Riverpod/go_router llegan con la Fase 5.

## Fase 2
- Instalar Go y Postgres; ejecutar `goose -dir backend/migrations postgres $URL up/down/up` y `go get github.com/jackc/pgx/v5 && go test -tags integration ./internal/store` con `TEST_DATABASE_URL`.
- Cablear `Store.Cleanup` como job periódico en `cmd/api` (con el driver pgx) al instalar dependencias.

## Fase 3
- Instalar Go y correr `make test`/`make lint`: el código de la Fase 3 (SSRF, auth, httpapi) no se compiló ni se probó, puede tener errores de compilación/gofmt.
- argon2id: `go get golang.org/x/crypto` y crear `auth.HashPassword/VerifyPassword`; cablear login/registro, sesiones en BD y `Lockout` (ya existe en `internal/auth`).
- Mover el token bucket de memoria a BD/Redis (hoy en `httpapi.limiter`); límite por usuario.
- Reemplazar `security@shieldscan.example` y el dominio en `SECURITY.md` y `security.txt`; ajustar `Expires`.
- Fijar `APP_ENV=production` y `ALLOW_ORIGIN` en el despliegue. Autoescaneo "nota A": verificar al desplegar.

## Verificación (Fases 1–3)
- Resuelto: Go y make instalados; compilación, `go vet`, `gofmt` y `go test ./...` pasan.
- Instalar un compilador C (gcc, p. ej. MSYS2 `mingw-w64-ucrt-x86_64-gcc`) para que `go test -race` funcione (`make test` lo usa); sin cgo falla con "-race requires cgo".
- Instalar Flutter y ponerlo en el PATH: `flutter test` y `flutter analyze` (parte de `make test`/`make lint`) siguen sin ejecutarse.
- Instalar `gosec` y `govulncheck` (`go install ...@latest`) para correrlos en local; solo corren en CI por ahora.
- Los puntos de la Fase 3 sobre "no compilado" quedan resueltos; siguen abiertos argon2id, token bucket en BD/Redis y rutas de login/registro.

## Fase 7 (privacidad) — recordatorio de Fase 4
- La Política de Privacidad debe mencionar que **los dominios escaneados se consultan vía Google DNS (DNS-over-HTTPS, dns.google)** para el chequeo DNSSEC, y que por tanto Google recibe el nombre de dominio (no la IP del usuario final).

## Fase 4 (cierre)
- Variables nuevas (añadirlas a `.env.example`, que no pude editar por permisos): `DATABASE_URL`, `RESEND_API_KEY`, `MAIL_FROM`, `MONITOR_INTERVAL` (p. ej. `15m`), `SHIELDSCAN_AGENCY_KEY`.
- Sin `RESEND_API_KEY` los emails solo se registran en el log (no se envían). Crea la cuenta de Resend, verifica el dominio de envío y pon la clave.
- Los tests de SQL de monitores/badge están en `store_integration_test.go` (`-tags integration`, necesitan `TEST_DATABASE_URL`); no pude ejecutarlos sin Postgres.
- CRUD de monitores (crear/borrar) y sus límites por plan (3 Pro, 25 Agency) dependen de la autenticación real (login/sesiones), aún no cableada. El worker ya procesa lo que haya en la tabla `monitors`.
- `/api/report` usa claves de plan temporales (`SHIELDSCAN_PRO_KEY`/`SHIELDSCAN_AGENCY_KEY`) hasta tener auth + Stripe.
- Fase 5: login/registro, exportar datos, borrar cuenta y portal de Stripe son solo interfaz; falta conectarlos a la API. `flutter build web` y `integration_test` no ejecutados. Los goldens se generaron en Windows; si CI en Linux difiere, regenerar allí.

## Fase 7 — Legal
- Revisar con un abogado los 6 documentos de `legal/` (son plantillas) y rellenar los huecos: ley aplicable/jurisdicción, email de contacto y email de seguridad. Si cambias un texto, edítalo en `legal/` y copia a `app/assets/legal/` (el test lo verifica) y sube `store.TermsVersion`.
- Aplicar la migración `00003_terms.sql` en tu base de datos.
- Exportar/borrar cuenta desde Flutter necesita el login real (cookie `ss_session` con `credentials` en web y token CSRF); hoy sin sesión muestra "Inicia sesión".
- Tests SQL de `account` con Postgres: `TEST_DATABASE_URL=... go test -tags integration ./internal/store`.

## Fase 8 — Pruebas
- `-race` no se pudo ejecutar localmente (sin gcc en Windows); sí corre en CI (ubuntu). Instala MinGW/gcc si quieres correrlo en tu PC.
- k6 no está instalado: `loadtest/k6.js` está listo (`k6 run -e BASE_URL=... loadtest/k6.js`, umbral p95 < 3 s). Ejecútalo contra staging, no producción.
- Playwright (`e2e/`): necesita `npm install` y una URL de staging. En GitHub define las variables `STAGING_URL`, `API_STAGING_URL` y `STAGING_HOST` para activar el job `e2e-staging` (k6 + Playwright + autoescaneo).
- Marca el check `ci` como obligatorio en la protección de rama (Settings → Branches) para bloquear el merge si algo falla.
- `scripts/selfscan.sh` exige nota A del propio sitio desplegado; hasta desplegar staging no se puede verificar.
- Tests SQL con Postgres: el job `postgres` de CI los corre con `TEST_DATABASE_URL`; localmente sigue pendiente.

## Fase 9 — Despliegue (nada desplegado)
- Docker no está instalado: el `backend/Dockerfile` no se construyó localmente (`docker build -f backend/Dockerfile backend`).
- Crear cuentas: Fly.io (o Render), Firebase (proyectos `shieldscan-staging` y `shieldscan-prod`), UptimeRobot, dominio.
- Reemplazar `shieldscan.example` en `fly.toml`, `firebase.json` (CSP `connect-src`) y `security.txt`.
- GitHub: crear entornos `staging` y `production` (con revisores obligatorios) y los secretos `FLY_API_TOKEN`, `FIREBASE_SA_STAGING`, `FIREBASE_SA_PROD`.
- Confirmar `go.mod`/migraciones: la API aún no ejecuta `goose` al arrancar; aplicar migraciones como paso de release.

## Fase 10 — Impacto y lanzamiento
- Crear cuenta de Plausible (o Umami) y cambiar `data-domain` en `app/web/index.html`.
- Reemplazar `shieldscan.example` (index.html y `SITE` en `scripts/gen_guides.py`) por tu dominio y ejecutar `python -I scripts/gen_guides.py`; enviar `sitemap.xml` a Google Search Console.
- Definir `IP_HASH_SALT` (secreto aleatorio) en Fly/Render, aplicar la migración `00004_impact.sql` y programar `PurgeImpactHosts` con el job de limpieza.
- `og:image` usa el icono 512; crea una imagen social 1200x630 propia.
- Ejecutar `docs/LAUNCH.md` (publicar en Product Hunt, Reddit, etc. es tarea tuya).
- `TestImpactIntegration` solo corre con `TEST_DATABASE_URL` (job `postgres` de CI).

## Fase 11
- Definir en GitHub las variables `STAGING_API_URL` y `SELF_HOST` y la etiqueta `security` para que el autoescaneo semanal abra issues.
- Activar Dependabot en la configuración del repositorio (necesita push a GitHub).

## Fase 12
- Grabar el GIF de demo (app corriendo) y añadirlo al README; sustituir las capturas de golden por capturas reales si se desea.
- Añadir enlace a la demo en `docs/PORTFOLIO.md` tras el despliegue.

## Fase 6 — Monetización
- Crear en Stripe (modo TEST) los productos Pro mensual ($7), Pro anual ($59) y Agency ($25) y poner los `price_…` en `STRIPE_PRICE_*`; `STRIPE_SECRET_KEY` (sk_test_), `STRIPE_WEBHOOK_SECRET` y `APP_URL` en el proveedor (ver `.env.example`).
- Configurar el endpoint de webhook `POST /api/billing/webhook` con los eventos `checkout.session.completed`, `customer.subscription.updated/deleted` e `invoice.payment_failed`, y activar el Customer Portal en el panel de Stripe.
- Producción: solo con tu aprobación (`STRIPE_ALLOW_LIVE=true` + claves live). La API rechaza `sk_live_` por defecto.
- La app web y la API deben servirse bajo el mismo sitio (o con CORS con credenciales) para que la cookie `ss_session` viaje; el cliente Flutter usa `http` sin `withCredentials` (revisar al desplegar).
- Servicio "Lo arreglo por ti": definir el precio fijo y el canal de contacto; el CTA en reportes malos ya existe en la app. Afiliados: más adelante.
- Test SQL de `store/billing.go` contra Postgres real (requiere `TEST_DATABASE_URL`).
