# Pendiente del dueño
- Instalar Go 1.24+, Flutter y make; correr `make test` y `make lint` (Fase 1 sin verificar).
- Decidido: se mantiene `net/http` estándar (chi llega con las rutas de la Fase 3); Riverpod/go_router llegan con la Fase 5.

## Fase 2
- Instalar Go y Postgres; ejecutar `goose -dir backend/migrations postgres $URL up/down/up` y `go get github.com/jackc/pgx/v5 && go test -tags integration ./internal/store` con `TEST_DATABASE_URL`.
- Cablear `Store.Cleanup` como job periódico en `cmd/api` (con el driver pgx) al instalar dependencias.
