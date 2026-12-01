// Package adapters holds one Adapter per distro family plus a generic fallback.
// Each adapter file registers itself in init(); adding a distro means adding a file.
package adapters

import (
	"sort"

	"github.com/sudoers/camperitos/tools/internal/ports"
)

const genericName = "generic"

var registry []ports.Adapter

// Register adds an adapter. Call it from an init() function.
func Register(a ports.Adapter) { registry = append(registry, a) }

// All returns every adapter sorted by name, with the generic one always last.
func All() []ports.Adapter {
	out := append([]ports.Adapter(nil), registry...)
	sort.Slice(out, func(i, j int) bool {
		gi, gj := out[i].Name() == genericName, out[j].Name() == genericName
		if gi != gj {
			return gj
		}
		return out[i].Name() < out[j].Name()
	})
	return out
}

// Choose returns the first adapter that matches the distro (generic matches everything).
func Choose(osRelease map[string]string) ports.Adapter {
	for _, a := range All() {
		if a.Matches(osRelease) {
			return a
		}
	}
	panic("adapters: no adapter matched; the generic adapter must always match")
}

// ByName looks an adapter up by its name.
func ByName(name string) (ports.Adapter, bool) {
	for _, a := range All() {
		if a.Name() == name {
			return a, true
		}
	}
	return nil, false
}
