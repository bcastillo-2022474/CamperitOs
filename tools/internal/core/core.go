// Package core implements `just setup`. It only talks to the ports.Host and ports.Adapter interfaces.
package core

import (
	"fmt"
	"strings"

	"github.com/sudoers/camperitos/tools/internal/ports"
)

// Requirements are what a machine needs before it can develop CamperitOs.
var Requirements = []ports.Requirement{
	{Name: "podman", Command: "podman", Why: "corre las pruebas y la imagen de pruebas en contenedores (`just test`)"},
	{Name: "git", Command: "git", Why: "control de versiones"},
}

// Plan is what setup intends to do.
type Plan struct {
	Missing  []ports.Requirement
	Packages []string
	Command  []string // nil means the adapter cannot install: it has to be done by hand
}

func MakePlan(host ports.Host, adapter ports.Adapter, reqs []ports.Requirement) Plan {
	var plan Plan
	for _, r := range reqs {
		if !host.HasCommand(r.Command) {
			plan.Missing = append(plan.Missing, r)
			plan.Packages = append(plan.Packages, adapter.PackageFor(r))
		}
	}
	if len(plan.Packages) > 0 {
		plan.Command = adapter.InstallCommand(plan.Packages)
	}
	return plan
}

// Notices are warnings that do not block setup but affect how development works.
func Notices(host ports.Host) []string {
	switch {
	case host.Env("WSL_DISTRO_NAME") != "":
		return []string{"Estás en WSL: `just test` funciona; `just dev` (ventana de Hyprland) no está verificado en WSL."}
	case host.Env("WAYLAND_DISPLAY") == "":
		return []string{"No hay sesión Wayland: `just test` funciona, pero `just dev` necesita una sesión Wayland."}
	}
	return nil
}

// Options controls a setup run. Say and Confirm are injected so tests need no terminal.
type Options struct {
	Say        func(string)
	Confirm    func(question string) bool
	AssumeYes  bool
	DryRun     bool
	BuildImage bool
}

// Run executes setup and returns the process exit code.
func Run(host ports.Host, adapter ports.Adapter, opts Options) int {
	say := opts.Say
	say(fmt.Sprintf("Distro detectada: adaptador '%s'", adapter.Name()))
	plan := MakePlan(host, adapter, Requirements)

	if len(plan.Missing) == 0 {
		say("Dependencias: todo instalado.")
	} else {
		say("Falta instalar:")
		for i, r := range plan.Missing {
			say(fmt.Sprintf("  - %s (paquete: %s): %s", r.Name, plan.Packages[i], r.Why))
		}
		if plan.Command == nil {
			say("No sé instalar paquetes en esta distro. Instálalos a mano y vuelve a correr `just setup`.")
			say("¿Quieres que lo haga por ti? Agrega un adaptador: tools/internal/adapters/README.md")
			return 1
		}
		shown := strings.Join(plan.Command, " ")
		if opts.DryRun {
			say("[dry-run] correría: " + shown)
		} else {
			if !opts.AssumeYes && !opts.Confirm(fmt.Sprintf("Voy a correr: %s\n¿Continuar?", shown)) {
				say("Cancelado.")
				return 1
			}
			if host.Run(plan.Command) != 0 {
				say("La instalación falló. Revisa el error de arriba.")
				return 1
			}
			var still []string
			for _, r := range plan.Missing {
				if !host.HasCommand(r.Command) {
					still = append(still, r.Command)
				}
			}
			if len(still) > 0 {
				say("Siguen faltando: " + strings.Join(still, ", "))
				return 1
			}
		}
	}

	if opts.BuildImage {
		if opts.DryRun {
			say("[dry-run] correría: just test-image")
		} else {
			say("Preparando la imagen de pruebas (la primera vez tarda unos minutos; después queda en caché)...")
			if host.Run([]string{"just", "test-image"}) != 0 {
				say("No se pudo construir la imagen de pruebas.")
				return 1
			}
		}
	}

	for _, n := range Notices(host) {
		say("Aviso: " + n)
	}
	say("Listo. Prueba: `just test`")
	return 0
}
