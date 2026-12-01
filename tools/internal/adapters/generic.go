package adapters

import "github.com/sudoers/camperitos/tools/internal/ports"

// generic is the last resort: it installs nothing, so the core tells the user what to install by hand.
type generic struct{}

func (generic) Name() string                              { return genericName }
func (generic) Matches(map[string]string) bool            { return true }
func (generic) PackageFor(r ports.Requirement) string     { return r.Name }
func (generic) InstallCommand(packages []string) []string { return nil }

func init() { Register(generic{}) }
