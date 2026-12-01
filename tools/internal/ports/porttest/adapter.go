// Package porttest holds the contract suites for the ports: anything that implements a port must pass them.
// Check* functions return a list of violations (empty = the contract holds) so the suites can themselves be
// tested against deliberately broken implementations. The Test* wrappers report violations to a *testing.T.
package porttest

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/sudoers/camperitos/tools/internal/ports"
)

// CheckAdapter returns every way `a` breaks the ports.Adapter contract:
//   - it has a non-empty name
//   - Matches never panics, not even for a nil or empty os-release
//   - PackageFor returns a non-empty, stable package name for every requirement
//   - InstallCommand either returns nil (manual mode) or a non-empty command that contains every package in order
//   - InstallCommand does not modify its input and never returns memory shared between calls
func CheckAdapter(a ports.Adapter, reqs []ports.Requirement) (violations []string) {
	fail := func(format string, args ...any) { violations = append(violations, fmt.Sprintf(format, args...)) }

	if a.Name() == "" {
		fail("Name() is empty")
	}

	for _, release := range []map[string]string{nil, {}, {"ID": "x", "ID_LIKE": "a b"}} {
		if panicked(func() { a.Matches(release) }) {
			fail("Matches(%v) panics", release)
		}
	}

	var packages []string
	for _, r := range reqs {
		p := a.PackageFor(r)
		if p == "" {
			fail("PackageFor(%q) is empty", r.Name)
		}
		if again := a.PackageFor(r); again != p {
			fail("PackageFor(%q) is not stable: %q then %q", r.Name, p, again)
		}
		packages = append(packages, p)
	}

	input := append([]string(nil), packages...)
	first := a.InstallCommand(input)
	if !reflect.DeepEqual(input, packages) {
		fail("InstallCommand modified its input: %v became %v", packages, input)
	}
	if first == nil {
		return violations // manual mode is a valid answer
	}
	if len(first) == 0 || first[0] == "" {
		fail("InstallCommand returned an empty command: %v", first)
	}
	if !containsInOrder(first, packages) {
		fail("InstallCommand %v does not contain %v in order", first, packages)
	}

	snapshot := append([]string(nil), first...)
	for i := range first {
		first[i] = "MUTATED" // a caller scribbling on the result must not affect later calls
	}
	second := a.InstallCommand(append([]string(nil), packages...))
	if !reflect.DeepEqual(second, snapshot) {
		fail("InstallCommand shares memory between calls: expected %v, got %v after mutating a previous result", snapshot, second)
	}
	return violations
}

// TestAdapter runs CheckAdapter and reports each violation as a test error.
func TestAdapter(t *testing.T, a ports.Adapter, reqs []ports.Requirement) {
	t.Helper()
	for _, v := range CheckAdapter(a, reqs) {
		t.Errorf("adapter %q: %s", a.Name(), v)
	}
}

func containsInOrder(command, packages []string) bool {
	i := 0
	for _, part := range command {
		if i < len(packages) && part == packages[i] {
			i++
		}
	}
	return i == len(packages)
}

func panicked(f func()) (did bool) {
	defer func() {
		if recover() != nil {
			did = true
		}
	}()
	f()
	return false
}
