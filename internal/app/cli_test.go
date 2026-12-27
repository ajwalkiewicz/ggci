package app

import (
	"flag"
	"os"
	"os/exec"
	"runtime"
	"testing"
)

func TestVersion(t *testing.T) {
	// -Version exits the process, so exercise it in a child test binary.
	if args := flag.Args(); len(args) == 1 && args[0] == "-Version" {
		Run(args)
		t.Fatal("-Version returned instead of exiting")
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestVersion$", "--", "-Version")
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("-Version: %v: %s", err, got)
	}
	if want := "ggci " + version + " " + runtime.GOARCH + "\n"; string(got) != want {
		t.Errorf("-Version output = %q, want %q", got, want)
	}
}
