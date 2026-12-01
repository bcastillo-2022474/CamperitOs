#!/usr/bin/env bash
# Instala los repositorios y paquetes de CamperitOs (capa 2).
# Lo usan install.sh (en una máquina real) y `just test-packages` (en un contenedor).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SUDO=""; [[ $EUID -eq 0 ]] || SUDO="sudo"

# COPR que provee Hyprland (no está en los repos oficiales de Fedora).
# Más adelante lo reemplazamos por un fork propio.
COPR="${CAMPERITOS_COPR:-nikromen/hyprland}"

$SUDO dnf -y install dnf-plugins-core
$SUDO dnf -y copr enable "$COPR"

mapfile -t PKGS < <(grep -vE '^\s*(#|$)' "$ROOT/setup/packages.txt")
$SUDO dnf -y install --setopt=install_weak_deps=False "${PKGS[@]}"
