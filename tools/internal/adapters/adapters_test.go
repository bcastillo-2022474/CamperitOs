package adapters_test

import (
	"strings"
	"testing"

	"github.com/sudoers/camperitos/tools/internal/adapters"
	"github.com/sudoers/camperitos/tools/internal/core"
	"github.com/sudoers/camperitos/tools/internal/host"
	"github.com/sudoers/camperitos/tools/internal/ports/porttest"
)

// Real /etc/os-release contents and the adapter each must select.
var distros = []struct {
	name, osRelease, want string
}{
	{"Fedora", "ID=fedora\nVERSION_ID=43\n", "fedora"},
	{"Fedora Asahi Remix", "ID=fedora-asahi-remix\nID_LIKE=fedora\n", "fedora"},
	{"Ubuntu", "ID=ubuntu\nID_LIKE=debian\n", "debian"},
	{"Debian", "ID=debian\n", "debian"},
	{"Linux Mint", "ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", "debian"},
	{"Arch", "ID=arch\n", "arch"},
	{"Manjaro", "ID=manjaro\nID_LIKE=arch\n", "arch"},
	{"NixOS (no adapter of its own)", "ID=nixos\n", "generic"},
	{"no os-release", "", "generic"},
}

func TestChoosePicksTheRightAdapterForRealOSReleaseFiles(t *testing.T) {
	for _, d := range distros {
		t.Run(d.name, func(t *testing.T) {
			got := adapters.Choose(host.ParseOSRelease(d.osRelease)).Name()
			if got != d.want {
				t.Errorf("got adapter %q, want %q", got, d.want)
			}
		})
	}
}

// Every registered adapter, including ones added later by the community, must pass the shared contract suite.
func TestEveryAdapterHonoursTheAdapterContract(t *testing.T) {
	for _, a := range adapters.All() {
		t.Run(a.Name(), func(t *testing.T) { porttest.TestAdapter(t, a, core.Requirements) })
	}
}

func TestGenericIsLastAndMatchesEverything(t *testing.T) {
	all := adapters.All()
	last := all[len(all)-1]
	if last.Name() != "generic" || !last.Matches(map[string]string{"ID": "anything"}) {
		t.Errorf("last adapter is %q, want generic matching everything", last.Name())
	}
}

func TestAdapterNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range adapters.All() {
		if seen[a.Name()] {
			t.Errorf("duplicate adapter name %q", a.Name())
		}
		seen[a.Name()] = true
	}
}

func TestInstallCommandsForKnownAdapters(t *testing.T) {
	want := map[string]string{
		"fedora": "sudo dnf install -y podman git",
		"arch":   "sudo pacman -S --needed --noconfirm podman git",
		"debian": "sudo apt-get install -y podman git",
	}
	for name, expected := range want {
		a, ok := adapters.ByName(name)
		if !ok {
			t.Fatalf("adapter %q not registered", name)
		}
		if got := strings.Join(a.InstallCommand([]string{"podman", "git"}), " "); got != expected {
			t.Errorf("%s: got %q, want %q", name, got, expected)
		}
	}
}
