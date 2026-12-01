#!/usr/bin/env bash
# Instala los repositorios y paquetes de CamperitOs (capa 2).
# Lo usan install.sh (en una máquina real) y `just test-packages` (en un contenedor).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SUDO=""; [[ $EUID -eq 0 ]] || SUDO="sudo"

# COPR que provee Hyprland (no está en los repos oficiales de Fedora).
# Más adelante lo reemplazamos por un fork propio.
COPR="${CAMPERITOS_COPR:-nikromen/hyprland}"

# El plugin de COPR se pide por la capacidad que provee, no por el nombre del paquete: así funciona con dnf5
# (Fedora 41+) y con dnf4. No basta con `dnf-plugins-core`: en imágenes bootc (sin dependencias débiles) no lo trae.
$SUDO dnf -y install 'dnf5-command(copr)' || $SUDO dnf -y install 'dnf-command(copr)'
$SUDO dnf -y copr enable "$COPR"

mapfile -t PKGS < <(grep -vE '^\s*(#|$)' "$ROOT/setup/packages.txt")
$SUDO dnf -y install --setopt=install_weak_deps=False "${PKGS[@]}"
