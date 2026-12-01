package porttest

import (
	"strings"
	"sync"
)

// Fake is an in-memory ports.Host for tests of code that uses a Host. It is not a mock: it behaves like a
// machine, and it is held to the same contract as the real host (see fake_test.go).
type Fake struct {
	mu       sync.Mutex
	Commands map[string]bool   // commands HasCommand reports as installed
	Release  map[string]string // contents of /etc/os-release
	Vars     map[string]string // environment variables
	// OnRun, when set, decides the exit code of Run (and may change the fake, e.g. an install adds commands).
	// When nil, Run follows ExitCodes and otherwise succeeds.
	OnRun     func(f *Fake, argv []string) int
	ExitCodes map[string]int // joined argv -> exit code
	Ran       [][]string     // every command Run received, in order
}

// NewFake returns a fake with the given commands installed and a Wayland session available.
func NewFake(commands ...string) *Fake {
	f := &Fake{Commands: map[string]bool{}, Release: map[string]string{}, Vars: map[string]string{"WAYLAND_DISPLAY": "wayland-0"}}
	for _, c := range commands {
		f.Commands[c] = true
	}
	return f
}

func (f *Fake) HasCommand(command string) bool { return f.Commands[command] }

func (f *Fake) OSRelease() map[string]string {
	if f.Release == nil {
		return map[string]string{}
	}
	return f.Release
}

func (f *Fake) Env(name string) string { return f.Vars[name] }

func (f *Fake) Run(argv []string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(argv) == 0 {
		return 127
	}
	f.Ran = append(f.Ran, append([]string(nil), argv...))
	if f.OnRun != nil {
		return f.OnRun(f, argv)
	}
	return f.ExitCodes[strings.Join(argv, " ")]
}

// RanCommands returns every command passed to Run, each joined by spaces.
func (f *Fake) RanCommands() []string {
	var out []string
	for _, argv := range f.Ran {
		out = append(out, strings.Join(argv, " "))
	}
	return out
}
