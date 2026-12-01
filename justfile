# Tareas de desarrollo de CamperitOs. Requiere `just` (sudo dnf install just).

# Deja tu máquina lista para desarrollar (detecta tu distro e instala lo que falte). Opciones: --dry-run, --yes.
# Requiere Go (https://go.dev/dl o el paquete `golang` de tu distro). Para agregar tu distro: tools/internal/adapters/README.md
setup *args:
    cd tools && go run ./cmd/devsetup {{args}}

# Pruebas del propio `just setup` (rápidas, sin tocar tu sistema).
test-devsetup:
    cd tools && go vet ./... && go test ./...

# Abre un Hyprland anidado (dentro de tu sesión actual) con la config del repo.
# Los cambios en config/ se recargan solos al guardar.
# Usa la tecla principal real (SUPER = Cmd en teclado de Mac). Si tu escritorio anfitrión se la
# queda (p. ej. la tecla Windows en WSL), prueba `just dev ALT`.
dev mod="SUPER":
    #!/usr/bin/env bash
    set -euo pipefail
    command -v Hyprland >/dev/null || { echo "Falta Hyprland. Ver docs de desarrollo."; exit 1; }
    echo "Hyprland anidado: tecla principal = {{mod}}. {{mod}}+Shift+E para salir."
    CAMPERITOS_MOD={{mod}} exec Hyprland -c "{{justfile_directory()}}/config/hypr/hyprland.lua"

# Construye la imagen de pruebas (los paquetes quedan en caché; solo se rehace si cambia setup/).
test-image:
    podman build -q -t camperitos-test -f tests/Containerfile .

# Verifica los contratos (tests/contract.sh) en un contenedor desechable. Sin mocks y sin tocar tu sistema.
# La primera vez tarda (instala paquetes); después, segundos.
test: test-image
    podman run --rm --user 1000:1000 -v "{{justfile_directory()}}":/src:ro,z camperitos-test /src/tests/contract.sh
