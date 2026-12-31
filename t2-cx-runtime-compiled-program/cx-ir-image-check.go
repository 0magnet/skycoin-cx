package ir

import (
	"math"
)

// CxIrImageCheckProblemDescriptionTexts describes each problem. Read only.
var CxIrImageCheckProblemDescriptionTexts = [CxIrImageCheckProblemCount]CxIrImageProblemDescriptionText{
	CxIrImageCheckProblemNone:            "",
	CxIrImageCheckProblemLayout:          "the stack, data and scratch of the image do not fit its memory",
	CxIrImageCheckProblemMainFunction:    "an entry of the image is no function with code",
	CxIrImageCheckProblemTables:          "a function of the image has lines, variables or a frame outside the image",
	CxIrImageCheckProblemOpcode:          "the image has an invalid opcode",
	CxIrImageCheckProblemEnd:             "a function of the image does not end with a return or a jump",
	CxIrImageCheckProblemJump:            "the image jumps outside a function",
	CxIrImageCheckProblemCall:            "the image calls outside a prepared frame",
	CxIrImageCheckProblemOperand:         "the image has an operand outside its memory or frame",
	CxIrImageCheckProblemText:            "the image prints text it does not hold",
	CxIrImageCheckProblemOperation:       "the image uses a library operation it does not enable",
	CxIrImageCheckProblemFunctionTooLong: "a function of the image is too long",
}

// CxIrImageCheckTailSizeBytes is the memory a machine keeps after the scratch. A
// library opcode reads and writes at most this many bytes of its block at
// sp, and a scalar operand at the end of a frame or of the memory at most 8.
const CxIrImageCheckTailSizeBytes = 128

// imageCheckScalarSizeBytes is the widest scalar an operand of a scalar opcode
// reads or writes.
const imageCheckScalarSizeBytes = 8

// CxIrImageCheckLabelWordCountComputeFof returns the uint64 words of labels CxIrImageCheckFon needs
// for the longest function of image.
func CxIrImageCheckLabelWordCountComputeFof(image *CxIrImage) int {
	longest := 0
	for i := range image.CxIrImageFunctions {
		longest = max(longest, len(image.CxIrImageFunctions[i].CxIrFunctionCode))
	}
	return (longest + 63) / 64
}

// CxIrImageCheckFon is the loader check of an image that did not come from the
// compiler, run once before the run (decision D153). It checks what vm
// trusts: the layout, the entries and tables, every opcode, jump, call and
// operand, the text a print reads and the library opcodes against
// CxIrImageOperationsEnabled. An image that passes cannot make vm index outside
// its memory, code or tables. labels is scratch of CxIrImageCheckLabelWordCountComputeFof
// words, so the check allocates nothing.
func CxIrImageCheckFon(image *CxIrImage, labels []uint64) CxIrImageCheckProblem {
	memory := uint64(image.CxIrImageInitialMemoryStart) + uint64(len(image.CxIrImageInitialMemory)) + uint64(image.CxIrImageHeapSizeBytes) + uint64(len(image.CxIrImageTypeTable)) + uint64(image.CxIrImageScratchSizeBytes)
	if image.CxIrImageInitialMemoryStart < image.CxIrImageStackSizeBytes || memory+CxIrImageCheckTailSizeBytes > math.MaxUint32 {
		return CxIrImageCheckProblemLayout
	}
	if !imageCheckEntry(image, image.CxIrImageEntryMain) || (image.CxIrImageEntryInit != CxIrImageFunctionIndexNone && !imageCheckEntry(image, image.CxIrImageEntryInit)) {
		return CxIrImageCheckProblemMainFunction
	}
	for function := range image.CxIrImageFunctions {
		if problem := imageCheckFunction(image, uint32(function), memory, labels); problem != CxIrImageCheckProblemNone {
			return problem
		}
	}
	return CxIrImageCheckProblemNone
}

// CxIrImageNamesCheckFof checks that the lines and variables of image name files
// and variables of its name tables, which a runner reads to print an error.
// CxIrImageCheckFon leaves them out, as a run reads no name.
func CxIrImageNamesCheckFof(image *CxIrImage) CxIrImageCheckProblem {
	for _, line := range image.CxIrImageLines {
		if uint64(line.CxIrSourceLineFile) >= uint64(len(image.CxIrImageFileNames)) {
			return CxIrImageCheckProblemTables
		}
	}
	for _, local := range image.CxIrImageLocalVariables {
		if uint64(local.CxIrLocalVariableName) >= uint64(len(image.CxIrImageLocalVariableNames)) || uint64(local.CxIrLocalVariableTypeName) >= uint64(len(image.CxIrImageLocalVariableNames)) {
			return CxIrImageCheckProblemTables
		}
	}
	return CxIrImageCheckProblemNone
}

// imageCheckEntry reports whether entry is a function with code.
func imageCheckEntry(image *CxIrImage, entry uint32) bool {
	return uint64(entry) < uint64(len(image.CxIrImageFunctions)) && len(image.CxIrImageFunctions[entry].CxIrFunctionCode) > 0
}

// imageCheckFunction checks one function, see CxIrImageCheckFon.
func imageCheckFunction(image *CxIrImage, function uint32, memory uint64, labels []uint64) CxIrImageCheckProblem {
	fn := &image.CxIrImageFunctions[function]
	if uint64(fn.CxIrFunctionLineFirst)+uint64(fn.CxIrFunctionLineCount) > uint64(len(image.CxIrImageLines)) ||
		uint64(fn.CxIrFunctionLocalVariableFirst)+uint64(fn.CxIrFunctionLocalVariableCount) > uint64(len(image.CxIrImageLocalVariables)) || fn.CxIrFunctionFrameSizeBytes > image.CxIrImageStackSizeBytes {
		return CxIrImageCheckProblemTables
	}
	code := fn.CxIrFunctionCode
	if len(code) == 0 {
		return CxIrImageCheckProblemNone
	}
	words := (len(code) + 63) / 64
	if words > len(labels) {
		return CxIrImageCheckProblemFunctionTooLong
	}
	clear(labels[:words])
	count := uint32(len(code))
	for pc := range code {
		in := &code[pc]
		switch in.CxIrInstructionOpcode {
		case OpcodeJump:
			if in.CxIrInstructionM >= count {
				return CxIrImageCheckProblemJump
			}
			labels[in.CxIrInstructionM/64] |= 1 << (in.CxIrInstructionM % 64)
		case OpcodeJumpIf:
			if in.CxIrInstructionM >= count || in.CxIrInstructionN >= count {
				return CxIrImageCheckProblemJump
			}
			labels[in.CxIrInstructionM/64] |= 1 << (in.CxIrInstructionM % 64)
			labels[in.CxIrInstructionN/64] |= 1 << (in.CxIrInstructionN % 64)
		}
	}
	if last := code[len(code)-1].CxIrInstructionOpcode; last != OpcodeReturn && last != OpcodeJump {
		return CxIrImageCheckProblemEnd
	}
	operands := imageCheckOperands{memory: memory, frame: uint64(fn.CxIrFunctionFrameSizeBytes)}
	// pending is the frame of the call being prepared and returned the frame
	// of the call that returned last, -1 when there is none. A jump target
	// starts a block, which knows neither.
	pending, returned := int64(-1), int64(-1)
	// commandEnd is one past the operands of the last host ABI command, which no
	// jump may enter.
	commandEnd := 0
	for pc := range code {
		if labels[pc/64]&(1<<(pc%64)) != 0 {
			if pc < commandEnd {
				return CxIrImageCheckProblemCall
			}
			pending, returned = -1, -1
		}
		in := &code[pc]
		op := in.CxIrInstructionOpcode
		switch {
		case pc < commandEnd:
			// imageCheckHostAbiOperands checked it with its command.
		case op == OpcodeInvalid || op >= OpcodeCount || op == OpcodeOldLoopOperatorRun || op == OpcodeFunctionValueCall:
			// An image file has no program whose old loop could run the operator,
			// and its function values are not checked (skycoin-cx#895).
			return CxIrImageCheckProblemOpcode
		case OpcodeHeap(op) && image.CxIrImageHeapSizeBytes == 0:
			// An image file holds no heap, see docs/IR.md "Heap".
			return CxIrImageCheckProblemOpcode
		case op == OpcodeCallFrame:
			pending = int64(in.CxIrInstructionN)
		case op == OpcodeCallArg:
			if pending < 0 || uint64(in.CxIrInstructionC)+uint64(in.CxIrInstructionN) > uint64(pending) {
				return CxIrImageCheckProblemCall
			}
		case op == OpcodeCall:
			if !imageCheckEntry(image, in.CxIrInstructionM) || pending < int64(image.CxIrImageFunctions[in.CxIrInstructionM].CxIrFunctionFrameSizeBytes) {
				return CxIrImageCheckProblemCall
			}
			pending, returned = -1, pending
		case op == OpcodeCallResult:
			if returned < 0 || uint64(in.CxIrInstructionA)+uint64(in.CxIrInstructionN) > uint64(returned) {
				return CxIrImageCheckProblemCall
			}
		case OpcodeHostAbi(op) && !OpcodeCxAbiCommandStructTypeCodeFindFof(op).CxAbiCommandStructTypeCodeVariableSizeCheckFof():
			if !image.CxIrImageOperationsEnabled.OpcodeSetContains(OpcodeLibraryOperation(op)) {
				return CxIrImageCheckProblemOperation
			}
			if in.CxIrInstructionM != 0 || uint64(pc)+1+uint64(in.CxIrInstructionN) > uint64(count) || !imageCheckHostAbiOperands(op, code[pc+1:pc+1+int(in.CxIrInstructionN)]) {
				return CxIrImageCheckProblemCall
			}
			commandEnd = pc + 1 + int(in.CxIrInstructionN)
		case OpcodeLibrary(op):
			if pending < 0 {
				return CxIrImageCheckProblemCall
			}
			if !image.CxIrImageOperationsEnabled.OpcodeSetContains(OpcodeLibraryOperation(op)) {
				return CxIrImageCheckProblemOperation
			}
			pending, returned = -1, pending
		case op == OpcodePrintText, op == OpcodeFormatText, op == OpcodePrintPlan, op == OpcodeFormatPlan:
			if uint64(in.CxIrInstructionN)+uint64(in.CxIrInstructionM) > uint64(len(image.CxIrImageText)) {
				return CxIrImageCheckProblemText
			}
		}
		if !operands.instrValid(in) {
			return CxIrImageCheckProblemOperand
		}
	}
	return CxIrImageCheckProblemNone
}
