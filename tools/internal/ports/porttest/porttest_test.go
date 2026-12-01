package porttest_test

import (
	"strings"
	"testing"

	"github.com/sudoers/camperitos/tools/internal/ports"
	"github.com/sudoers/camperitos/tools/internal/ports/porttest"
)

var reqs = []ports.Requirement{{Name: "podman", Command: "podman"}, {Name: "git", Command: "git"}}

// The fake used across the tests must satisfy the same contract as the real host.
func TestFakeHonoursTheHostContract(t *testing.T) {
	f := porttest.NewFake("present")
	f.Vars["CONTRACT_SET"] = "value"
	f.ExitCodes = map[string]int{"false": 1, "no-such-command": 127}
	porttest.TestHost(t, porttest.HostFixture{
		Host:            f,
		ExistingCommand: "present",
		MissingCommand:  "absent",
		EnvName:         "CONTRACT_SET",
		EnvValue:        "value",
		UnsetEnvName:    "CONTRACT_UNSET",
		Succeeds:        []string{"true"},
		Fails:           []string{"false"},
		NotFound:        []string{"no-such-command"},
	})
}

// --- The suites must be able to fail: each broken implementation below must be caught. ---

type adapterStub struct {
	name    string
	matches func(map[string]string) bool
	pkg     func(ports.Requirement) string
	install func([]string) []string
}

func (a adapterStub) Name() string                          { return a.name }
func (a adapterStub) Matches(m map[string]string) bool      { return a.matches(m) }
func (a adapterStub) PackageFor(r ports.Requirement) string { return a.pkg(r) }
func (a adapterStub) InstallCommand(p []string) []string    { return a.install(p) }

func goodAdapter() adapterStub {
	return adapterStub{
		name:    "good",
		matches: func(map[string]string) bool { return true },
		pkg:     func(r ports.Requirement) string { return r.Name },
		install: func(p []string) []string { return append([]string{"install"}, p...) },
	}
}

func TestAdapterContractCatchesBrokenAdapters(t *testing.T) {
	shared := []string{"install", "podman", "git"}
	cases := map[string]struct {
		mutate func(*adapterStub)
		want   string
	}{
		"empty name": {func(a *adapterStub) { a.name = "" }, "Name() is empty"},
		"matches panics on nil": {func(a *adapterStub) {
			a.matches = func(m map[string]string) bool { return m["ID"] == "x" || m["ID"][0] == 'x' }
		}, "Matches"},
		"empty package": {func(a *adapterStub) { a.pkg = func(ports.Requirement) string { return "" } }, "PackageFor"},
		"unstable package": {func(a *adapterStub) {
			n := 0
			a.pkg = func(r ports.Requirement) string { n++; return r.Name + string(rune('a'+n)) }
		}, "not stable"},
		"forgets a package": {func(a *adapterStub) { a.install = func(p []string) []string { return []string{"install", p[0]} } }, "in order"},
		"wrong order":       {func(a *adapterStub) { a.install = func(p []string) []string { return []string{"install", p[1], p[0]} } }, "in order"},
		"empty command":     {func(a *adapterStub) { a.install = func(p []string) []string { return []string{} } }, "empty command"},
		"modifies its input": {func(a *adapterStub) {
			a.install = func(p []string) []string { p[0] = "changed"; return append([]string{"install"}, p...) }
		}, "modified its input"},
		"shares memory between calls": {func(a *adapterStub) { a.install = func(p []string) []string { return shared } }, "shares memory"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a := goodAdapter()
			c.mutate(&a)
			violations := porttest.CheckAdapter(a, reqs)
			if !anyContains(violations, c.want) {
				t.Errorf("expected a violation containing %q, got %v", c.want, violations)
			}
		})
	}
}

func TestAdapterContractAcceptsGoodAndManualAdapters(t *testing.T) {
	if v := porttest.CheckAdapter(goodAdapter(), reqs); len(v) != 0 {
		t.Errorf("good adapter flagged: %v", v)
	}
	manual := goodAdapter()
	manual.install = func([]string) []string { return nil }
	if v := porttest.CheckAdapter(manual, reqs); len(v) != 0 {
		t.Errorf("manual-mode adapter flagged: %v", v)
	}
}

type brokenHost struct {
	*porttest.Fake
	hasCommand func(string) bool
	osRelease  func() map[string]string
	run        func([]string) int
}

func (h brokenHost) HasCommand(c string) bool {
	if h.hasCommand != nil {
		return h.hasCommand(c)
	}
	return h.Fake.HasCommand(c)
}
func (h brokenHost) OSRelease() map[string]string {
	if h.osRelease != nil {
		return h.osRelease()
	}
	return h.Fake.OSRelease()
}
func (h brokenHost) Run(argv []string) int {
	if h.run != nil {
		return h.run(argv)
	}
	return h.Fake.Run(argv)
}

func TestHostContractCatchesBrokenHosts(t *testing.T) {
	fixture := func(h ports.Host) porttest.HostFixture {
		return porttest.HostFixture{
			Host: h, ExistingCommand: "present", MissingCommand: "absent",
			EnvName: "SET", EnvValue: "v", UnsetEnvName: "UNSET",
			Succeeds: []string{"true"}, Fails: []string{"false"}, NotFound: []string{"nope"},
		}
	}
	base := func() *porttest.Fake {
		f := porttest.NewFake("present")
		f.Vars["SET"] = "v"
		f.ExitCodes = map[string]int{"false": 1, "nope": 127}
		return f
	}
	cases := map[string]struct {
		host ports.Host
		want string
	}{
		"finds everything":    {brokenHost{Fake: base(), hasCommand: func(string) bool { return true }}, "HasCommand"},
		"nil os-release":      {brokenHost{Fake: base(), osRelease: func() map[string]string { return nil }}, "nil"},
		"run always succeeds": {brokenHost{Fake: base(), run: func([]string) int { return 0 }}, "want non-zero"},
		"run panics on empty": {brokenHost{Fake: base(), run: func(a []string) int { _ = a[0]; return 0 }}, "panics"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			violations := porttest.CheckHost(fixture(c.host))
			if !anyContains(violations, c.want) {
				t.Errorf("expected a violation containing %q, got %v", c.want, violations)
			}
		})
	}
}

func anyContains(violations []string, want string) bool {
	for _, v := range violations {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}
