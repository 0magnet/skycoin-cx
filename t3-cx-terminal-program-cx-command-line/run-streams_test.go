package cx

import (
	"bytes"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// The Go stack of --debug-go-stack goes to the stderr of its run and not to
// that of the process.
func TestFunctionalDebugGoStackToRunStderr(t *testing.T) {
	dir := t.TempDir()
	program := programRunTestProgramWrite(t, dir, "divide.cx", "package main\n\nfunc main() {\n\tvar zero i32\n\ti32.print(1 / zero)\n}\n")
	for _, executor := range []string{"old", "vm"} {
		var stdout, stderr bytes.Buffer
		code := SourceFilesExecuteFon([]string{"--debug-go-stack", "--executor=" + executor, "--sandbox=" + dir, program}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsStdoutWriter: &stdout, SourceFilesExecuteOptionsStderrWriter: &stderr})
		if code == valuetypes.CXSuccess || !strings.Contains(stderr.String(), "goroutine ") {
			t.Errorf("%s: exit %d, stderr %q", executor, code, stderr.String())
		}
	}
}
