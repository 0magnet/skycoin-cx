package cx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// imageRefusalsValid is an image that CxIrImageCheckFon passes: main calls a second
// function and jumps to its return.
func imageRefusalsValid() ir.CxIrImage {
	return ir.CxIrImage{
		CxIrImageFunctions: []ir.CxIrFunction{
			{CxIrFunctionCode: []ir.CxIrInstruction{
				{CxIrInstructionOpcode: ir.OpcodeCallFrame, CxIrInstructionN: 8},
				{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionA: 0, CxIrInstructionC: 0, CxIrInstructionN: 4, CxIrInstructionMode: ir.CxIrInstructionModeFrameA},
				{CxIrInstructionOpcode: ir.OpcodeCall, CxIrInstructionM: 1},
				{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: 4, CxIrInstructionC: 4, CxIrInstructionN: 4, CxIrInstructionMode: ir.CxIrInstructionModeFrameC},
				{CxIrInstructionOpcode: ir.OpcodeJumpIf, CxIrInstructionA: 0, CxIrInstructionM: 5, CxIrInstructionN: 5, CxIrInstructionMode: ir.CxIrInstructionModeFrameA},
				{CxIrInstructionOpcode: ir.OpcodeReturn},
			}, CxIrFunctionFrameSizeBytes: 8},
			{CxIrFunctionCode: []ir.CxIrInstruction{{CxIrInstructionOpcode: ir.OpcodeReturn}}, CxIrFunctionFrameSizeBytes: 8},
		},
		CxIrImageStackSizeBytes: 64, CxIrImageInitialMemoryStart: 64, CxIrImageInitialMemory: make([]byte, 16),
		CxIrImageEntryMain: 0, CxIrImageEntryInit: ir.CxIrImageFunctionIndexNone,
	}
}

// cx-core-image refuses a file that is no image, is cut short, has a byte
// past its end or comes from another version, and an image broken in each
// way CxIrImageCheckFon finds, with the message of the problem.
func TestIntegrationImageCoreRefusals(t *testing.T) {
	dir := t.TempDir()
	runner := executionRecordImageCore(t, dir)
	path := filepath.Join(dir, "broken.cximage")
	run := func(file []byte) string {
		if err := os.WriteFile(path, file, 0o644); err != nil {
			t.Fatal(err)
		}
		output, err := exec.Command(runner, path).CombinedOutput()
		var exitError *exec.ExitError
		if err != nil && !errors.As(err, &exitError) {
			t.Fatal(err)
		}
		return string(output)
	}
	valid := imageRefusalsValid()
	file := ir.CxIrImageToFileBytesEncodeFof(&valid)
	if output := run(file); strings.Contains(output, "cx-core-image:") {
		t.Fatalf("the valid image is refused: %s", output)
	}
	refused := func(name string, file []byte, message ir.CxIrImageProblemDescriptionText) {
		t.Helper()
		if output := run(file); output != "cx-core-image: "+string(message)+"\n" {
			t.Errorf("%s: %q, want %q", name, output, message)
		}
	}
	refused("other bytes", []byte("not an image"), ir.CxIrImageFileProblemDescriptionTexts[ir.CxIrImageFileProblemMagic])
	for size := 8; size < len(file); size++ {
		refused("cut short", file[:size], ir.CxIrImageFileProblemDescriptionTexts[ir.CxIrImageFileProblemTruncated])
	}
	refused("a byte after the end", append(append([]byte{}, file...), 0), ir.CxIrImageFileProblemDescriptionTexts[ir.CxIrImageFileProblemTruncated])
	other := append([]byte{}, file...)
	other[8+4]++
	refused("another opcode count", other, ir.CxIrImageFileProblemDescriptionTexts[ir.CxIrImageFileProblemVersion])
	for _, broken := range []struct {
		name   string
		mutate func(image *ir.CxIrImage)
		want   ir.CxIrImageCheckProblem
	}{
		{"data inside the stack", func(image *ir.CxIrImage) { image.CxIrImageInitialMemoryStart = 32 }, ir.CxIrImageCheckProblemLayout},
		{"no main", func(image *ir.CxIrImage) { image.CxIrImageEntryMain = 7 }, ir.CxIrImageCheckProblemMainFunction},
		{"main without code", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode = nil }, ir.CxIrImageCheckProblemMainFunction},
		{"lines outside the table", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionLineCount = 1 }, ir.CxIrImageCheckProblemTables},
		{"a frame larger than the stack", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionFrameSizeBytes = 65 }, ir.CxIrImageCheckProblemTables},
		{"a heap opcode without a heap", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[4] = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHeapFirst}
		}, ir.CxIrImageCheckProblemOpcode},
		{"opcode 0", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionOpcode = ir.OpcodeInvalid
		}, ir.CxIrImageCheckProblemOpcode},
		{"an opcode past the last", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionOpcode = ir.OpcodeCount
		}, ir.CxIrImageCheckProblemOpcode},
		{"no return at the end", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[5].CxIrInstructionOpcode = ir.OpcodeZero
		}, ir.CxIrImageCheckProblemEnd},
		{"a jump past the end", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionN = 6 }, ir.CxIrImageCheckProblemJump},
		{"a call without its frame", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[0].CxIrInstructionOpcode = ir.OpcodeZero
		}, ir.CxIrImageCheckProblemCall},
		{"a frame smaller than the callee", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[0].CxIrInstructionN = 4 }, ir.CxIrImageCheckProblemCall},
		{"a jump into the call", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionM = 2 }, ir.CxIrImageCheckProblemCall},
		{"a call of a function without code", func(image *ir.CxIrImage) { image.CxIrImageFunctions[1].CxIrFunctionCode = nil }, ir.CxIrImageCheckProblemCall},
		{"an argument outside the frame of the call", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[1].CxIrInstructionC = 6 }, ir.CxIrImageCheckProblemCall},
		{"a result outside the frame of the call", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[3].CxIrInstructionA = 8 }, ir.CxIrImageCheckProblemCall},
		{"an operand outside the frame", func(image *ir.CxIrImage) { image.CxIrImageFunctions[0].CxIrFunctionCode[3].CxIrInstructionC = 6 }, ir.CxIrImageCheckProblemOperand},
		{"an operand outside the memory", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionMode, image.CxIrImageFunctions[0].CxIrFunctionCode[4].CxIrInstructionA = 0, 80
		}, ir.CxIrImageCheckProblemOperand},
		{"text it does not hold", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[4] = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintText, CxIrInstructionN: 0, CxIrInstructionM: 1}
		}, ir.CxIrImageCheckProblemText},
		{"a library opcode it does not enable", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionCode[2].CxIrInstructionOpcode = ir.OpcodeTerminalArgCount
			image.CxIrImageFunctions[0].CxIrFunctionCode[3].CxIrInstructionA = 0
		}, ir.CxIrImageCheckProblemOperation},
		{"a line naming no file", func(image *ir.CxIrImage) {
			image.CxIrImageFunctions[0].CxIrFunctionLineCount = 1
			image.CxIrImageLines = []ir.CxIrSourceLine{{CxIrSourceLineProgramCounter: 0, CxIrSourceLineFile: 1}}
			image.CxIrImageFileNames = []ir.CxIrImageNameText{"main.cx"}
		}, ir.CxIrImageCheckProblemTables},
	} {
		image := imageRefusalsValid()
		broken.mutate(&image)
		refused(broken.name, ir.CxIrImageToFileBytesEncodeFof(&image), ir.CxIrImageCheckProblemDescriptionTexts[broken.want])
	}
}
