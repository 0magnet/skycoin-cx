package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cxiropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cxir-opcodes"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// runCxirReadSource prints what it reads of its own image: the function
// count, the entries and every instruction and line of add.
const runCxirReadSource = `package main

import "sys/cxir"

func add(a i32, b i32) (c i32) {
	c = a + b
}

func main() {
	var image i64 = cxir.CxIrRunReadImageGid()
	var count i32 = cxir.CxIrImageReadFunctionCount(image)
	var name [3]ui8
	name[0] = 97UB
	name[1] = 100UB
	name[2] = 100UB
	var target i64 = cxir.CxStringPoolAppendText(name, 3)
	var found i32 = -1
	var i i32
	for i = 0; i < count; i++ {
		if cxir.CxIrFunctionReadNameGid(image, i) == target {
			found = i
		}
	}
	printf("functions %d main %d init %d add %d\n", count, cxir.CxIrImageReadMainFunctionIndex(image), cxir.CxIrImageReadInitializationFunctionIndex(image), found)
	var in cxir.CxInstruction
	var line cxir.CxSourceLine
	var status i32
	var pc i32
	for pc = 0; pc < cxir.CxIrFunctionReadInstructionCount(image, found); pc++ {
		status = cxir.CxIrFunctionReadInstruction(image, found, pc, in)
		status = cxir.CxIrFunctionReadSourceLineAtProgramCounter(image, found, pc, line) + status
		printf("%d %d %d %d %d %d %d %d %d %d line %d status %d\n", pc, in.Opcode, in.Mode, in.A, in.B, in.C, in.D, in.N, in.M, in.Aux, line.Number, status)
	}
	printf("sum %d\n", add(2, 3))
}
`

// TestFunctionalRunCxirCurrentMatchesBuiltImage checks what a program reads of its
// running image on vm against the image cx build --target=image writes.
func TestFunctionalRunCxirCurrentMatchesBuiltImage(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	runCxirCompile(t, compileState, runCxirReadSource)
	path := filepath.Join(t.TempDir(), "read.cximage")
	outputFile, err := hostpath.CxBuildOutputFileMakeFof(path)
	if err != nil {
		t.Fatal(err)
	}
	if code := buildImage(compileState, buildOptions{buildOptionsOutput: outputFile, buildOptionsDepthQuiet: true}); code != 0 {
		t.Fatalf("cx build --target=image exits %d", code)
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	built, problem := ir.CxIrImageFromFileBytesDecodeFof(file)
	if problem != ir.CxIrImageFileProblemNone {
		t.Fatal(ir.CxIrImageFileProblemDescriptionTexts[problem])
	}
	store := ir.CxIrImageStoreMakeFof(ir.CxIrImageStoreRoomDefault)
	again := make([]byte, len(file))
	if size := store.CxIrImageStoreImageToFileBytesEncodeFon(nil, store.CxIrImageStoreImageFromFileBytesDecodeFon(file), again); size != int32(len(file)) || string(again) != string(file) {
		t.Errorf("the built image decoded into a store encodes to %d bytes that differ from its %d", size, len(file))
	}
	add := -1
	for i, name := range built.CxIrImageFunctionNames {
		if name == "add" {
			add = i
		}
	}
	want := fmt.Sprintf("functions %d main %d init %d add %d\n", len(built.CxIrImageFunctions), int32(built.CxIrImageEntryMain), int32(built.CxIrImageEntryInit), add)
	for pc, in := range built.CxIrImageFunctions[add].CxIrFunctionCode {
		line, _ := ir.CxIrSourceLineAtProgramCounterReadFof(&built, uint32(add), uint32(pc))
		want += fmt.Sprintf("%d %d %d %d %d %d %d %d %d %d line %d status 0\n", pc, in.CxIrInstructionOpcode, in.CxIrInstructionMode, in.CxIrInstructionA, in.CxIrInstructionB, in.CxIrInstructionC, in.CxIrInstructionD, in.CxIrInstructionN, in.CxIrInstructionM, in.CxIrInstructionAux, line.CxIrSourceLineSourceIndex)
	}
	want += "sum 5\n"

	runCxirCompile(t, compileState, runCxirReadSource)
	image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
	if stop := machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, 0); stop != vm.CxIrRunStopCodeReturn {
		t.Fatalf("stop %d", stop)
	}
	if got := string(machine.CxIrVirtualMachineOutput); got != want {
		t.Errorf("the program reads\n%s\nthe built image holds\n%s", got, want)
	}
	if !strings.Contains(want, "line ") || add < 0 {
		t.Errorf("found no add in the built image")
	}
}

// runCxirSource calls every cxir function in a loop: it reads the running
// image and an image it builds, writes and appends instructions, encodes,
// decodes and runs the image, which prints a line each time.
const runCxirSource = `package main

import "sys/cxir"

func main() {
	var name [4]ui8
	name[0] = 109UB
	name[1] = 97UB
	name[2] = 105UB
	name[3] = 110UB
	var file [1024]ui8
	var data [4]ui8
	data[0] = 42UB
	var in cxir.CxInstruction
	var slot cxir.CxFrameSlot
	var local cxir.CxFrameLocal
	var line cxir.CxSourceLine
	var total i32
	var i i32
	var mainName i64 = cxir.CxStringPoolAppendText(name, 4)
	var current i64 = cxir.CxIrRunReadImageGid()
	var image i64 = cxir.CxIrImageCreate()
	var function i32 = cxir.CxIrImageAppendFunction(image, mainName, 0)
	var spare i32 = cxir.CxIrImageAppendFunction(image, mainName, 0)
	total = cxir.CxIrImageSetMainFunctionIndex(image, function) + cxir.CxIrImageWriteInitialMemoryBytes(image, 0, data)
	in.Opcode = i32.ui16(cxir.CxIrOpcodeFindByNameGid(cxir.CxStringPoolAppendText([8]ui8{73UB, 51UB, 50UB, 80UB, 114UB, 105UB, 110UB, 116UB}, 8)))
	in.A = i32.ui32(cxir.CxIrImageReadInitialMemoryStartAddress(image))
	total = total + cxir.CxIrFunctionAppendInstruction(image, function, in)
	in.Opcode = 1UH
	in.A = 0U
	total = total + cxir.CxIrFunctionAppendInstruction(image, function, in)
	for i = 0; i < 100; i++ {
		total = total + cxir.CxIrImageReadFunctionCount(current) + cxir.CxIrImageReadMainFunctionIndex(current) + cxir.CxIrImageReadInitializationFunctionIndex(current)
		total = total + cxir.CxIrImageReadStackSizeInBytes(image) + cxir.CxIrImageReadInitialMemoryStartAddress(current) + cxir.CxIrImageReadInitialMemoryBytes(image, 0, data)
		total = total + cxir.CxIrImageWriteInitialMemoryBytes(image, 0, data)
		total = total + cxir.CxIrFunctionReadFrameSizeInBytes(current, 0) + cxir.CxIrFunctionReadInputCount(current, 0) + cxir.CxIrFunctionReadOutputCount(current, 0) + cxir.CxIrFunctionReadLocalVariableCount(current, 0)
		total = total + cxir.CxIrFunctionReadInputSlot(current, 0, 0, slot) + cxir.CxIrFunctionReadOutputSlot(current, 0, 0, slot) + cxir.CxIrFunctionReadLocalVariable(current, 0, 0, local)
		total = total + cxir.CxIrFunctionReadInstructionCount(current, 0) + cxir.CxIrFunctionReadInstruction(image, function, 1, in)
		total = total + cxir.CxIrFunctionWriteInstruction(image, function, 1, in) + cxir.CxIrFunctionAppendInstruction(image, spare, in)
		total = total + cxir.CxIrImageAppendFunction(image, mainName, 8) + cxir.CxIrFunctionReadSourceLineAtProgramCounter(current, 0, 0, line)
		if cxir.CxIrFunctionReadNameGid(current, 0) == cxir.CxIrImageReadSourceFileNameGid(current, 0) || cxir.CxIrImageReadLocalVariableNameGid(current, 0) == 0L || cxir.CxIrOpcodeCheckNeedsLibraryEnabled(1) {
			total = total + 1
		}
		total = total + cxir.CxStringPoolReadText(mainName, name) + cxir.CxIrOpcodeFindByNameGid(mainName)
		total = total + cxir.CxIrImageEncodeToFileBytes(image, file)
		if cxir.CxIrImageDecodeFromFileBytes(file, 320) == 0L {
			total = total + 1
		}
		total = total + cxir.CxIrImageExecute(image)
	}
	printf("%d\n", total)
}
`

// runCxirCompile compiles source with the cxir library enabled.
func runCxirCompile(tb testing.TB, compileState *astbuild.CxCompileState, source string) *ast.CXProgram {
	compileRunProgram(tb, compileState, runBenchProgram{name: "cxir", source: source})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeCxir] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	return compileState.CxCompileStateAst
}

// TestFunctionalRunCxirAllocs fails when a cxir function, a run of an image among
// them, allocates Go memory on the old loop. The store, its room and the
// machine of a run are made before the run (D153).
func TestFunctionalRunCxirAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		prgrm := runCxirCompile(t, compileState, runCxirSource)
		image, _, outside := programrun.ExecutorLower(prgrm)
		if outside != "" {
			t.Fatalf("does not lower: %s", outside)
		}
		interpreter.RunPrepare(prgrm)
		compiled = append(compiled, prgrm)
		cxiropcodes.LibraryPrepare(prgrm, &image, &prgrm.ProgramOperationsEnabled)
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

// TestFunctionalRunVmCxirAllocs fails when the cxir functions do not lower or
// allocate on vm, the run of an image included.
func TestFunctionalRunVmCxirAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	runCxirCompile(t, compileState, runCxirSource)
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
	if lines := strings.Count(string(machine.CxIrVirtualMachineOutput), "42\n"); lines != 100 {
		t.Errorf("the image printed %d times in the last run, want 100", lines)
	}
}
