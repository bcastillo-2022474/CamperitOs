// Package host is the real implementation of ports.Host: the only code that touches the operating system.
package host

import (
	"os"
	"os/exec"
	"strings"
)

type Real struct{}

func (Real) HasCommand(command string) bool {
	_, err := exec.LookPath(command)
	return err == nil
}

func (Real) OSRelease() map[string]string {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		if data, err := os.ReadFile(path); err == nil {
			return ParseOSRelease(string(data))
		}
	}
	return map[string]string{}
}

func (Real) Env(name string) string { return os.Getenv(name) }

// Run executes the command attached to the terminal (so sudo can ask for a password) and returns its exit code.
func (Real) Run(argv []string) int {
	if len(argv) == 0 {
		return 127
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode()
		}
		return 127
	}
	return 0
}

// ParseOSRelease parses the KEY=value format of /etc/os-release, removing surrounding quotes.
func ParseOSRelease(text string) map[string]string {
	values := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		key, raw, found := strings.Cut(line, "=")
		if line == "" || strings.HasPrefix(line, "#") || !found {
			continue
		}
		values[key] = strings.Trim(raw, `"'`)
	}
	return values
}
