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

# Las instancias de Hyprland (id y socket de Wayland). Se identifica la nuestra por su id, que es único
# (el nombre del socket puede repetirse si una instancia anterior aún se está cerrando).
instances() {
  # Con cero instancias, `hyprctl instances -j` imprime un "]" suelto (JSON inválido, sin el "["): se
  # trata como lista vacía. Cualquier otra salida mal formada sí es un error.
  hyprctl instances -j 2>/dev/null | python3 -c "import sys,json
text = sys.stdin.read().strip()
for i in ([] if text in ('', ']') else json.loads(text)): print(i['instance'], i['wl_socket'])"
}
before="$(instances | cut -d' ' -f1)"

"$ROOT/tools/dev.sh" "$@" >/dev/null 2>&1 &
dev_pid=$!
sig=""; sock=""
# Se cierra siempre la instancia que lanzamos, también si algo falla a medio camino.
stop() {
  [[ -n "$sig" ]] && hyprctl -i "$sig" dispatch 'hl.dsp.exit()' >/dev/null 2>&1 || true
  kill "$dev_pid" 2>/dev/null || true
  wait "$dev_pid" 2>/dev/null || true
}
trap stop EXIT

for _ in $(seq 1 40); do
  # (awk, no grep -vf: con una lista previa vacía grep descarta todo)
  read -r sig sock < <(instances | awk 'NR==FNR { seen[$1]=1; next } !($1 in seen)' <(printf '%s\n' "$before") - | head -n1) || true
  [[ -n "$sig" ]] && break
  sleep 0.5
done
[[ -n "$sig" ]] || { echo "El Hyprland anidado no arrancó (mira /tmp/camperitos-dev.log)." >&2; exit 1; }

sleep "${SHOT_DELAY:-4}"   # tiempo para que arranquen la barra, el fondo y demás

if [[ -n "${SHOT_EXEC:-}" ]]; then
  IFS='|' read -ra programs <<<"$SHOT_EXEC"
  for program in "${programs[@]}"; do
    hyprctl -i "$sig" dispatch "hl.dsp.exec_cmd(\"$program\")" >/dev/null
  done
  sleep "${SHOT_EXEC_DELAY:-3}"   # tiempo para que las ventanas aparezcan
fi

WAYLAND_DISPLAY="$sock" grim "$out"
echo "$out"
