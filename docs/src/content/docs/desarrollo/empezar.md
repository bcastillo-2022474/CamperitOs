---
title: Cómo desarrollar
description: Poné tu máquina lista y conocé los comandos del día a día.
sidebar:
  order: 1
---

Todo se maneja con [`just`](https://just.systems). Los comandos están pensados para que el ciclo de "cambio algo y veo el resultado" dure segundos.

## Lo que necesitás antes

- [`just`](https://just.systems) y [Go](https://go.dev/dl) (el paquete `golang` de tu distro sirve; Go 1.22 o más nuevo).
- Una sesión **Wayland** si querés ver el escritorio (GNOME y KDE en Wayland sirven).
- Si estás en **Windows**, usá WSL2 con Fedora o Ubuntu. Las pruebas funcionan; ver el escritorio en WSL todavía no está verificado.

## Preparar la máquina

```bash frame="terminal" title="bash"
git clone https://github.com/bcastillo-2022474/CamperitOs
cd CamperitOs
just setup
```

`just setup` detecta tu distro, te muestra lo que va a instalar (`podman` y `git`), te pide confirmación y arma la imagen de pruebas. Con `--dry-run` solo muestra qué haría. Si tu distro no está soportada, te dice qué instalar a mano; agregar la tuya toma un archivo ([cómo](https://github.com/bcastillo-2022474/CamperitOs/blob/master/tools/internal/adapters/README.md)).

## Comandos

| Comando | Qué hace | Tarda |
| --- | --- | --- |
| `just test` | Instala los paquetes en un contenedor Fedora y verifica los contratos del escritorio | segundos (tras la primera vez) |
| `just test-devsetup` | Pruebas del propio `just setup` | segundos |
| `just dev` | Abre un Hyprland **anidado** (una ventana) con la configuración del repo; se recarga al guardar | segundos |
| `just dev --container` | Lo mismo, dentro de un contenedor: solo requiere `podman` | segundos |
| `just screenshot` | Lanza el escritorio anidado, le saca una captura y lo cierra | ~5 s |
| `just image` | Construye la imagen bootc de CamperitOs, sin root | ~3 min la primera vez |
| `just test-vm` | Arranca la imagen en una VM y verifica lo que prometemos | ~15 s |
| `just vm` | Arranca la imagen en una VM y abre una sesión SSH | ~20 s |
| `just wallpaper` | Regenera el fondo de pantalla desde su SVG (requiere ImageMagick) | segundos |

### Ver el escritorio

```bash frame="terminal" title="bash"
just dev                  # la tecla principal es SUPER (Cmd en teclado de Mac)
just dev --mod ALT        # si tu escritorio se queda con SUPER
just dev --scale 1        # si la ventana se ve "agrandada"
SHOT_EXEC="kitty" just screenshot   # abre un programa dentro y captura
```

La ventana anidada hereda la escala de tu pantalla. En una pantalla HiDPI todo se ve grande si la ventana es chica; maximizala para ver el tamaño real.

### Máquinas virtuales (imagen completa)

`just vm` y `just test-vm` usan [`bcvk`](https://bootc.dev/bcvk/) con KVM: son VMs **nativas**, sin emulación. En Fedora:

```bash frame="terminal" title="bash"
sudo dnf install -y bcvk virtiofsd unzboot
```

:::caution
Las VMs y las imágenes ocupan espacio. Antes de construir la imagen revisá que tengas varios GB libres en tu disco, y que `/tmp` no esté lleno si es un `tmpfs`.
:::

## Cómo se prueba

Probamos para documentar comportamiento y no romperlo, no por cumplir. Los tests corren contra sistemas reales, sin mocks. Ver [Arquitectura](/CamperitOs/desarrollo/arquitectura/).

## Antes de enviar un cambio

```bash frame="terminal" title="bash"
just test-devsetup && just test
git commit -s -m "tipo: descripción corta"
```

Los commits llevan una sola línea y la firma `Signed-off-by` ([DCO](https://developercertificate.org/)), nada más.
