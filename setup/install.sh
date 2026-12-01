#!/usr/bin/env bash
# CamperitOs: instala el escritorio sobre un Fedora Workstation/Server recién instalado.
# Es idempotente: se puede correr varias veces sin romper nada.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CONFIG_SRC="$ROOT/config"
CONFIG_DST="${XDG_CONFIG_HOME:-$HOME/.config}"

log() { printf '\033[1;32m==>\033[0m %s\n' "$*"; }

[[ $EUID -ne 0 ]] || { echo "No lo corras como root; usa tu usuario (pide sudo cuando haga falta)." >&2; exit 1; }
grep -q '^ID=fedora' /etc/os-release || { echo "Solo Fedora por ahora." >&2; exit 1; }

log "Repositorios y paquetes"
"$ROOT/setup/packages.sh"

log "Configuración en $CONFIG_DST (respaldo de lo existente en *.bak)"
mkdir -p "$CONFIG_DST"
for dir in "$CONFIG_SRC"/*/; do
  name="$(basename "$dir")"
  target="$CONFIG_DST/$name"
  if [[ -e "$target" && ! -L "$target" ]]; then
    mv "$target" "$target.bak.$(date +%s)"
  fi
  ln -sfn "$dir" "$target"
done

log "Listo. Cerrá sesión y elegí Hyprland en el login."
