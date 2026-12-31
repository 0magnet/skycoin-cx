package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// The lines that open the CX blocks of LanguageGuide.md.
const (
	guideFenceCompile      = "```cx"
	guideFenceCompileError = "```cx compile-error"
)

// programsOfGuideCheck compiles each CX block of LanguageGuide.md that has a
// func main with cx -ast. A compile-error block must fail to compile.
func programsOfGuideCheck(tests cxProgramTestRunner) {
	guide, err := os.ReadFile(filepath.Join(tests.testsDirectory, "..", "LanguageGuide.md"))
	if err != nil {
		tests.t.Fatal(err)
	}
	directory := programsTemporaryDirectoryMake(tests.t, tests.testsDirectory, "guide-snippets-")

	var block []string
	var fence string
	var startLine int
	for index, line := range strings.Split(string(guide), "\n") {
		line = strings.TrimRight(line, "\r")
		if fence == "" {
			if line == guideFenceCompile || line == guideFenceCompileError {
				fence = line
				startLine = index + 2
				block = block[:0]
			}
			continue
		}
		if line != "```" {
			block = append(block, line)
			continue
		}

		source := strings.Join(block, "\n") + "\n"
		exitCode := valuetypes.CXSuccess
		if fence == guideFenceCompileError {
			exitCode = valuetypes.CXCompilationError
		}
		fence = ""
		if !strings.Contains(source, "func main") {
			continue
		}
		programFileName := fmt.Sprintf("guide-L%04d.cx", startLine)
		if err := os.WriteFile(filepath.Join(directory, programFileName), []byte(source), 0o644); err != nil {
			tests.t.Fatal(err)
		}
		tests.programCheckExitCode("-ast "+filepath.Base(directory)+"/"+programFileName, exitCode, fmt.Sprintf("LanguageGuide.md line %d", startLine))
	}
}
