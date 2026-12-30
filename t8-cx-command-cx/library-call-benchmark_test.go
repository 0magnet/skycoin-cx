package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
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
		closed = os.FileDescriptorCloseFon(-1)
		closed = net.SocketCloseFon(-1)
		state = cipher.Blake3HashStateCreateFon()
		cipher.Blake3HashStateReleaseFon(state)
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
	core.LibrariesEnabledResolve(compileState.CxCompileStateAst)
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
