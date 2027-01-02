package cx

import (
	"bytes"
	"context"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// A run that its host stops while it waits for the compile of another program compiles
// nothing, so it prints no error of its source.
func TestFunctionalRunStopBeforeCompile(t *testing.T) {
	stop, runStop := context.WithCancel(context.Background())
	var printed bytes.Buffer
	exitCode := make(chan int, 1)
	programRunStateLock.Lock()
	go func() {
		exitCode <- SourceFilesExecuteFon([]string{"--enable=" + cxAbiHostServerLibraries}, SourceFilesExecuteOptions{
			SourceFilesExecuteOptionsSourceText:   "package main\n\nfunc main() {\n\tmissing()\n}\n",
			SourceFilesExecuteOptionsStdoutWriter: &printed,
			SourceFilesExecuteOptionsStderrWriter: &printed,
			SourceFilesExecuteOptionsStopContext:  stop,
		})
	}()
	runStop()
	programRunStateLock.Unlock()
	if code := <-exitCode; code != valuetypes.CXRuntimeStopped || printed.Len() != 0 {
		t.Errorf("exit %d, want %d, printed %q", code, valuetypes.CXRuntimeStopped, printed.String())
	}
}
