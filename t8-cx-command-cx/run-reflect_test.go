package cx

import (
	"runtime/debug"
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	core "github.com/skycoin/skycoin-cx/t5-cx-library-core"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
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
		t = reflect.CxValueTypeReadFof(pair)
		total = total + reflect.CxTypeKindReadFof(t) + reflect.CxStructFieldCountReadFof(t) + reflect.CxStructFieldOffsetInBytesFromStructStartReadFof(t, 1)
		total = total + reflect.CxArrayElementCountReadFof(reflect.CxStructFieldTypeReadFof(t, 1))
		total = total + reflect.CxFunctionInputCountReadFof(reflect.CxStructMethodFunctionReadFof(t, 0))
		total = total + reflect.CxStructFieldOrdinalByNameFindFof(t, reflect.CxStructFieldNameGidReadFof(t, 1))
		total = total + reflect.CxStructFieldBytesReadFon(pair, t, 0, buffer)
		total = total + reflect.CxStructFieldBytesWriteFon(pair, t, 0, buffer)
		total = total + reflect.CxStringPoolTextReadFon(reflect.CxTypeNameGidReadFof(t), buffer)
	}
	printf("%d\n", total)
}
`

// runReflectCompile compiles runReflectSource with the reflect library
// enabled.
func runReflectCompile(tb testing.TB) *ast.CXProgram {
	compileRunProgram(tb, runBenchProgram{name: "reflect", source: runReflectSource})
	astbuild.AST.ProgramLibrariesEnabled[opcodetable.LibraryCodeReflect] = true
	core.LibrariesEnabledResolve(astbuild.AST)
	return astbuild.AST
}

// TestFunctionalRunReflectAllocs fails when a reflect function allocates Go memory on
// the old loop. The table is built once before the run (decision D150).
func TestFunctionalRunReflectAllocs(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram()
	discardStdout(t)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		prgrm := runReflectCompile(t)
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
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram()
	runReflectCompile(t)
	image, _, outside := programrun.ExecutorLower(astbuild.AST)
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
