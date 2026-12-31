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

// runSerializeSource encodes and decodes a struct with a nested struct, an
// array and a str field in a loop, and reads its encoded size.
const runSerializeSource = `package main

import "sys/reflect"
import "sys/serialize"

type Inner struct {
	flag  bool
	small i16
}

type Outer struct {
	id    i32
	inner Inner
	pair  [2]i64
	name  str
}

func main() {
	var value Outer
	var back Outer
	var buffer [64]ui8
	var t i64
	var total i32
	var i i32
	value.name = "outer"
	t = reflect.CxValueReadType(value)
	for i = 0; i < 100; i++ {
		value.id = i
		total = total + serialize.CxTypeComputeEncodedSizeInBytes(t)
		total = total + serialize.CxValueEncodeToBytes(value, t, buffer)
		total = total + serialize.CxValueDecodeFromBytes(buffer, back, t)
	}
	printf("%d %d\n", total, back.id)
}
`

// runSerializeSliceSource encodes and decodes a slice in a loop, which only
// the old loop runs.
const runSerializeSliceSource = `package main

import "sys/reflect"
import "sys/serialize"

func main() {
	var numbers []i32
	var room []i32
	var buffer [64]ui8
	var t i64
	var total i32
	var i i32
	numbers = append(numbers, 1)
	numbers = append(numbers, 2)
	room = resize(room, 2)
	t = reflect.CxValueReadType(numbers)
	for i = 0; i < 100; i++ {
		total = total + serialize.CxValueEncodeToBytes(numbers, t, buffer)
		total = total + serialize.CxValueDecodeFromBytes(buffer, room, t)
	}
	printf("%d\n", total)
}
`

// runSerializeCompile compiles source with the reflect and serialize
// libraries enabled.
func runSerializeCompile(tb testing.TB, compileState *astbuild.CxCompileState, source string) *ast.CXProgram {
	compileRunProgram(tb, compileState, runBenchProgram{name: "serialize", source: source})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeReflect] = true
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeSerialize] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	return compileState.CxCompileStateAst
}

// TestFunctionalRunSerializeAllocs fails when a serialize function allocates Go
// memory on the old loop. The type table is built once before the run
// (decision D150).
func TestFunctionalRunSerializeAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	for _, source := range []string{runSerializeSource, runSerializeSliceSource} {
		runSerializeAllocsCheck(t, compileState, source)
	}
}

func runSerializeAllocsCheck(t *testing.T, compileState *astbuild.CxCompileState, source string) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		prgrm := runSerializeCompile(t, compileState, source)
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

// TestFunctionalRunVmSerializeAllocs fails when the serialize functions do not lower
// or allocate on vm.
func TestFunctionalRunVmSerializeAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	runSerializeCompile(t, compileState, runSerializeSource)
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
