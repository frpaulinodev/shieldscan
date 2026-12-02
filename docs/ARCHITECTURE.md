# Arquitectura · ShieldScan · by FR · FRPROGRAMITY

## Flujo request → scanner → store → worker → email
```mermaid
sequenceDiagram
  participant App as Flutter
  participant API as httpapi
  participant Sc as scanner
  participant DB as store (PostgreSQL)
  participant Wk as monitor worker
  participant Ml as mailer (Resend)
  App->>API: POST /api/scan {host}
  API->>API: límites por IP/usuario (429 + Retry-After), validación de tamaño
  API->>Sc: Scan(ctx, host, DefaultChecks())
  Sc->>Sc: SSRF guard en DialContext (Dialer.Control), ≤5 redirecciones, puertos 80/443
  Sc-->>API: Report {score, grade, findings}
  API->>DB: guarda scan (anónimo 7 días; usuario hasta borrado) + contadores de impacto
  API-->>App: JSON con hallazgos y cómo arreglarlos
  loop cada 15 min
    Wk->>DB: monitores vencidos (last_run_at)
    Wk->>Sc: Scan
    Wk->>DB: RecordRun
    Wk->>Ml: alerta si baja la nota o el certificado vence <14 días
  end
```

## Módulos (`backend/internal`)
| Paquete | Responsabilidad |
|---|---|
| `scanner` | Interfaz `Check{ID(); Run(ctx, target)}`; un archivo por chequeo; SSRF; guías de arreglo |
| `httpapi` | Rutas, middleware (HSTS, CSP, CORS), errores, cuenta, impacto, badge, PDF |
| `store` | Acceso a datos (pgx), migraciones `goose`, limpieza de datos |
| `auth` | argon2id, sesiones en cookie, CSRF, API keys (`ss_live_`, SHA-256) |
| `billing` | Stripe Checkout/Portal, webhooks firmados e idempotentes, pruebas Pro |
| `monitor` | Worker de monitoreo semanal/diario |
| `mailer` | Envío de alertas (Resend; mock sin clave) |
| `report` | PDF de marca (Agency con logo propio) |
| `badge` | SVG "Protegido por ShieldScan" |
| `config` | Variables de entorno |

## Datos
Tablas: `users`, `sessions`, `api_keys`, `scans`, `monitors`, `subscriptions`, `usage_daily`, `audit_log`,
`stripe_events`, `impact_stats`, `impact_hosts`. IPs y dominios de impacto solo como hash con sal.

## Frontend (`app/lib`)
`core/` (tema, router, api_client, widgets) y `features/` scan, auth, history, billing, legal.

## Despliegue
Ver [`DEPLOY.md`](DEPLOY.md): Docker distroless no-root → Fly/Render; web en Firebase Hosting; CI en GitHub Actions.
