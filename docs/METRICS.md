# KPIs de ShieldScan · by FR · FRPROGRAMITY

Meta de negocio: **≥ $1,000 de ingresos en 12 meses** (~15 suscriptores Pro, es decir ≈ $105 MRR con el plan de $7).

| KPI | Definición | Fuente | Meta inicial |
|---|---|---|---|
| Escaneos al día | Escaneos completados por día (anónimos + usuarios) | `impact_stats.scans_total` (diferencia diaria) | 50/día al mes 3 |
| Visitantes únicos | Visitas sin cookies | Plausible | 1,000/mes al mes 3 |
| Conversión escaneo → registro | Registros ÷ escaneos | `users` / `impact_stats` | ≥ 3 % |
| Conversión gratis → Pro | Suscripciones activas ÷ usuarios registrados | `subscriptions` (status = active) / `users` | ≥ 5 % |
| MRR | Suma mensual de suscripciones activas (anual ÷ 12) | Stripe Dashboard | $105 al mes 12 |
| Cancelaciones (churn) | Cancelaciones del mes ÷ suscriptores al inicio | Webhook `customer.subscription.deleted` | < 5 % mensual |
| Nota media | Media de `score` de los escaneos | `scans.score` (usuarios) | Seguimiento |
| Fallos detectados | Total de hallazgos mostrados | `impact_stats.findings_detected` (público) | Seguimiento |
| Sitios que mejoraron | Hosts cuya nota subió entre dos escaneos (una vez por host) | `impact_stats.sites_improved` (público) | ≥ 10 % de hosts recurrentes |

## Cómo se miden
- **Públicos:** `GET /api/impact` → `{findingsDetected, scansTotal, sitesImproved}` (cacheado 5 min). Se muestran en la landing. Son agregados: no guardan dominios en claro (solo SHA-256 con sal, borrados a los 30 días) ni IPs.
- **Analítica web:** Plausible, sin cookies ni datos personales (script en `app/web/index.html`; cambiar `data-domain`).
- **Ingresos:** Stripe Dashboard (modo test hasta aprobar producción).

## Consultas útiles
```sql
-- Escaneos totales y sitios mejorados
SELECT scans_total, findings_detected, sites_improved FROM impact_stats;
-- Nota media de usuarios (últimos 30 días)
SELECT round(avg(score),1) FROM scans WHERE user_id IS NOT NULL AND created_at > now() - interval '30 days';
-- Suscriptores activos
SELECT count(*) FROM subscriptions WHERE status = 'active';
```

## Revisión
Cada lunes: anotar los 9 KPIs en una tabla (fecha, valor) y decidir una sola mejora para la semana.
