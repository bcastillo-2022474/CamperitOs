---
title: Arquitectura
description: Las capas del proyecto, cómo se separan las responsabilidades y qué promete cada parte.
sidebar:
  order: 2
---

## Capas

Cada capa depende solo de las de abajo. Así podés usar la parte que te interesa sin llevarte el resto.

| Capa | Dónde | Qué da | Cómo se prueba |
| --- | --- | --- | --- |
| 1. Configuración | `config/` | El aspecto y los atajos (Hyprland, Waybar, Fuzzel, Mako, Kitty, fondo) en cualquier Fedora con Hyprland | `just dev`, `just screenshot` |
| 2. Paquetes | `setup/` | La lista de paquetes y el repositorio de Hyprland | `just test` |
| 3. Imagen | `image/` | Un sistema arrancable (bootc) hecho con las capas 1 y 2 más lo necesario para una sesión | `just test-vm` |
| 4. Instalador | _pendiente_ | Un ISO para instalarlo | _pendiente_ |

## Una sola fuente de verdad

`setup/packages.sh` y `setup/packages.txt` se usan en tres lugares: el contenedor de pruebas, la imagen y la instalación en una máquina real. Si un paquete cambia, cambia una vez.

## La herramienta de desarrollo (`tools/`)

`just setup` está escrito en Go con una arquitectura de puertos y adaptadores:

- **Núcleo** (`internal/core`): decide qué falta y ejecuta el plan. No sabe nada de distros.
- **Puertos** (`internal/ports`): dos interfaces, `Host` (la máquina) y `Adapter` (cómo instalar en una familia de distros).
- **Adaptadores** (`internal/adapters`): Fedora, Arch, Debian/Ubuntu y uno genérico que solo explica qué instalar a mano. Cada uno es un archivo corto que se registra solo.

## Contratos

Un contrato es una promesa que cualquier implementación debe cumplir. Hay tres niveles:

1. **Puertos** (`tools/internal/ports/CONTRACTS.md`): una suite compartida que pasan la implementación real, el _fake_ de las pruebas y todo adaptador que se agregue. La suite también se prueba: se le da código roto a propósito y debe detectarlo. Una suite que nunca falla no prueba nada.
2. **Escritorio** (`tests/contract.sh`): en un contenedor Fedora real, los paquetes se instalan, Hyprland acepta la configuración, las tipografías existen.
3. **Imagen** (`tests/vm-contract.sh`): en una VM real, el sistema arranca completo, sin unidades fallidas, en modo gráfico, con SDDM y la sesión de Hyprland.

## Lo que aprendimos probando

Los contratos ya encontraron problemas reales:

- Hyprland 0.57 carga `hyprland.lua` y **ignora** un `hyprland.conf` clásico.
- `Hyprland --verify-config` se cae si corre como root (intenta abrir un socket en `/` sin tener bucle de eventos). Los contratos corren como usuario normal.
- `--verify-config` puede decir "config ok" sin haber leído el archivo; por eso hay un contrato que comprueba que una configuración rota **sí** se rechaza.
- En imágenes bootc, `dnf-plugins-core` no trae el comando `copr`; se pide por la capacidad que provee.
