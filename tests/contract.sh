#!/usr/bin/env bash
# Contratos de CamperitOs: lo que prometemos que es cierto después de instalar.
# Sin mocks: corre contra un sistema Fedora real (por ejemplo, un contenedor tras setup/packages.sh).
# Cada `contract` documenta un comportamiento; si falla, alguien rompió una promesa.
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
failed=0

# Hyprland 0.57.2 (--verify-config) se cae con SIGSEGV si corre como root: intenta abrir el socket IPC
# "/.socket2.sock" sin tener event loop. Solo el primer intento en un contenedor lo logra (bind OK) y
# los siguientes pasan porque el archivo ya existe. Como usuario normal el bind falla y no hay caída.
# Por eso los contratos corren sin privilegios (ver `just test`).
if [[ $EUID -eq 0 ]]; then echo "Los contratos deben correr como usuario normal, no root (ver comentario en este archivo)." >&2; exit 2; fi

contract() { # contract "descripción" comando...
  local name="$1"; shift
  if "$@" >/dev/null 2>&1; then printf '  ok    %s\n' "$name"
  else printf '  FAIL  %s\n' "$name"; failed=1; fi
}

every_listed_package_is_installed() {
  grep -vE '^\s*(#|$)' "$ROOT/setup/packages.txt" | xargs rpm -q
}

# Verifica un directorio de config como lo carga Hyprland de verdad: ~/.config/hypr/hyprland.lua.
# (Con `-c` o en otra ruta, Hyprland puede ignorar el archivo y decir "config ok" sin leerlo.)
hyprland_verifies() { # $1 = directorio con hyprland.lua (las variables de entorno de la llamada pasan a Hyprland)
  local home out; home="$(mktemp -d)"
  mkdir -p "$home/.config" "$home/run"; chmod 700 "$home/run"
  cp -r "$1" "$home/.config/hypr"
  out="$(HOME="$home" XDG_RUNTIME_DIR="$home/run" Hyprland --verify-config --i-am-really-stupid 2>&1)"
  grep -q '^config ok' <<<"$out"
}

hyprland_accepts_our_config() { hyprland_verifies "$ROOT/config/hypr"; }

hyprland_honours_the_modifier_override() { # `just dev` depende de CAMPERITOS_MOD; un valor absurdo debe romper la config
  CAMPERITOS_MOD=ALT hyprland_verifies "$ROOT/config/hypr" && ! CAMPERITOS_MOD=NOSUCHMOD hyprland_verifies "$ROOT/config/hypr"
}

hyprland_rejects_a_broken_config() { # prueba de la prueba: el verificador sí puede fallar
  local bad; bad="$(mktemp -d)"
  echo 'hl.no_such_function()' > "$bad/hyprland.lua"
  ! hyprland_verifies "$bad"
}

# Si un paquete de tipografía cambia de nombre o desaparece, el escritorio caería en una fuente por defecto sin avisar.
theme_fonts_are_installed() {
  local font
  for font in "Inter" "Nunito" "JetBrains Mono" "Font Awesome 6 Free"; do
    fc-list : family | tr ',' '\n' | grep -qix "$font" || { echo "falta la fuente: $font" >&2; return 1; }
  done
}

waybar_config_is_valid_json() { # JSONC: se quitan los comentarios de línea antes de parsear
  python3 -c 'import json,re,sys; json.loads(re.sub(r"^\s*//.*$", "", open(sys.argv[1]).read(), flags=re.M))' "$ROOT/config/waybar/config.jsonc"
}

echo "Contratos:"
contract "todo paquete de packages.txt queda instalado"      every_listed_package_is_installed
contract "Hyprland está disponible en el PATH"               command -v Hyprland
contract "Hyprland acepta config/hypr/hyprland.lua"          hyprland_accepts_our_config
contract "las fuentes del tema están instaladas"             theme_fonts_are_installed
contract "la config de waybar es JSON válido"                waybar_config_is_valid_json
contract "CAMPERITOS_MOD cambia la tecla principal"          hyprland_honours_the_modifier_override
contract "el verificador rechaza una config rota"            hyprland_rejects_a_broken_config

exit $failed
