package host_test

import (
	"testing"

	"github.com/sudoers/camperitos/tools/internal/host"
	"github.com/sudoers/camperitos/tools/internal/ports"
	"github.com/sudoers/camperitos/tools/internal/ports/porttest"
)

var _ ports.Host = host.Real{}

// The real host must satisfy the same contract the fake is held to.
func TestRealHostHonoursTheHostContract(t *testing.T) {
	t.Setenv("CAMPERITOS_CONTRACT_SET", "value")
	porttest.TestHost(t, porttest.HostFixture{
		Host:            host.Real{},
		ExistingCommand: "sh",
		MissingCommand:  "camperitos-no-such-command",
		EnvName:         "CAMPERITOS_CONTRACT_SET",
		EnvValue:        "value",
		UnsetEnvName:    "CAMPERITOS_CONTRACT_UNSET",
		Succeeds:        []string{"true"},
		Fails:           []string{"false"},
		NotFound:        []string{"camperitos-no-such-command"},
	})
}

func TestParseOSRelease(t *testing.T) {
	got := host.ParseOSRelease("# comment\nID=fedora\nNAME=\"Fedora Linux\"\nID_LIKE='a b'\n\nbroken line\n")
	want := map[string]string{"ID": "fedora", "NAME": "Fedora Linux", "ID_LIKE": "a b"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}
