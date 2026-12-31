package cx

import (
	"os"
	"testing"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
)

// gcBenchPrograms are the GC tests BenchmarkRunGC runs as make test does, with
// -heap-initial 0, so nearly every allocation collects.
var gcBenchPrograms = []string{
	"test-escape-gc.cx",
	"test-gc-array-pointer.cx",
	"test-gc-array-field.cx",
	"test-gc-slice-struct.cx",
	"test-gc-nested.cx",
}

// BenchmarkRunGC times execute.RunCompiled on gcBenchPrograms with an
// initial heap of 0 bytes. The compile and RunPrepare, which allocates the
// heap and the collector scratch for the heap cap, are not timed.
func BenchmarkRunGC(b *testing.B) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	initHeap := opcodetable.HeapSizeInit
	opcodetable.HeapSizeInit = 0
	defer func() { opcodetable.HeapSizeInit = initHeap }()
	for _, programPath := range gcBenchPrograms {
		source, err := os.ReadFile(testsProgramPathText(programPath))
		if err != nil {
			b.Fatal(err)
		}
		p := runBenchProgram{name: programPath, source: string(source)}
		b.Run(programPath, func(b *testing.B) {
			discardStdout(b)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				ast.ProgramMemoryRelease(compileState.CxCompileStateAst)
				compileRunProgram(b, compileState, p)
				interpreter.RunPrepare(compileState.CxCompileStateAst)
				b.StartTimer()
				if err := interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
