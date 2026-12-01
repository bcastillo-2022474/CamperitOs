// Command devsetup gets a machine ready to develop CamperitOs. It is run by `just setup`.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sudoers/camperitos/tools/internal/adapters"
	"github.com/sudoers/camperitos/tools/internal/core"
	"github.com/sudoers/camperitos/tools/internal/host"
	"github.com/sudoers/camperitos/tools/internal/ports"
)

func main() { os.Exit(run()) }

func run() int {
	var (
		yes, dryRun, noBuild, list bool
		adapterName                string
	)
	flag.BoolVar(&yes, "yes", false, "no pedir confirmación antes de instalar")
	flag.BoolVar(&yes, "y", false, "alias de --yes")
	flag.BoolVar(&dryRun, "dry-run", false, "mostrar qué haría, sin instalar ni construir nada")
	flag.BoolVar(&noBuild, "no-build", false, "no construir la imagen de pruebas")
	flag.StringVar(&adapterName, "adapter", "", "forzar un adaptador (ver --list-adapters) en vez de detectarlo")
	flag.BoolVar(&list, "list-adapters", false, "listar adaptadores disponibles y salir")
	flag.Parse()

	if list {
		for _, a := range adapters.All() {
			fmt.Println(a.Name())
		}
		return 0
	}

	h := host.Real{}
	var adapter ports.Adapter
	if adapterName != "" {
		found, ok := adapters.ByName(adapterName)
		if !ok {
			fmt.Fprintf(os.Stderr, "Adaptador desconocido: %s\n", adapterName)
			return 2
		}
		adapter = found
	} else {
		adapter = adapters.Choose(h.OSRelease())
	}

	stdin := bufio.NewReader(os.Stdin)
	return core.Run(h, adapter, core.Options{
		Say: func(s string) { fmt.Println(s) },
		Confirm: func(question string) bool {
			fmt.Printf("%s [s/N] ", question)
			answer, _ := stdin.ReadString('\n')
			switch strings.ToLower(strings.TrimSpace(answer)) {
			case "s", "si", "sí", "y", "yes":
				return true
			}
			return false
		},
		AssumeYes:  yes,
		DryRun:     dryRun,
		BuildImage: !noBuild,
	})
}
