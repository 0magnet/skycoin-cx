package cx

import (
	"bytes"
	"path/filepath"
	"sync"
	"testing"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
)

// Programs that keep hashes, images, types, expressions and Go objects in
// their run print at the same time what each prints alone.
func TestIntegrationRunStateLibrariesConcurrent(t *testing.T) {
	var programs []string
	for _, pattern := range []string{"../tests/functional/test-cipher-library.cx", "../tests/functional/test-cxir-*.cx", "../tests/functional/test-meta-*.cx", "../tests/functional/test-reflect-*.cx", "../tests/functional/test-serialize-*.cx", "../tests/functional/test-regexp-*.cx", "../t2-cx-built-in-package-go-standard-library-bindings/testdata/go[ls]*.cx"} {
		matches, err := filepath.Glob(pattern)
		if err != nil || len(matches) == 0 {
			t.Fatalf("no programs for %s: %v", pattern, err)
		}
		programs = append(programs, matches...)
	}
	run := func(program string, executor string) (int, string) {
		var output bytes.Buffer
		code := SourceFilesExecuteFon([]string{"--enable=cipher,reflect,serialize,meta,cxir", "--executor=" + executor, "--sandbox=" + filepath.Dir(program), program}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsStdoutWriter: &output, SourceFilesExecuteOptionsStderrWriter: &output})
		return code, output.String()
	}
	for _, executor := range []string{"old", "auto"} {
		var runs sync.WaitGroup
		for _, program := range programs {
			codeAlone, outputAlone := run(program, executor)
			for range 3 {
				runs.Go(func() {
					if code, output := run(program, executor); code != codeAlone || output != outputAlone {
						t.Errorf("%s on %s: exit %d, alone %d, %s", program, executor, code, codeAlone, firstDifference(output, outputAlone))
					}
				})
			}
		}
		runs.Wait()
	}
}

// A run that calls these libraries does not wait for the end of another.
func TestFunctionalRunStateLibrariesNotShared(t *testing.T) {
	for _, library := range []int{opcodetable.LibraryCodeCipher, opcodetable.LibraryCodeReflect, opcodetable.LibraryCodeSerialize, opcodetable.LibraryCodeMeta, opcodetable.LibraryCodeCxir} {
		prgrm := registry.CxAstWithoutPackagesMakeFof()
		prgrm.ProgramLibrariesUsed[library] = true
		if programRunStateShared(prgrm) {
			t.Errorf("library %s holds the lock of the process", opcodetable.LibraryNameOf(library))
		}
	}
}
