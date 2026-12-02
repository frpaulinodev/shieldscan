#!/usr/bin/env bash
# Corre fases de ShieldScan sin supervisión, ahorrando tokens. by FR · FRPROGRAMITY
# Uso:  ./noche.sh            -> fases 1 a 3 (por defecto)
#       ./noche.sh 4 6        -> fases 4 a 6
cd "$(dirname "$0")"
DESDE=${1:-1}
HASTA=${2:-3}
MODELO=${MODELO:-sonnet}   # sonnet gasta menos que opus
PASOS=${PASOS:-60}         # máximo de pasos por fase

mkdir -p logs docs
[ -d .git ] || { git init -q && git add -A && git commit -qm "chore: punto de partida"; }

for i in $(seq "$DESDE" "$HASTA"); do
  echo "== $(date '+%H:%M') Fase $i ==" | tee -a logs/resumen.log
  claude -p "Lee CLAUDE.md y docs/PROGRESS.md. MODO AUTÓNOMO y AHORRO: no hagas preguntas, \
no releas archivos sin necesidad, no expliques de más. Completa la Fase $i ENTERA: todas sus tareas sin dejar nada fuera. Antes de terminar, revisa una por una las tareas de la fase en CLAUDE.md y cumple su Criterio de terminado; \
corre los tests, haz commits y actualiza docs/PROGRESS.md con un resumen de 3 líneas." \
    --model "$MODELO" --permission-mode auto --max-turns "$PASOS" >> "logs/fase-$i.log" 2>&1
  tail -n 5 "logs/fase-$i.log" >> logs/resumen.log
  if grep -qiE "usage limit|rate limit|limit reached" "logs/fase-$i.log"; then
    echo "== Límite de uso alcanzado. Me detengo para no desperdiciar nada. ==" | tee -a logs/resumen.log
    exit 0
  fi
done
echo "== $(date '+%H:%M') Terminadas las fases $DESDE-$HASTA. Mañana: ./noche.sh $((HASTA+1)) $((HASTA+3)) ==" | tee -a logs/resumen.log
