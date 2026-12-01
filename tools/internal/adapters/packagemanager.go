package adapters

import (
	"strings"

	"github.com/sudoers/camperitos/tools/internal/ports"
)

// PackageManager is an Adapter driven by a command-line package manager.
// A new adapter is a ~10 line file that registers one of these.
type PackageManager struct {
	name          string
	ids           []string          // values of ID / ID_LIKE in /etc/os-release this adapter handles
	installPrefix []string          // e.g. {"sudo", "dnf", "install", "-y"}
	packageNames  map[string]string // logical requirement -> package, only when it differs
}

func NewPackageManager(name string, ids, installPrefix []string, packageNames map[string]string) *PackageManager {
	return &PackageManager{name: name, ids: ids, installPrefix: installPrefix, packageNames: packageNames}
}

func (p *PackageManager) Name() string { return p.name }

func (p *PackageManager) Matches(osRelease map[string]string) bool {
	declared := append(strings.Fields(osRelease["ID_LIKE"]), osRelease["ID"])
	for _, d := range declared {
		for _, id := range p.ids {
			if d == id {
				return true
			}
		}
	}
	return false
}

func (p *PackageManager) PackageFor(r ports.Requirement) string {
	if name, ok := p.packageNames[r.Name]; ok {
		return name
	}
	return r.Name
}

func (p *PackageManager) InstallCommand(packages []string) []string {
	return append(append([]string(nil), p.installPrefix...), packages...)
}
