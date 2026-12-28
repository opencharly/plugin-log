package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestDirectInvocationIsRefused runs the binary's main without `serve`: it says that the command runs
// through charly and ends with status 2 (D-PROTO-2).
func TestDirectInvocationIsRefused(t *testing.T) {
	if os.Getenv("PLUGIN_LOG_RUN_MAIN") == "1" {
		os.Args = os.Args[:1]
		main()
		return
	}
	run := exec.Command(os.Args[0], "-test.run=^TestDirectInvocationIsRefused$")
	run.Env = []string{"PLUGIN_LOG_RUN_MAIN=1"}
	out, err := run.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 || !strings.Contains(string(out), "charly log runs through charly") {
		t.Fatalf("direct invocation: %v, output %q", err, out)
	}
}
