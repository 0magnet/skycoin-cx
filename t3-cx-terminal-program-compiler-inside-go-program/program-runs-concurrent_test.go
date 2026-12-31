package embedding

import (
	"bytes"
	"fmt"
	"strconv"
	"sync"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// programRunsSource fills its globals and its heap with values made of the
// argument, and reads them again after each round, so a run that shares memory
// with another prints a wrong count.
const programRunsSource = `package main

import "sys/os"
import "sys/string"

type Cell struct {
	name str
	value i32
}

var table [256]i32
var names []str
var cells []Cell
var literal str = "start"

func fill(seed i32) {
	global table, names, cells
	for i := 0; i < 256; i++ {
		table[i] = seed * 1000 + i
	}
	for i := 0; i < 40; i++ {
		names = append(names, sprintf("%d-%d", seed, i))
		var cell Cell
		cell.name = names[len(names) - 1]
		cell.value = table[i]
		cells = append(cells, cell)
	}
}

func check(seed i32) (wrong i32) {
	global table, names, cells
	for i := 0; i < 256; i++ {
		if table[i] != seed * 1000 + i {
			wrong++
		}
	}
	for i := 0; i < len(cells); i++ {
		if !string.CheckBytesEqual(cells[i].name, names[i]) || cells[i].value != seed * 1000 + i % 40 {
			wrong++
		}
	}
}

func main() {
	global os.Args, literal, names, table
	seed := string.ParseDecimalI32(os.Args[0])
	wrong := 0
	for round := 0; round < 20; round++ {
		fill(seed)
		wrong = wrong + check(seed)
	}
	literal = sprintf("%s %d", literal, seed)
	printf("%s: %d names, last %s, %d wrong\n", literal, len(names), names[len(names) - 1], wrong)
	if seed % 4 == 3 {
		table[seed + 1000] = 1
	}
}
`

// programRunsRun runs plan for run and returns its exit code and output.
func programRunsRun(run *ast.CXProgram, plan *programrun.ExecutorRunPlan, seed int, printed *bytes.Buffer) string {
	code := programrun.ExecutorRunPlanRun(run, plan, []string{strconv.Itoa(seed)})
	return fmt.Sprintf("exit %d\n%s", code, printed.String())
}

func TestFunctionalProgramRunsConcurrent(t *testing.T) {
	const runCount = 8
	compiled := CxAstWithPackagesMakeFof()
	compiled.ProgramLibrariesEnabled = LibrariesDefault()
	if errorLines, err := CxSourcesIntoCxAstCompileFon(compiled, LibrariesConstantTableMakeFof(), []ast.CXSourceFilePathText{"main.cx"}, []string{programRunsSource}); err != nil {
		t.Fatal(err, errorLines)
	}
	compiled.CXProgramCompileEndFon()
	before, err := ast.CXProgramSerialize(compiled, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, executor := range []ast.CompileTargetExecutorName{programrun.ExecutorOld, programrun.ExecutorVm} {
		var runs [runCount]*ast.CXProgram
		var plans [runCount]programrun.ExecutorRunPlan
		var printed [runCount]bytes.Buffer
		runsMake := func() {
			for index := range runs {
				printed[index].Reset()
				runs[index] = ast.CXProgramRunMakeFon(compiled)
				runs[index].ProgramHeapSizeInitialBytes = valuetypes.CxMemoryAddress(4096)
				runs[index].ProgramRun.CxIrRunStdoutWriter = &printed[index]
				plans[index] = programrun.ExecutorRunPlanBuild(runs[index], executor)
			}
		}
		var alone, together [runCount]string
		runsMake()
		for index := range runs {
			alone[index] = programRunsRun(runs[index], &plans[index], index, &printed[index])
			want := fmt.Sprintf("start %d: 800 names, last %d-39, 0 wrong\n", index, index)
			if !bytes.Contains([]byte(alone[index]), []byte(want)) {
				t.Errorf("%s: run %d alone gives %q, want %q", executor, index, alone[index], want)
			}
		}
		runsMake()
		var running sync.WaitGroup
		for index := range runs {
			running.Go(func() { together[index] = programRunsRun(runs[index], &plans[index], index, &printed[index]) })
		}
		running.Wait()
		for index := range runs {
			if together[index] != alone[index] {
				t.Errorf("%s: run %d gives %q with the others and %q alone", executor, index, together[index], alone[index])
			}
		}
	}
	after, err := ast.CXProgramSerialize(compiled, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("a run changed the compiled program")
	}
	if compiled.Memory != nil {
		t.Error("the compiled program has the memory of a run")
	}
}
