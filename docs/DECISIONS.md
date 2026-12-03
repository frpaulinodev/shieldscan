# DECISIONS — ShieldScan · by FR · FRPROGRAMITY

## Fase 4 (cierre)
- **PDF sin dependencias:** escritor PDF propio (Helvetica/Courier, WinAnsi) para no sumar librerías ni superficie de ataque. El logo de Agency solo acepta JPEG (se incrusta tal cual con DCTDecode).
- **Badge solo para hosts con monitor:** `/badge/{host}.svg` muestra la nota únicamente si algún usuario registró un monitor para ese host (consentimiento implícito); si no, "sin verificar". Nunca escanea al pedirse (evita abuso/SSRF amplificado) y se cachea 1 h.
- **Alertas de certificado:** se envía en cada corrida mientras falten < 14 días (diario/semanal actúa como recordatorio). La alerta de nota se compara contra el escaneo previo, así no se repite.
- **Si falla el email, no se guarda la corrida** (se reintenta en el siguiente ciclo para no perder la alerta). Si falla el escaneo, solo se marca `last_run_at`.
- **Proveedor de email:** interfaz `mailer.Sender`; Resend por HTTP, `Mock` en tests y `LogSender` si no hay clave.

## Flutter: material.dart vs material_ui
Flutter 3.50 depriva `package:flutter/material.dart`, pero `google_fonts` 6.x devuelve `TextTheme` de `flutter/material` y no compila con `material_ui`. Se mantiene `material.dart` con `ignore_for_file: deprecated_member_use` hasta que `google_fonts` migre.

## Fase 5: diseño
Se mantuvo `ThemeData` con `ThemeExtension` (`ShieldTokens`) para severidades y glow. Texto sobre el color primario usa `#0B1020` en ambos modos (contraste AA). Los botones de texto usan el color de texto, no el primario, por contraste en modo claro. Goldens con fuente de prueba para que no dependan de la red.

- Fase 7: los documentos viven en `legal/` (fuente) y se copian a `app/assets/legal/` porque Flutter solo empaqueta assets dentro de `app/`; un test impide que diverjan. Visor Markdown propio (sin dependencia nueva); los enlaces internos se muestran como texto y la navegación está en el pie de página.
- Fase 7: el export excluye password_hash, sesiones y API keys; el borrado usa las cascadas existentes y deja en `audit_log` solo la acción (user_id → NULL).

- Fase 10: el contador de impacto es una tabla agregada (`impact_stats`) porque los escaneos anónimos se borran a los 7 días. "Sitio que mejoró" = el host sube de nota respecto a su escaneo anterior, contado una sola vez; se identifica con SHA-256+sal (`IP_HASH_SALT`) y se purga a los 30 días (`PurgeImpactHosts`).
- Fase 10: analítica con Plausible (`data-domain` de ejemplo); Umami queda como alternativa autoalojada. Las guías SEO son HTML estático (la app Flutter web no es indexable) y se regeneran con `scripts/gen_guides.py`; Firebase sirve los archivos reales antes del rewrite a `index.html`.

## Fase 11
- El autoescaneo semanal usa las variables de repo `STAGING_API_URL` y `SELF_HOST`; si faltan, se omite sin fallar (el dueño las define al desplegar).
- Los `build()` de `app_shell.dart` y `result_page.dart` superan 50 líneas por ser árboles de widgets declarativos; se dejan y se proponen para extraer widgets en la siguiente iteración.

## Fase 6
- Stripe sin SDK (HTTP + formularios) y webhooks verificados con HMAC y tolerancia de 5 min; idempotencia con la tabla `stripe_events` (se olvida el evento si falla para que Stripe reintente).
- `past_due` conserva el acceso (gracia mientras Stripe reintenta); `canceled`/`unpaid` vuelven a Gratis.
- Plan efectivo = suscripción, o Pro mientras dure la prueba de 7 días (una sola vez por cuenta, sin tarjeta). Aviso 2 días antes por email (worker horario).
- Los límites (escaneos, PDF, marca, monitores, frecuencia diaria, API key) se aplican en la API con `billing.LimitsFor`; las claves de entorno `SHIELDSCAN_PRO_KEY/AGENCY_KEY` quedan solo como respaldo sin base de datos.
- Se añadieron registro/login/logout (argon2id, bloqueo tras 5 fallos, CSRF) porque Checkout necesita sesión; el plan Agency genera API keys `ss_live_` (hash SHA-256, se muestran una vez).
