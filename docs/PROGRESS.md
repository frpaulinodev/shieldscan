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
- [ ] `go test -race` y `flutter test/analyze`: no se pudieron ejecutar (sin gcc/cgo ni Flutter en el PATH), ver `docs/PENDIENTE-DUENO.md`

## Fase 4 — Nuevas funciones del escáner (solo chequeos; ver pendientes)
- [x] Chequeos pasivos: SPF, DMARC, CAA, DNSSEC (DoH), security.txt, contenido mixto, SameSite, calidad de CSP (unsafe-inline y `*`), cadena/emisor del certificado
- [x] Cada hallazgo no-OK lleva `guides` (Nginx, Apache, Cloudflare, Vercel, WordPress) y `docs`; `go vet` y `go test ./...` pasan
- [ ] Pendiente (fuera de "lo esencial"): historial con fl_chart, PDF, worker de monitoreo + email, badge SVG, mostrar `guides` en Flutter

**Resumen:**
1. Nueve chequeos pasivos nuevos, cada uno como `Check` independiente registrado en `DefaultChecks`.
2. Guías de arreglo por plataforma y enlace a docs vía `Enrich`; `Finding` pasó a literales con campos nombrados.
3. Tests unitarios sin red (DoH con `httptest`); producto (PDF, monitoreo, badge, gráfico) queda para la siguiente iteración.
