package core_test

import (
	"strings"
	"testing"

	"github.com/sudoers/camperitos/tools/internal/adapters"
	"github.com/sudoers/camperitos/tools/internal/core"
	"github.com/sudoers/camperitos/tools/internal/ports/porttest"
)

// installingFake is the shared fake plus one behaviour: a successful `sudo ...` install makes podman and git available.
func installingFake(installFails bool, commands ...string) *porttest.Fake {
	h := porttest.NewFake(commands...)
	h.OnRun = func(f *porttest.Fake, argv []string) int {
		if argv[0] == "sudo" {
			if installFails {
				return 1
			}
			f.Commands["podman"], f.Commands["git"] = true, true
		}
		return 0
	}
	return h
}

type result struct {
	code   int
	output string
}

func setup(t *testing.T, h *porttest.Fake, adapterName string, mutate func(*core.Options)) result {
	t.Helper()
	adapter, ok := adapters.ByName(adapterName)
	if !ok {
		t.Fatalf("unknown adapter %q", adapterName)
	}
	var said []string
	opts := core.Options{
		Say:        func(s string) { said = append(said, s) },
		Confirm:    func(string) bool { return true },
		BuildImage: true,
	}
	if mutate != nil {
		mutate(&opts)
	}
	return result{core.Run(h, adapter, opts), strings.Join(said, "\n")}
}

func TestWhenEverythingIsInstalledItOnlyBuildsTheTestImage(t *testing.T) {
	h := installingFake(false, "podman", "git")
	if r := setup(t, h, "fedora", nil); r.code != 0 {
		t.Fatalf("exit %d", r.code)
	}
	if got := h.RanCommands(); len(got) != 1 || got[0] != "just test-image" {
		t.Errorf("ran %v, want only [just test-image]", got)
	}
}

func TestInstallsMissingPackagesWithTheAdapterCommandThenBuilds(t *testing.T) {
	h := installingFake(false)
	if r := setup(t, h, "arch", nil); r.code != 0 {
		t.Fatalf("exit %d", r.code)
	}
	got := h.RanCommands()
	if len(got) != 2 || got[0] != "sudo pacman -S --needed --noconfirm podman git" || got[1] != "just test-image" {
		t.Errorf("ran %v", got)
	}
}

func TestDecliningTheConfirmationInstallsNothing(t *testing.T) {
	h := installingFake(false)
	r := setup(t, h, "fedora", func(o *core.Options) { o.Confirm = func(string) bool { return false } })
	if r.code != 1 || len(h.Ran) != 0 {
		t.Errorf("code=%d ran=%v, want code 1 and nothing run", r.code, h.Ran)
	}
}

func TestAssumeYesSkipsTheQuestion(t *testing.T) {
	h := installingFake(false)
	r := setup(t, h, "fedora", func(o *core.Options) {
		o.AssumeYes = true
		o.Confirm = func(string) bool { t.Error("must not ask"); return false }
	})
	if r.code != 0 {
		t.Errorf("exit %d", r.code)
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	h := installingFake(false)
	r := setup(t, h, "fedora", func(o *core.Options) { o.DryRun = true })
	if r.code != 0 || len(h.Ran) != 0 || !strings.Contains(r.output, "[dry-run]") {
		t.Errorf("code=%d ran=%v output=%q", r.code, h.Ran, r.output)
	}
}

func TestGenericAdapterExplainsWhatToInstallAndRunsNothing(t *testing.T) {
	h := installingFake(false)
	r := setup(t, h, "generic", nil)
	if r.code != 1 || len(h.Ran) != 0 {
		t.Errorf("code=%d ran=%v", r.code, h.Ran)
	}
	for _, want := range []string{"podman", "adapters/README.md"} {
		if !strings.Contains(r.output, want) {
			t.Errorf("output does not mention %q:\n%s", want, r.output)
		}
	}
}

func TestFailedInstallIsReportedAndTheImageIsNotBuilt(t *testing.T) {
	h := installingFake(true)
	r := setup(t, h, "fedora", nil)
	if r.code != 1 {
		t.Errorf("exit %d, want 1", r.code)
	}
	for _, c := range h.RanCommands() {
		if c == "just test-image" {
			t.Error("built the image after a failed install")
		}
	}
}

func TestNoBuildSkipsTheImage(t *testing.T) {
	h := installingFake(false, "podman", "git")
	setup(t, h, "fedora", func(o *core.Options) { o.BuildImage = false })
	if len(h.Ran) != 0 {
		t.Errorf("ran %v, want nothing", h.Ran)
	}
}

func TestWarnsWhenThereIsNoWaylandSession(t *testing.T) {
	h := installingFake(false, "podman", "git")
	h.Vars = map[string]string{}
	if r := setup(t, h, "fedora", nil); !strings.Contains(r.output, "Wayland") {
		t.Errorf("no Wayland warning:\n%s", r.output)
	}
}

func TestWarnsAboutWSL(t *testing.T) {
	h := installingFake(false, "podman", "git")
	h.Vars = map[string]string{"WSL_DISTRO_NAME": "Ubuntu"}
	if r := setup(t, h, "fedora", nil); !strings.Contains(r.output, "WSL") {
		t.Errorf("no WSL warning:\n%s", r.output)
	}
}
