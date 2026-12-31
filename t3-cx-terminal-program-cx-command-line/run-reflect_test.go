package cx

import (
	"runtime/debug"
	"testing"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// runReflectSource calls every kind of reflect function in a loop, the
// reads of the table, a field copy each way and a name read.
const runReflectSource = `package main

import "sys/reflect"

type Pair struct {
	left  i32
	right [2]i64
}

func (p Pair) Sum() (total i64) {
	total = 0L
}

func main() {
	var pair Pair
	var buffer [16]ui8
	var t i64
	var total i32
	var i i32
	for i = 0; i < 100; i++ {
		t = reflect.CxValueReadType(pair)
		total = total + reflect.CxTypeReadKind(t) + reflect.CxStructReadFieldCount(t) + reflect.CxStructReadFieldOffsetInBytes(t, 1)
		total = total + reflect.CxArrayReadElementCount(reflect.CxStructReadFieldType(t, 1))
		total = total + reflect.CxFunctionReadInputCount(reflect.CxStructReadMethodFunction(t, 0))
		total = total + reflect.CxStructFindFieldOrdinalByNameGid(t, reflect.CxStructReadFieldNameGid(t, 1))
		total = total + reflect.CxStructReadFieldBytes(pair, t, 0, buffer)
		total = total + reflect.CxStructWriteFieldBytes(pair, t, 0, buffer)
		total = total + reflect.CxStringPoolReadText(reflect.CxTypeReadNameGid(t), buffer)
	}
	printf("%d\n", total)
}
`

// runReflectCompile compiles runReflectSource with the reflect library
// enabled.
func runReflectCompile(tb testing.TB, compileState *astbuild.CxCompileState) *ast.CXProgram {
	compileRunProgram(tb, compileState, runBenchProgram{name: "reflect", source: runReflectSource})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeReflect] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	return compileState.CxCompileStateAst
}

// TestFunctionalRunReflectAllocs fails when a reflect function allocates Go memory on
// the old loop. The table is built once before the run (decision D150).
func TestFunctionalRunReflectAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		prgrm := runReflectCompile(t, compileState)
		interpreter.RunPrepare(prgrm)
		compiled = append(compiled, prgrm)
	}
	for _, prgrm := range compiled {
		prgrm.ProgramReflectTableSet(ast.ReflectTableBuild(prgrm))
	}
	next := 0
	allocs := testing.AllocsPerRun(runs, func() {
		if err := interpreter.RunCompiled(compiled[next], 0, nil); err != nil {
			t.Fatal(err)
		}
		next++
	})
	if allocs != 0 {
		t.Errorf("%.0f allocations per run of 100 iterations, want 0", allocs)
	}
}

// TestFunctionalRunVmReflectAllocs fails when the reflect functions do not lower or
// allocate on vm.
func TestFunctionalRunVmReflectAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	runReflectCompile(t, compileState)
	image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
	allocs := testing.AllocsPerRun(3, func() {
		machine.CxIrVirtualMachineResetFon()
		if stop := machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, 0); stop != vm.CxIrRunStopCodeReturn {
			t.Fatalf("stop %d", stop)
		}
	})
	if allocs != 0 {
		t.Errorf("%.0f allocations per run, want 0", allocs)
	}
}
