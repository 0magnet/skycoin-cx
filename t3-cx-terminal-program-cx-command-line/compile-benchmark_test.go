package cx

import (
	"os"
	"path/filepath"
	"testing"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// compileBenchmarkPrograms are the CX programs BenchmarkCompile parses,
// chosen to cover small examples and the larger language tests.
var compileBenchmarkPrograms = []string{
	"examples/hello-world.cx",
	"examples/bubble-sort.cx",
	"examples/fibonacci-recursive.cx",
	"test-array.cx",
	"test-slices.cx",
	"test-gc.cx",
	"examples/testing-pointers-to-arrays-of-structs.cx",
}

// compileBenchmarkObjectCount is the number of IR objects in the arenas and
// managers of the program, reported per compile so object model changes show
// up.
func compileBenchmarkObjectCount(compileState *astbuild.CxCompileState) int {
	program := compileState.CxCompileStateAst
	count := len(program.CXPackages) + len(program.CXStructs) + len(program.CXAtomicOps)
	for _, managerLen := range program.CxIrState.CxIrStateMngLens() {
		if managerLen.ObjectTypeName != "CXArgumentDebug" {
			count += managerLen.LiveCount
		}
	}
	return count
}

// BenchmarkCompile measures the compiler alone, parse passes one and two
// plus the *init function, with no run. Opcodes are registered once, as cx
// does, and the fresh program each compile starts from is not timed.
// It is the baseline for the object model migration, see docs/ObjectModel.md.
func BenchmarkCompile(b *testing.B) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	for _, programPath := range compileBenchmarkPrograms {
		source, err := os.ReadFile(testsProgramPathText(programPath))
		if err != nil {
			b.Fatal(err)
		}
		b.Run(filepath.Base(programPath), func(b *testing.B) {
			initProgram(compileState)
			b.ReportAllocs()
			b.ResetTimer()
			objectCount := 0
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
				// Also state.CXProgramMng.CXProgramRemove(gid), phase 4 #371. Site S0054 S0055.
				compileState.CxCompileStateAst = registry.CxAstWithoutPackagesMakeFof()
				registry.PackagesRegister(compileState.CxCompileStateAst)
				b.StartTimer()
				if err := parsing.SourceStringsParse(compileState, []string{string(source)}, []ast.CXSourceFilePathText{ast.CXSourceFilePathText(programPath)}); err != nil {
					b.Fatalf("%s: %v", programPath, err)
				}
				if err := parsing.SysInitFunctionAdd(compileState); err != nil {
					b.Fatalf("%s: %v", programPath, err)
				}
				b.StopTimer()
				objectCount = compileBenchmarkObjectCount(compileState)
				b.StartTimer()
			}
			b.ReportMetric(float64(objectCount), "irobjects/op")
		})
	}
}
