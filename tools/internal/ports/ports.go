// Package ports defines the interfaces devsetup's core depends on.
// The core knows nothing about concrete distros or the real operating system.
package ports

// Requirement is something the development environment needs.
type Requirement struct {
	Name    string // logical name (e.g. "podman"); each adapter translates it to a package
	Command string // binary that must exist on PATH
	Why     string // shown to the user
}

// Host is the real machine: the only thing that touches the system.
// Tests replace it with an in-memory fake.
type Host interface {
	HasCommand(command string) bool
	OSRelease() map[string]string
	Env(name string) string
	Run(argv []string) int // exit code
}

// Adapter knows how to install things on one family of distros.
// To support a new one, see internal/adapters/README.md.
type Adapter interface {
	Name() string
	// Matches reports whether this adapter handles the distro (compared against ID and ID_LIKE).
	Matches(osRelease map[string]string) bool
	// PackageFor returns the package that provides the requirement on this distro.
	PackageFor(r Requirement) string
	// InstallCommand returns the command that installs the packages,
	// or nil if this adapter cannot install (manual mode).
	InstallCommand(packages []string) []string
}
