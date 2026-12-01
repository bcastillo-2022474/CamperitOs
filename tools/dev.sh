#!/usr/bin/env bash
# Abre un Hyprland anidado (una ventana dentro de tu sesión actual) con la config del repo.
# Los cambios en config/ se recargan solos al guardar.
#
#   just dev                 usa tu Hyprland instalado (lo recomendado: el más rápido y el más real)
#   just dev --container     usa el contenedor: mismas versiones en cualquier distro, solo requiere podman
#   just dev --mod ALT       tecla principal (por defecto SUPER = Cmd en teclado de Mac)
#   just dev --scale 1       escala de la ventana (por defecto la de tu pantalla; con 2 todo se ve grande si la ventana es chica)
#   just dev --verbose       muestra toda la salida de Hyprland (por defecto va a un log y solo se ve si falla)
# Nota: la ventana anidada es una ventana más de tu escritorio y hereda su escala (2 en pantallas HiDPI),
# así que en una ventana pequeña todo se ve "agrandado". Maximízala para ver el tamaño real de la interfaz.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
mode=native
mod=SUPER
verbose=0
scale=auto
log="${TMPDIR:-/tmp}/camperitos-dev.log"
while [[ $# -gt 0 ]]; do
  case "$1" in
    --container) mode=container ;;
    --verbose) verbose=1 ;;
    --scale) scale="${2:?--scale necesita un valor (p. ej. 1)}"; shift ;;
    --mod) mod="${2:?--mod necesita un valor (p. ej. ALT)}"; shift ;;
    -h|--help) sed -n '2,9p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "Opción desconocida: $1 (usa --help)" >&2; exit 2 ;;
  esac
  shift
done

if [[ -z "${WAYLAND_DISPLAY:-}" ]]; then
  echo "No hay sesión Wayland (WAYLAND_DISPLAY vacío): la ventana anidada necesita una." >&2
  exit 1
fi

# Hyprland y sus ayudantes (xkbcomp) escriben cientos de avisos inofensivos: van a un log, y solo se
# muestra el final si algo falla. Con --verbose se ve todo.
run() {
  if [[ $verbose == 1 ]]; then "$@"; return; fi
  local rc=0
  "$@" >"$log" 2>&1 || rc=$?
  if [[ $rc -ne 0 ]]; then
    tail -n 25 "$log" >&2
    echo "Hyprland terminó con error ($rc). Log completo: $log" >&2
  fi
  return $rc
}

echo "Hyprland anidado ($mode): tecla principal = $mod. $mod+Shift+E para salir."

case "$mode" in
  native)
    command -v Hyprland >/dev/null || {
      echo "No tienes Hyprland instalado. Instálalo (ver docs), o usa \`just dev --container\` (solo requiere podman)." >&2
      exit 1
    }
    # XDG_CURRENT_DESKTOP: sin esto Hyprland avisa que tu escritorio anfitrión (p. ej. GNOME) lo maneja.
    # start-hyprland es el arranque soportado (con su watchdog); sin él Hyprland muestra otro aviso.
    launcher=Hyprland; args=(-c "$ROOT/config/hypr/hyprland.lua")
    if command -v start-hyprland >/dev/null; then launcher=start-hyprland; args=(-- "${args[@]}"); fi
    run env XDG_CURRENT_DESKTOP=Hyprland XDG_SESSION_DESKTOP=Hyprland \
      CAMPERITOS_MOD="$mod" CAMPERITOS_SCALE="$scale" CAMPERITOS_CONFIG="$ROOT/config" "$launcher" "${args[@]}"
    ;;
  container)
    command -v podman >/dev/null || { echo "Falta podman. Corre \`just setup\`." >&2; exit 1; }
    podman image exists camperitos-test || (cd "$ROOT" && just test-image)
    runtime="${XDG_RUNTIME_DIR:?}"
    # Directorio de runtime propio (tuyo, modo 700) para Hyprland dentro del contenedor; se borra al salir.
    rt="$(mktemp -d)"; trap 'rm -rf "$rt"' EXIT
    # --userns=keep-id: dentro del contenedor eres tú (mismo uid), así puedes usar el socket de Wayland.
    # label=disable: SELinux no deja a un contenedor usar sockets del anfitrión.
    # /dev/dri: la GPU. El repo se monta de solo lectura: lo que editas aquí se recarga allá.
    run podman run --rm \
      --userns=keep-id --security-opt label=disable --device /dev/dri \
      -v "$rt:/run/user/host" \
      -v "$runtime/$WAYLAND_DISPLAY:/run/user/host/$WAYLAND_DISPLAY" \
      -v "$ROOT:/src:ro" \
      --tmpfs "/tmp/home:mode=1777" \
      -e HOME=/tmp/home -e XDG_RUNTIME_DIR=/run/user/host -e WAYLAND_DISPLAY="$WAYLAND_DISPLAY" \
      -e CAMPERITOS_MOD="$mod" -e CAMPERITOS_SCALE="$scale" -e CAMPERITOS_CONFIG=/src/config \
      -e XDG_CURRENT_DESKTOP=Hyprland -e XDG_SESSION_DESKTOP=Hyprland \
      camperitos-test start-hyprland -- -c /src/config/hypr/hyprland.lua
    ;;
esac
