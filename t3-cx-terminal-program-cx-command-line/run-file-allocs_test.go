//go:build !nocxos

package cx

import (
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
)

const runFileWriteReadLoopSource = `package main

import "sys/os"

func main() {
	var file i32 = os.FileCreate("allocs.txt")
	var i i32
	var ok bool
	var position i64
	var value ui32
	for i = 0; i < COUNT; i++ {
		position = os.FileDescriptorSetOffset(file, 0L, 0)
		ok = os.FileDescriptorWriteUi32(file, 7U)
		position = os.FileDescriptorSetOffset(file, 0L, 0)
		value, ok = os.FileDescriptorReadUi32(file)
		ok = os.FileDescriptorSyncWrittenBytesToDisk(file)
		ok = os.FileDescriptorClose(-1)
	}
	ok = os.FileDescriptorClose(file)
}
`

// runFileLoopAllocs returns the allocations of one old loop run of source
// with COUNT replaced by count, on a memory file system, each run on its own
// compile as in runPrintAllocs.
func runFileLoopAllocs(t *testing.T, compileState *astbuild.CxCompileState, count int) float64 {
	t.Helper()
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		compileRunProgram(t, compileState, runBenchProgram{name: "file", source: strings.ReplaceAll(runFileWriteReadLoopSource, "COUNT", strconv.Itoa(count))})
		compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
		minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
		compileState.CxCompileStateAst.ProgramRun.CxIrRunFileSystem = sandbox.FileSystemMemoryMake()
		interpreter.RunPrepare(compileState.CxCompileStateAst)
		compiled = append(compiled, compileState.CxCompileStateAst)
	}
	next := 0
	return testing.AllocsPerRun(runs, func() {
		if err := interpreter.RunCompiled(compiled[next], 0, nil); err != nil {
			t.Fatal(err)
		}
		next++
	})
}

// TestFunctionalRunFileLoopAllocs writes, seeks, reads and syncs a file on the
// ram disk, and closes an unknown handle, once and a thousand times on the
// old loop. Both runs allocate the same, so the file commands allocate
// nothing, docs/Sandbox.md section 2.
func TestFunctionalRunFileLoopAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	once := runFileLoopAllocs(t, compileState, 1)
	thousand := runFileLoopAllocs(t, compileState, 1000)
	if thousand != once {
		t.Errorf("%.0f allocations a run with 1000 loops, %.0f with 1", thousand, once)
	}
}
