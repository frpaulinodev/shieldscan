# Plan de lanzamiento · ShieldScan · by FR · FRPROGRAMITY

**Requisitos previos (el dueño):** dominio y HTTPS, staging verificado (`scripts/selfscan.sh` con nota A), Stripe en modo producción aprobado, textos legales revisados por un abogado, `data-domain` de Plausible y dominio real en `app/web/` (`python -I scripts/gen_guides.py` tras cambiar `SITE`).

## Mensaje central
"Escanea gratis la seguridad de tu web en 10 segundos y recibe el arreglo listo para copiar (Nginx, Apache, Cloudflare, Vercel, WordPress). Solo análisis pasivo."

## Calendario
| Cuándo | Acción |
|---|---|
| T-14 días | Landing e indexación (sitemap en Search Console), 8 guías SEO publicadas |
| T-7 | Beta con 10–20 desarrolladores conocidos; corregir lo que reporten; capturas y GIF de demo |
| T-3 | Preparar posts, imágenes y respuestas a preguntas frecuentes |
| **Día 0 (martes–jueves)** | Product Hunt + LinkedIn + Indie Hackers |
| Día 1 | r/webdev y r/SideProject |
| Día 2–7 | Comunidades de developers (DACC); responder cada comentario en < 2 h |
| Semana 2+ | Una guía SEO nueva por semana; compartir resultados de escaneos de proyectos open source (con permiso) |

## Canales
- **Product Hunt:** título "ShieldScan — ¿qué tan segura es tu web?"; primer comentario con la historia del proyecto y del escáner pasivo; GIF de 15 s; oferta: 7 días de Pro sin tarjeta.
- **r/webdev:** enfoque educativo ("Qué errores de seguridad encontré escaneando webs") + enlace; leer las reglas de autopromoción antes.
- **r/SideProject:** historia del producto, stack (Go + Flutter) y aprendizajes.
- **Indie Hackers:** "Construyendo un micro-SaaS de seguridad hasta $1,000", con métricas abiertas de `docs/METRICS.md`.
- **Comunidades de developers (DACC):** demo y petición de feedback.
- **LinkedIn:** publicación de FR y de FRPROGRAMITY; caso de estudio (`docs/PORTFOLIO.md`) para atraer clientes del servicio "Lo arreglo por ti".

## Plantilla de post
> Hice ShieldScan: pegas tu dominio y en 10 s ves HTTPS, certificado, cabeceras, cookies y DNS, con el código para arreglar cada fallo. Es 100 % pasivo (no ataca nada). Gratis, 3 escaneos al día. Me encantaría tu feedback: <enlace> · by FR · FRPROGRAMITY

## Métricas del lanzamiento
Visitas, escaneos, registros y suscripciones Pro de la semana 1 (ver `docs/METRICS.md`). Objetivo: 500 escaneos y 5 registros en 7 días.

## Después
Afiliados, i18n (inglés) y backlinks desde las guías. Cada mejora grande: nota en `CHANGELOG.md`.
