# Tareas de desarrollo de CamperitOs. Requiere `just` (sudo dnf install just).

# Deja tu máquina lista para desarrollar (detecta tu distro e instala lo que falte). Opciones: --dry-run, --yes.
# Requiere Go (https://go.dev/dl o el paquete `golang` de tu distro). Para agregar tu distro: tools/internal/adapters/README.md
setup *args:
    cd tools && go run ./cmd/devsetup {{args}}

# Pruebas del propio `just setup` (rápidas, sin tocar tu sistema).
test-devsetup:
    cd tools && go vet ./... && go test ./...

# Abre un Hyprland anidado con la config del repo (se recarga al guardar).
# Usa tu Hyprland instalado. Flags: --container (corre en un contenedor, solo requiere podman) | --mod ALT.
dev *args:
    tools/dev.sh {{args}}

# Captura de la ventana anidada (solo de ella): `just screenshot [archivo.png] [flags de dev, p. ej. --scale 1]`.
screenshot *args:
    tools/screenshot.sh {{args}}

# Regenera el fondo de pantalla (config/hypr/wallpaper.png) desde su fuente SVG. Requiere ImageMagick (`magick`).
wallpaper:
    magick -background none -density 192 config/hypr/wallpaper.svg -resize 3840x2160 -strip config/hypr/wallpaper.png

# Construye la imagen de pruebas (los paquetes quedan en caché; solo se rehace si cambia setup/).
test-image:
    podman build -q -t camperitos-test -f tests/Containerfile .

# Verifica los contratos (tests/contract.sh) en un contenedor desechable. Sin mocks y sin tocar tu sistema.
# La primera vez tarda (instala paquetes); después, segundos.
test: test-image
    podman run --rm --user 1000:1000 -v "{{justfile_directory()}}":/src:ro,z camperitos-test /src/tests/contract.sh
