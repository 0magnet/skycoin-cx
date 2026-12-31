package cx

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// runLibraryCallLoopSource makes 400,000 system library calls with scalar
// operands, in three libraries.
const runLibraryCallLoopSource = `package main

import "sys/os"
import "sys/net"
import "sys/cipher"

func main() {
	var i i32
	var closed bool
	var state i32
	for i = 0; i < 100000; i++ {
		closed = os.FileDescriptorClose(-1)
		closed = net.SocketClose(-1)
		state = cipher.Blake3HashStateCreate()
		cipher.Blake3HashStateRelease(state)
	}
}
`

// runLibraryCallLoopCompile compiles runLibraryCallLoopSource with its
// libraries enabled.
func runLibraryCallLoopCompile(tb testing.TB, compileState *astbuild.CxCompileState) {
	compileRunProgram(tb, compileState, runBenchProgram{name: "library-loop", source: runLibraryCallLoopSource})
	for _, library := range []int{opcodetable.LibraryCodeFile, opcodetable.LibraryCodeNet, opcodetable.LibraryCodeCipher} {
		compileState.CxCompileStateAst.ProgramLibrariesEnabled[library] = true
	}
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
}

// BenchmarkRunLibraryCall times a loop of system library calls on the old
// loop and on vm (decision D96).
func BenchmarkRunLibraryCall(b *testing.B) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	b.Run("old", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			runLibraryCallLoopCompile(b, compileState)
			interpreter.RunPrepare(compileState.CxCompileStateAst)
			b.StartTimer()
			if err := interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("vm", func(b *testing.B) {
		runLibraryCallLoopCompile(b, compileState)
		image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
		if outside != "" {
			b.Fatalf("does not lower: %s", outside)
		}
		machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if code := programrun.ExecutorVmRunMachine(compileState.CxCompileStateAst, machine); code != valuetypes.CXSuccess {
				b.Fatalf("code %d", code)
			}
		}
	})
}
