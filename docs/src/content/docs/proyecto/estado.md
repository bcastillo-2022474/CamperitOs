---
title: Estado del proyecto
description: Qué está hecho, qué está decidido y qué falta.
sidebar:
  order: 1
---

CamperitOs es un proyecto de aprendizaje: una distro opinionada, basada en Fedora, con un escritorio ya configurado para trabajar. Todavía **no hay un ISO ni un instalador**, pero hay una imagen que arranca.

## Decidido

| Tema | Estado |
| --- | --- |
| Base | Fedora 43 ([por qué no Arch](/CamperitOs/proyecto/decisiones/)) |
| Licencia del código | MIT |
| Escritorio | Hyprland, tema claro con terminal, lanzador y notificaciones oscuros |
| Entrega | Imagen bootc (`fedora-bootc`), actualizaciones atómicas |
| Arquitecturas | aarch64 y x86_64 (x86_64 sin verificar todavía) |

## Hecho

| Parte | Estado |
| --- | --- |
| Configuración del escritorio (Hyprland, Waybar, Fuzzel, Mako, Kitty, fondo) | Funciona; se ve con `just dev` y `just screenshot` |
| Lista de paquetes y repositorio de Hyprland | Funciona en Fedora 43 |
| Herramienta `just setup` (Go, por distro) | Fedora, Arch, Debian/Ubuntu; solo Fedora probada en una máquina real |
| Imagen bootc | Se construye sin root y arranca como VM nativa (aarch64) hasta la sesión de Hyprland |
| Contratos de prueba | Puertos, escritorio e imagen; ver [Arquitectura](/CamperitOs/desarrollo/arquitectura/) |

## Falta

| Parte | Notas |
| --- | --- |
| Verificar x86_64 | Lo hará la integración continua; todavía no corrió en GitHub |
| ISO e instalador | En aarch64 no encontramos confirmación de que se pueda generar |
| Tema del inicio de sesión (SDDM) | Hoy usa el predeterminado |
| Pantalla de bloqueo | Sin hacer |
| Herramientas de desarrollo en la imagen | Se instalan git, neovim, podman y fish; falta distrobox, entornos de lenguajes y la configuración del shell y del editor |
| Perfiles de hardware (NVIDIA, Apple Silicon) | Sin hacer; Apple Silicon se instala con el instalador de Asahi, no con un ISO genérico |
| COPR propio de Hyprland, con versión fijada | Hoy se usa uno de terceros |
| Nombre definitivo | Sin definir |

Cada decisión se agrega a este registro cuando se toma.
