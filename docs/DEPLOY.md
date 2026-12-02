# Despliegue · by FR · FRPROGRAMITY

**Nada se ha desplegado.** Todo está listo para que el dueño ponga sus cuentas y claves.

## API (Fly.io o Render)
- `backend/Dockerfile`: multi-stage, imagen final `distroless/static:nonroot` (usuario no root).
- Fly: `fly launch --no-deploy --copy-config` → `fly postgres create` + `fly postgres attach` (DATABASE_URL) →
  `fly secrets set RESEND_API_KEY=… STRIPE_SECRET_KEY=sk_test_… STRIPE_WEBHOOK_SECRET=… SHIELDSCAN_PRO_KEY=…` → `fly deploy`.
- Staging: `deploy/fly.staging.toml`. Render: `render.yaml` (Blueprint).
- `/health` ya existe y es el healthcheck configurado.

## Web (Firebase Hosting)
`cd app && flutter build web --release && firebase deploy --only hosting` (cabeceras de seguridad en `firebase.json`;
`/.well-known/security.txt` incluido). Ajusta el dominio en `connect-src` de la CSP.

## Dominio y HTTPS
Añade el dominio propio en Firebase (web) y `fly certs add api.tudominio.com` (API); HTTPS es automático. Actualiza `ALLOW_ORIGIN`.

## Uptime
UptimeRobot (gratis): monitor HTTPS a `https://api.tudominio.com/health` cada 5 min + alerta por email.

## Entornos
`staging` (se despliega al hacer push a `main`) y `production` (solo `workflow_dispatch`, con revisores obligatorios en el
entorno `production` de GitHub = **confirmación antes de producción**). Secretos: `FLY_API_TOKEN`, `FIREBASE_SA_STAGING`, `FIREBASE_SA_PROD`.
