# CamperitOs

Un proyecto comunitario para construir, desde Guatemala, una distribución de Linux basada en Fedora.

> **Estado: en construcción.** Hay una imagen que arranca y un escritorio configurado, pero todavía **no hay ISO ni instalador**. Mirá [qué está hecho y qué falta](https://bcastillo-2022474.github.io/CamperitOs/proyecto/estado/).

## Qué queremos hacer

Queremos crear una distro opinionada, con un entorno de escritorio ya configurado para trabajar, pensada para nuestro contexto. La inspiración es proyectos como Omarchy, pero partiendo de Fedora.

Es un proyecto de aprendizaje: lo hacemos por Linux, para Linux, y para armar una comunidad en Guatemala alrededor de él.

## Qué hay hoy

- **Un escritorio** con [Hyprland](https://hypr.land): barra, lanzador, notificaciones, terminal y fondo, con la identidad de Camperitos (`config/`).
- **Una imagen bootc** basada en `fedora-bootc:43` que se construye sin root y arranca como máquina virtual hasta la sesión de Hyprland (`image/`).
- **Una herramienta** que deja tu máquina lista para desarrollar, en cualquier distro (`just setup`).
- **Pruebas** contra sistemas reales (contenedores y VMs), no contra mocks.

Las decisiones y sus razones están en [Decisiones](https://bcastillo-2022474.github.io/CamperitOs/proyecto/decisiones/); las capas del proyecto, en [Arquitectura](https://bcastillo-2022474.github.io/CamperitOs/desarrollo/arquitectura/).

## Probalo

Necesitás [`just`](https://just.systems) y [Go](https://go.dev/dl). Funciona en Fedora, Arch y Debian/Ubuntu (y en otras con instalación manual).

```bash
git clone https://github.com/bcastillo-2022474/CamperitOs && cd CamperitOs
just setup      # deja tu máquina lista (pide confirmación antes de instalar)
just test       # verifica el escritorio en un contenedor Fedora
just dev        # abre el escritorio en una ventana (necesita Hyprland o `--container`)
```

La lista completa de comandos (`just screenshot`, `just image`, `just test-vm`...) está en [Cómo desarrollar](https://bcastillo-2022474.github.io/CamperitOs/desarrollo/empezar/).

## Qué todavía no está definido

- Que la imagen funcione en **x86_64** (la mayoría de las laptops): está pensada para eso, pero todavía no la verificamos.
- Un **ISO e instalador**.
- Pantalla de inicio de sesión y de bloqueo, herramientas de desarrollo en la imagen, perfiles de hardware (NVIDIA, Apple Silicon).
- El nombre definitivo.

## Cómo participar

Todavía somos pocos y hay de todo por hacer:

- Abrí un **issue** con ideas, preguntas o propuestas.
- Si querés contribuir con código o documentación, hacelo con un pull request y firmá tus commits con `Signed-off-by` ([DCO](https://developercertificate.org/)). Los commits llevan una sola línea.
- ¿Usás otra distro? Agregar un adaptador a `just setup` son unas pocas líneas ([cómo](tools/internal/adapters/README.md)).

Contacto: `https://www.instagram.com/sudoers.os`

## Licencia

- **Código:** [MIT](LICENSE)
- **Documentación, wallpapers, temas y arte:** [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), salvo que un archivo indique otra cosa
- **Software de terceros:** conserva sus propias licencias. Ver [THIRD-PARTY.md](THIRD-PARTY.md)

El nombre y el logo del proyecto no se otorgan bajo estas licencias.

## Aviso

CamperitOs es un proyecto independiente. No está afiliado ni respaldado por el Proyecto Fedora ni por Red Hat. Fedora es una marca registrada de Red Hat, Inc.