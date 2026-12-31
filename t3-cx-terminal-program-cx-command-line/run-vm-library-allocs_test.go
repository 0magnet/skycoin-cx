//go:build !nocxos

package cx

import (
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// runVmLibraryLoopAllocs compiles source with COUNT replaced by count and
// the file and terminal libraries enabled, runs it on vm over a memory file system with
// standard input read from stdinText, and returns the allocations per run.
func runVmLibraryLoopAllocs(t *testing.T, compileState *astbuild.CxCompileState, source string, count int, stdinText string) float64 {
	t.Helper()
	compileRunProgram(t, compileState, runBenchProgram{name: "loop", source: strings.ReplaceAll(source, "COUNT", strconv.Itoa(count))})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeTerminal] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	compileState.CxCompileStateAst.ProgramRun.CxIrRunFileSystem = sandbox.FileSystemMemoryMake()
	compileState.CxCompileStateAst.ProgramStdinInit(strings.NewReader(stdinText))
	image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
	return testing.AllocsPerRun(3, func() {
		if code := programrun.ExecutorVmRunMachine(compileState.CxCompileStateAst, machine); code != valuetypes.CXSuccess {
			t.Fatalf("count %d: code %d", count, code)
		}
	})
}

const runVmFileSyncSeekLoopSource = `package main

import "sys/os"

func main() {
	var file i32 = os.FileCreate("allocs.txt")
	var i i32
	var synced bool
	var position i64
	for i = 0; i < COUNT; i++ {
		synced = os.FileDescriptorSyncWrittenBytesToDisk(file)
		position = os.FileDescriptorSetOffset(file, 0L, 0)
		synced = os.FileDescriptorSyncWrittenBytesToDisk(-1)
	}
	var closed bool = os.FileDescriptorClose(file)
}
`

const runVmInputLineReadLoopSource = `package main

import "sys/os"

func main() {
	var line [16]ui8
	var length i32
	var i i32
	for i = 0; i < COUNT; i++ {
		length = os.StandardInputReadLine(line)
	}
}
`

// TestFunctionalRunVmLibraryLoopAllocs runs os.FileDescriptorSyncWrittenBytesToDisk and os.FileDescriptorSetOffset on an open
// and an unknown handle, and os.StandardInputReadLine, once and a thousand times
// on vm. Both runs allocate the same, so the calls in the loop allocate
// nothing (VMALLOC-018).
func TestFunctionalRunVmLibraryLoopAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	stdinText := strings.Repeat("12345\n", 5000)
	for name, source := range map[string]string{"sync and seek": runVmFileSyncSeekLoopSource, "input line read": runVmInputLineReadLoopSource} {
		once := runVmLibraryLoopAllocs(t, compileState, source, 1, stdinText)
		thousand := runVmLibraryLoopAllocs(t, compileState, source, 1000, stdinText)
		if thousand != once {
			t.Errorf("%s: %.0f allocations a run with 1000 calls, %.0f with 1", name, thousand, once)
		}
	}
}
