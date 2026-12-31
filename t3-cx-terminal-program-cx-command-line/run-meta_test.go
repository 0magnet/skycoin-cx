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

// runMetaSource calls every meta function in a loop, a struct with a field
// and a method, an array, a slice and a pointer, a function signature and a
// package, and encodes a value of the new struct.
const runMetaSource = `package main

import "sys/meta"
import "sys/reflect"
import "sys/serialize"

func main() {
	var number i32
	var name [4]ui8
	var buffer [16]ui8
	var t i64
	var s i64
	var f i64
	var p i64
	var n i64
	var total i32
	var i i32
	name[0] = 97UB
	name[1] = 98UB
	t = reflect.CxValueReadType(number)
	for i = 0; i < 100; i++ {
		n = meta.CxStringPoolAppendText(name, 2)
		f = meta.CxFunctionDefinitionStart(n)
		total = total + meta.CxFunctionDefinitionAppendInput(f, n, t) + meta.CxFunctionDefinitionAppendOutput(f, 0L, meta.CxArrayTypeCreate(t, 2))
		total = total + meta.CxFunctionDefinitionFinish(f)
		s = meta.CxStructDefinitionStart(n)
		total = total + meta.CxStructDefinitionAppendField(s, n, t) + meta.CxStructDefinitionAppendMethod(s, n, f)
		total = total + meta.CxStructDefinitionFinish(s)
		if meta.CxPointerTypeCreate(meta.CxSliceTypeCreate(s)) == 0L {
			total = total - 1
		}
		total = total + serialize.CxValueEncodeToBytes(number, s, buffer)
		p = meta.CxPackageDefinitionStart(n)
		total = total + meta.CxPackageDefinitionFinish(p)
	}
	printf("%d\n", total)
}
`

// runMetaCompile compiles source with the reflect, serialize and meta
// libraries enabled.
func runMetaCompile(tb testing.TB, compileState *astbuild.CxCompileState, source string) *ast.CXProgram {
	compileRunProgram(tb, compileState, runBenchProgram{name: "meta", source: source})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeReflect] = true
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeSerialize] = true
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeMeta] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	return compileState.CxCompileStateAst
}

// TestFunctionalRunMetaAllocs fails when a meta function allocates Go memory on the
// old loop. The table and its room are built once before the run (D151).
func TestFunctionalRunMetaAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		prgrm := runMetaCompile(t, compileState, runMetaSource)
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

// TestFunctionalRunVmMetaAllocs fails when the meta functions do not lower or
// allocate on vm.
func TestFunctionalRunVmMetaAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	runMetaCompile(t, compileState, runMetaSource)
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
