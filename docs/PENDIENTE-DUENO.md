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
