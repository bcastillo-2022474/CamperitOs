#!/usr/bin/env bash
# Lanza el Hyprland anidado, le toma una captura (solo de esa ventana, no de tu escritorio) y lo cierra.
# Es el bucle de feedback visual: editar -> `just screenshot` -> mirar la imagen.
#
#   just screenshot                      guarda /tmp/camperitos-shot.png
#   just screenshot out.png --scale 1    el primer argumento es el archivo; el resto se pasa a `just dev`
#   SHOT_DELAY=8 just screenshot         segundos de espera antes de capturar (por defecto 4)
#   SHOT_EXEC="kitty|fuzzel" just screenshot    abre esos programas (separados por |) dentro de la sesión antes de capturar
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="${1:-/tmp/camperitos-shot.png}"; [[ $# -gt 0 ]] && shift
runtime="${XDG_RUNTIME_DIR:?}"

for tool in grim hyprctl python3; do
  command -v "$tool" >/dev/null || { echo "Falta $tool (corre \`just setup\`)." >&2; exit 1; }
done

sockets() { find "$runtime" -maxdepth 1 -name 'wayland-[0-9]*' ! -name '*.lock' -printf '%f\n' | sort; }
before="$(sockets)"

"$ROOT/tools/dev.sh" "$@" >/dev/null 2>&1 &
dev_pid=$!
stop() { kill "$dev_pid" 2>/dev/null || true; wait "$dev_pid" 2>/dev/null || true; }
trap stop EXIT

# El socket de Wayland nuevo es el de la ventana anidada.
sock=""
for _ in $(seq 1 40); do
  sock="$(comm -13 <(echo "$before") <(sockets) | head -n1)"
  [[ -n "$sock" ]] && break
  sleep 0.5
done
[[ -n "$sock" ]] || { echo "El Hyprland anidado no arrancó (mira /tmp/camperitos-dev.log)." >&2; exit 1; }

# La instancia concreta (la que usa ese socket).
sig="$(hyprctl instances -j | python3 -c "import sys,json
for i in json.load(sys.stdin):
    if i.get('wl_socket') == '$sock': print(i['instance'])")"
[[ -n "$sig" ]] || { echo "No encontré la instancia de Hyprland para $sock." >&2; exit 1; }

sleep "${SHOT_DELAY:-4}"   # tiempo para que arranquen la barra, el fondo y demás

if [[ -n "${SHOT_EXEC:-}" ]]; then
  IFS='|' read -ra programs <<<"$SHOT_EXEC"
  for program in "${programs[@]}"; do
    hyprctl -i "$sig" dispatch "hl.dsp.exec_cmd(\"$program\")" >/dev/null
  done
  sleep "${SHOT_EXEC_DELAY:-3}"   # tiempo para que las ventanas aparezcan
fi

WAYLAND_DISPLAY="$sock" grim "$out"
hyprctl -i "$sig" dispatch 'hl.dsp.exit()' >/dev/null 2>&1 || true
echo "$out"
