#!/usr/bin/env bash
# Contratos de la imagen ya arrancada (se ejecuta DENTRO de la VM: `just test-vm`).
# Lo que prometemos que es cierto al arrancar CamperitOs, sin mocks: un sistema real en una VM real.
set -uo pipefail
failed=0
contract() { # contract "descripción" comando...
  local name="$1"; shift
  if "$@" >/dev/null 2>&1; then printf '  ok    %s\n' "$name"; else printf '  FAIL  %s\n' "$name"; failed=1; fi
}

system_is_running()       { [[ "$(systemctl is-system-running --wait 2>&1)" == running ]]; }
no_failed_units()         { [[ -z "$(systemctl --failed --no-legend)" ]]; }
boots_to_graphical()      { [[ "$(systemctl get-default)" == graphical.target ]]; }
login_manager_enabled()   { systemctl is-enabled sddm.service; }
hyprland_session_exists() { test -f /usr/share/wayland-sessions/hyprland.desktop; }
new_users_get_the_theme() { for d in hypr waybar fuzzel mako kitty; do test -f "$(find /etc/skel/.config/$d -type f | head -n1)" || return 1; done; }
audio_and_network_present() { rpm -q pipewire wireplumber NetworkManager; }
image_is_bootc()          { test -e /usr/lib/bootc || command -v bootc; }

echo "Contratos de la imagen:"
contract "el sistema arranca completo (running)"            system_is_running
contract "ninguna unidad de systemd falló"                  no_failed_units
contract "arranca en modo gráfico"                          boots_to_graphical
contract "el gestor de inicio de sesión (SDDM) está activo" login_manager_enabled
contract "existe la sesión de Hyprland"                     hyprland_session_exists
contract "los usuarios nuevos reciben el tema"              new_users_get_the_theme
contract "audio (PipeWire) y red (NetworkManager) instalados" audio_and_network_present
contract "es una imagen bootc"                              image_is_bootc
exit $failed
