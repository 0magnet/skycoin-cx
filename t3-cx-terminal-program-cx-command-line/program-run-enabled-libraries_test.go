package cx

import (
	"bytes"
	"strings"
	"sync"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// Programs that share the opcode table of the process keep their own enabled libraries.
func TestIntegrationProgramsEnabledLibraries(t *testing.T) {
	const source = "package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tprintf(\"opens %v\\n\", os.FileOpenWithReadAccess(\"missing\") >= 0)\n}\n"
	var runs sync.WaitGroup
	for index := range 16 {
		library, wantCode, wantText := "file", valuetypes.CXSuccess, "opens false\n"
		if index%2 == 1 {
			library, wantCode, wantText = "clock", valuetypes.CXRuntimeLibraryDisabled, "file"
		}
		runs.Go(func() {
			var printed bytes.Buffer
			code := SourceFilesExecuteFon([]string{"--enable=" + library}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsSourceText: source, SourceFilesExecuteOptionsStdoutWriter: &printed, SourceFilesExecuteOptionsStderrWriter: &printed})
			if code != wantCode || !strings.Contains(printed.String(), wantText) {
				t.Errorf("--enable=%s: exit %d, want %d, printed %q", library, code, wantCode, printed.String())
			}
		})
	}
	runs.Wait()
}
