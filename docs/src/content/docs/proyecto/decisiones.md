---
title: Decisiones
description: Qué decidimos, por qué, y qué todavía no verificamos.
sidebar:
  order: 2
---

Registramos cada decisión con su razón, para poder revisarla si cambian los hechos. Fecha de este registro: 1 de diciembre de 2026.

## Base: Fedora

**Decisión:** Fedora, y no Arch.

**Por qué:**

- Fedora tiene imágenes de arranque (`fedora-bootc`) oficiales y multi-arquitectura, **incluida arm64** (lo verificamos).
- Las versiones fijas dan resultados repetibles; Arch es continua y exige fijar el estado con snapshots.
- Fedora Asahi Remix es la distro principal para Apple Silicon (el equipo desarrolla en Mac).
- Arch sí tiene Hyprland en sus repositorios oficiales y al día, pero solo para x86_64. Arch ARM es un proyecto aparte, no oficial.

**Qué cuesta:** Hyprland no está en los repositorios de Fedora (ver abajo).

## Hyprland, desde un COPR

Hyprland fue **retirado de Fedora** en septiembre de 2025: su mantenedor lo dejó huérfano en julio y nadie lo tomó. No hay una decisión contra Hyprland, ni un spin oficial planeado. Hoy se consigue en repositorios COPR de terceros.

**Decisión:** usar `nikromen/hyprland`, que compila Hyprland 0.57.2 para Fedora 43 y 44, en x86_64 y aarch64 (lo verificamos el 1 de diciembre de 2026), y cuyo objetivo declarado es llevarlo de vuelta a Fedora.

**Riesgos y cómo los manejamos:**

- Es un repositorio de una persona; si falla o desaparece, nuestra compilación falla. Plan: un fork propio en nuestro COPR y una versión fijada.
- Hyprland cambia rápido y a veces rompe configuraciones (ya pasó con el formato Lua). Los contratos están para detectarlo.
- Fedora no ofrece actualizaciones de seguridad para este paquete.

Si el costo fuera demasiado, el plan B es otro compositor con soporte oficial (Sway, niri y otros están en los repositorios de Fedora). Por eso la imagen no depende de Hyprland en su estructura.

## Imagen, no instalación tradicional

**Decisión:** una imagen bootc (`fedora-bootc`) construida con un `Containerfile` normal.

**Por qué:** es la misma imagen en cada máquina, las actualizaciones son atómicas y se pueden revertir, y un `Containerfile` es legible para quien viene del desarrollo de software.

**Qué cuesta:** `dnf install` no persiste por defecto; las herramientas extra van en Flatpak, distrobox o similares.

## Arquitecturas

- **aarch64:** verificado. La imagen arranca como VM con KVM nativo en una Mac con Asahi, y llega a la sesión de Hyprland.
- **x86_64:** el objetivo de publicación (es lo que usa la mayoría), pero **todavía no lo verificamos**: lo hará la integración continua.
- **Nunca por emulación** en las máquinas de desarrollo: es demasiado lento.

## Herramientas

- **`just`** como ejecutor de tareas.
- **Go** para la herramienta `just setup`: lenguaje tipado, con pruebas integradas. El costo es que Go tiene que estar instalado antes de correr `just setup`; lo aceptamos a cambio de los tipos (con Python no habría hecho falta instalar nada).
- **`tests/*.sh` en bash:** son comandos de shell contra un sistema real; portarlos a Go no aportaría.

## Aspecto

- Escritorio claro (blanco, tinta, achiote), como el sitio; la terminal, el lanzador y las notificaciones son oscuros a propósito.
- **Quicksand** (la fuente del sitio) no está empaquetada en Fedora; usamos **Nunito** en los acentos, y **Inter** y **JetBrains Mono** para el resto.

## Lo que todavía no verificamos

- La imagen en x86_64.
- Un ISO instalable (en aarch64 no encontramos confirmación de que se pueda generar).
- El tema del inicio de sesión (SDDM), que hoy usa el predeterminado.
- Que `nikromen/hyprland` se mantenga estable en el tiempo.
