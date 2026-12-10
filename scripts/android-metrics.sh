#!/usr/bin/env bash
# Mètriques de mida de l'agent Android (pla de refactor 2026-12-09, F0).
#
#     scripts/android-metrics.sh [N]
#
# N és quantes files del rànquing mostra (per defecte 10). Serveix per mesurar
# el progrés de les fases: s'executa abans i després de cada tall.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
src="$root/android/app/src/main/java/xyz/solanes/gregal"
top="${1:-10}"

if [[ ! -d "$src" ]]; then
  echo "No trobo el codi Android a $src" >&2
  exit 1
fi

mapfile -t files < <(find "$src" -maxdepth 1 -name '*.kt' | sort)
if [[ ${#files[@]} -eq 0 ]]; then
  echo "Cap fitxer Kotlin a $src" >&2
  exit 1
fi

total_files=${#files[@]}
total_lines=$(wc -l "${files[@]}" | tail -n 1 | awk '{print $1}')
packages=$(grep -h '^package ' "${files[@]}" | sort -u | wc -l)

echo "fitxers:  $total_files"
echo "línies:   $total_lines"
echo "paquets:  $packages"
echo

echo "top $top fitxers per línies:"
wc -l "${files[@]}" | sed '$d' | sort -rn | head -n "$top" \
  | awk '{printf "%6d  %s\n", $1, $2}' | sed "s|$src/||"
echo

vm="$src/GregalViewModel.kt"
if [[ -f "$vm" ]]; then
  funs=$(grep -c 'fun ' "$vm" || true)
  flows=$(grep -cE '^    (private|internal) val _[A-Za-z0-9_]+ = MutableStateFlow' "$vm" || true)
  echo "GregalViewModel.kt: $(wc -l < "$vm") línies · $funs funcions · $flows StateFlow"
  echo
fi

echo "prefixos de fitxer (una sola generació hauria de quedar):"
for prefix in Vents Wind Chat Company Ventet; do
  count=$(find "$src" -maxdepth 1 -name "${prefix}*.kt" | wc -l)
  printf "  %-8s %3d\n" "$prefix*" "$count"
done
echo

echo "construccions d'API fora de la fàbrica (ha de ser 0):"
grep -rn '\bGregalApi(' "$src" --include='*.kt' \
  | grep -v -E '/(GregalApi|ApiAccess)\.kt:' \
  || echo "  0"
