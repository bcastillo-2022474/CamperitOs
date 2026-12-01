package porttest

import (
	"fmt"
	"testing"

	"github.com/sudoers/camperitos/tools/internal/ports"
)

// HostFixture describes a scenario for a Host implementation. Each implementation arranges the world so the
// scenario is true (the real host uses commands and variables that exist on any Linux; the fake is configured).
type HostFixture struct {
	Host            ports.Host
	ExistingCommand string   // a command HasCommand must find
	MissingCommand  string   // a command HasCommand must not find
	EnvName         string   // a variable that is set...
	EnvValue        string   // ...to this value
	UnsetEnvName    string   // a variable that is not set
	Succeeds        []string // argv whose Run returns 0
	Fails           []string // argv whose Run returns non-zero
	NotFound        []string // argv for a command that does not exist: Run returns non-zero
}

// CheckHost returns every way the host breaks the ports.Host contract:
//   - HasCommand tells existing from missing commands
//   - OSRelease never returns nil (an unreadable file is an empty map)
//   - Env returns the value of a set variable and "" for an unset one
//   - Run returns the command's exit code: 0, non-zero, and non-zero (not a panic) for a missing command or empty argv
func CheckHost(f HostFixture) (violations []string) {
	fail := func(format string, args ...any) { violations = append(violations, fmt.Sprintf(format, args...)) }
	guard := func(what string, fn func()) {
		if panicked(fn) {
			fail("%s panics", what)
		}
	}
	h := f.Host

	guard("HasCommand", func() {
		if !h.HasCommand(f.ExistingCommand) {
			fail("HasCommand(%q) = false, want true", f.ExistingCommand)
		}
		if h.HasCommand(f.MissingCommand) {
			fail("HasCommand(%q) = true, want false", f.MissingCommand)
		}
	})
	guard("OSRelease", func() {
		if h.OSRelease() == nil {
			fail("OSRelease() returned nil, want a (possibly empty) map")
		}
	})
	guard("Env", func() {
		if got := h.Env(f.EnvName); got != f.EnvValue {
			fail("Env(%q) = %q, want %q", f.EnvName, got, f.EnvValue)
		}
		if got := h.Env(f.UnsetEnvName); got != "" {
			fail("Env(%q) = %q, want \"\" for an unset variable", f.UnsetEnvName, got)
		}
	})
	guard("Run", func() {
		if code := h.Run(f.Succeeds); code != 0 {
			fail("Run(%v) = %d, want 0", f.Succeeds, code)
		}
		if code := h.Run(f.Fails); code == 0 {
			fail("Run(%v) = 0, want non-zero", f.Fails)
		}
		if code := h.Run(f.NotFound); code == 0 {
			fail("Run(%v) = 0 for a command that does not exist, want non-zero", f.NotFound)
		}
		if code := h.Run(nil); code == 0 {
			fail("Run(nil) = 0, want non-zero for an empty command")
		}
	})
	return violations
}

// TestHost runs CheckHost and reports each violation as a test error.
func TestHost(t *testing.T, f HostFixture) {
	t.Helper()
	for _, v := range CheckHost(f) {
		t.Errorf("host: %s", v)
	}
}
