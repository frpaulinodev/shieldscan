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
