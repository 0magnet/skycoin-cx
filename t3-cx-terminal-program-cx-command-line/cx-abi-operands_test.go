package cx

import (
	"os"
	"path/filepath"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// hostAbiOperandsProgram takes the inputs of commands from array elements, fields
// and pointers and gives the outputs to them. The last commands write an index
// that another output uses, and one variable three times.
const hostAbiOperandsProgram = `package main

import "sys/cx_host_abi"

type Pair struct {
	first i64
	last  i64
}

var globalPair Pair

func main() {
	global globalPair
	var numbers [4]i64
	var pairs [3]Pair
	var pointer *i64
	var sum i64
	var product i64
	var error i64
	var i i64
	var k i32 = 1

	numbers[1] = 5L
	pairs[2].last = 7L
	sum, product, error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(numbers[k], pairs[k + 1].last)
	printf("%d %d %d\n", sum, product, error)
	pointer = &numbers[1]
	sum, product, error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(*pointer, 11L)
	printf("%d %d %d\n", sum, product, error)
	globalPair.last, numbers[k], error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(20L, 2L)
	printf("%d %d %d\n", globalPair.last, numbers[1], error)
	*pointer, pairs[0].first, numbers[2] = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(numbers[1], numbers[1])
	printf("%d %d %d\n", numbers[1], pairs[0].first, numbers[2])

	i = 2L
	i, numbers[i], error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(1L, 6L)
	printf("%d %d %d\n", i, numbers[2], numbers[3])
	i = 3L
	numbers[i], i, error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(4L, 5L)
	printf("%d %d %d\n", i, numbers[2], numbers[3])
	numbers[k], numbers[1], sum = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(4L, 5L)
	printf("%d\n", numbers[1])
	sum, sum, sum = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(4L, 5L)
	printf("%d\n", sum)
	numbers[k + 9], sum, error = cx_host_abi.command_struct_test_calculate_i64_sum_and_product(4L, 5L)
}
`

// Both loops read every kind of operand of a command and write its outputs in
// order, each to the address it had before the command.
func TestIntegrationHostAbiOperands(t *testing.T) {
	const want = "12 35 0\n16 55 0\n22 40 0\n80 1600 0\n7 6 0\n20 6 9\n20\n0\n"
	path := filepath.Join(t.TempDir(), "operands.cx")
	if err := os.WriteFile(path, []byte(hostAbiOperandsProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, executor := range []string{"old", "vm"} {
		out, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=cx-host-abi", "--executor="+executor)
		if len(out) < len(want) || out[:len(want)] != want || code != valuetypes.CXRuntimeSliceIndexOutOfRange {
			t.Errorf("%s: exit %d, output %q, want %q and an index out of range", executor, code, out, want)
		}
	}
}

// hostAbiOperandsImage is an image that CxIrImageCheckFon passes: main runs one
// command-struct-test_calculate-i64-sum-and-product on its frame.
func hostAbiOperandsImage() ir.CxIrImage {
	image := ir.CxIrImage{
		CxIrImageFunctions: []ir.CxIrFunction{{CxIrFunctionCode: []ir.CxIrInstruction{
			{CxIrInstructionOpcode: ir.OpcodeHostAbiCommandStructTestCalculateI64SumAndProduct, CxIrInstructionN: 5},
			{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionA: 0, CxIrInstructionC: cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64LeftOperandOffset, CxIrInstructionN: 8, CxIrInstructionMode: ir.CxIrInstructionModeFrameA},
			{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionA: 8, CxIrInstructionC: cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64RightOperandOffset, CxIrInstructionN: 8, CxIrInstructionMode: ir.CxIrInstructionModeFrameA},
			{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductOutputI64SumOffset, CxIrInstructionC: 16, CxIrInstructionN: 8, CxIrInstructionMode: ir.CxIrInstructionModeFrameC},
			{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductOutputI64ProductOffset, CxIrInstructionC: 24, CxIrInstructionN: 8, CxIrInstructionMode: ir.CxIrInstructionModeFrameC},
			{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: cxabi.CxAbiCommandStructHeaderOutputErrorCodeOffset, CxIrInstructionC: 32, CxIrInstructionN: 8, CxIrInstructionMode: ir.CxIrInstructionModeFrameC},
			{CxIrInstructionOpcode: ir.OpcodeJump, CxIrInstructionM: 7},
			{CxIrInstructionOpcode: ir.OpcodeReturn},
		}, CxIrFunctionFrameSizeBytes: 40}},
		CxIrImageStackSizeBytes: 64, CxIrImageInitialMemoryStart: 64, CxIrImageInitialMemory: make([]byte, 16),
		CxIrImageEntryMain: 0, CxIrImageEntryInit: ir.CxIrImageFunctionIndexNone,
	}
	image.CxIrImageOperationsEnabled.OpcodeSetAdd(ir.OpcodeLibraryOperation(ir.OpcodeHostAbiCommandStructTestCalculateI64SumAndProduct))
	return image
}

// CxIrImageCheckFon refuses a command whose operands leave its struct, its function or
// the frame, miss an input, or can be entered by a jump.
func TestFunctionalHostAbiOperandsImageCheck(t *testing.T) {
	for _, broken := range []struct {
		name   string
		mutate func(image *ir.CxIrImage, code []ir.CxIrInstruction)
		want   ir.CxIrImageCheckProblem
	}{
		{"valid", func(*ir.CxIrImage, []ir.CxIrInstruction) {}, ir.CxIrImageCheckProblemNone},
		{"fewer outputs", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[0].CxIrInstructionN, code[4], code[5] = 3, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeReturn}, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeReturn}
		}, ir.CxIrImageCheckProblemNone},
		{"not enabled", func(image *ir.CxIrImage, _ []ir.CxIrInstruction) {
			image.CxIrImageOperationsEnabled = ir.CxIrImage{}.CxIrImageOperationsEnabled
		}, ir.CxIrImageCheckProblemOperation},
		{"operands past the function", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[0].CxIrInstructionN = 8 }, ir.CxIrImageCheckProblemCall},
		{"a count that wraps", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[0].CxIrInstructionN = 1<<32 - 1 }, ir.CxIrImageCheckProblemCall},
		{"no operands", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[0].CxIrInstructionN = 0 }, ir.CxIrImageCheckProblemCall},
		{"an input missing", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[2] = code[3] }, ir.CxIrImageCheckProblemCall},
		{"an input twice", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[2] = code[1] }, ir.CxIrImageCheckProblemCall},
		{"an input too many", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[3] = code[2] }, ir.CxIrImageCheckProblemCall},
		{"an input of 4 bytes", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[1].CxIrInstructionN = 4 }, ir.CxIrImageCheckProblemCall},
		{"an output past the struct", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[3].CxIrInstructionA = 48 }, ir.CxIrImageCheckProblemCall},
		{"an output inside a field", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[3].CxIrInstructionA = 36 }, ir.CxIrImageCheckProblemCall},
		{"an input as an output", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[3].CxIrInstructionA = 16 }, ir.CxIrImageCheckProblemCall},
		{"the length as an output", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[3].CxIrInstructionA = 0 }, ir.CxIrImageCheckProblemCall},
		{"an input outside the frame", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[1].CxIrInstructionA = 40 }, ir.CxIrImageCheckProblemOperand},
		{"an output outside the frame", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[5].CxIrInstructionC = 40 }, ir.CxIrImageCheckProblemOperand},
		{"an output outside the memory", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[5].CxIrInstructionC, code[5].CxIrInstructionMode = 1<<32-8, 0
		}, ir.CxIrImageCheckProblemOperand},
		{"a jump to an operand", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) { code[6].CxIrInstructionM = 3 }, ir.CxIrImageCheckProblemCall},
		{"an operand without a command", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[0] = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeZero}
		}, ir.CxIrImageCheckProblemCall},
		{"a rand opcode", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[0] = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHostAbiRandomNumberGenerateI64, CxIrInstructionM: uint32(valuetypes.CxTypeCodeUi64)}
		}, ir.CxIrImageCheckProblemOperation},
		{"a command with the type of a rand opcode", func(_ *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[0].CxIrInstructionM = uint32(valuetypes.CxTypeCodeUi64)
		}, ir.CxIrImageCheckProblemCall},
		{"a command with bytes without its block", func(image *ir.CxIrImage, code []ir.CxIrInstruction) {
			code[0].CxIrInstructionOpcode = ir.OpcodeHostAbiStringCreate
			image.CxIrImageOperationsEnabled.OpcodeSetAdd(ir.OpcodeLibraryOperation(ir.OpcodeHostAbiStringCreate))
		}, ir.CxIrImageCheckProblemCall},
	} {
		image := hostAbiOperandsImage()
		broken.mutate(&image, image.CxIrImageFunctions[0].CxIrFunctionCode)
		if problem := ir.CxIrImageCheckFon(&image, make([]uint64, ir.CxIrImageCheckLabelWordCountComputeFof(&image))); problem != broken.want {
			t.Errorf("%s: %q, want %q", broken.name, ir.CxIrImageCheckProblemDescriptionTexts[problem], ir.CxIrImageCheckProblemDescriptionTexts[broken.want])
		}
	}
}
