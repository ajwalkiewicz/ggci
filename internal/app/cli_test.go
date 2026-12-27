package app

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func TestVersion(t *testing.T) {
	// -Version exits the process, so exercise it in a child test binary.
	if os.Getenv("GGCI_TEST_VERSION") == "1" {
		Run([]string{"-Version"})
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestVersion$")
	cmd.Env = []string{"GGCI_TEST_VERSION=1"}
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("-Version: %v: %s", err, got)
	}
	if want := "ggci " + version + " " + runtime.GOARCH + "\n"; string(got) != want {
		t.Errorf("-Version output = %q, want %q", got, want)
	}
}
