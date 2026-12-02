#!/usr/bin/env sh
# Escanea el propio sitio con ShieldScan; falla si la nota no es A. by FR · FRPROGRAMITY
# Uso: API_URL=https://api.ejemplo.com SELF_HOST=ejemplo.com sh scripts/selfscan.sh
set -eu
: "${API_URL:?Falta API_URL}" "${SELF_HOST:?Falta SELF_HOST}"
out=$(curl -fsS -X POST "$API_URL/api/scan" -H 'Content-Type: application/json' -d "{\"url\":\"$SELF_HOST\"}")
grade=$(printf '%s' "$out" | sed -n 's/.*"grade":"\([A-F]\)[+-]*".*/\1/p')
echo "Nota de $SELF_HOST: ${grade:-?}"
[ "$grade" = "A" ] || { echo "La nota debe ser A"; exit 1; }
