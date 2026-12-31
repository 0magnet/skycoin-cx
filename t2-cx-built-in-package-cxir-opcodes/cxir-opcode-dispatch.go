package cxiropcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxirOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCxir on its operands
// and reports false for any other opcode.
func CxirOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 923:
		OpCxIrRunReadImageGid(prgrm, inputs, outputs)
	case 924:
		OpCxIrImageCreate(prgrm, inputs, outputs)
	case 925:
		OpCxIrImageReadFunctionCount(prgrm, inputs, outputs)
	case 926:
		OpCxIrImageReadMainFunctionIndex(prgrm, inputs, outputs)
	case 927:
		OpCxIrImageReadInitializationFunctionIndex(prgrm, inputs, outputs)
	case 928:
		OpCxIrImageReadStackSizeInBytes(prgrm, inputs, outputs)
	case 929:
		OpCxIrImageReadInitialMemoryStartAddress(prgrm, inputs, outputs)
	case 930:
		OpCxIrImageReadInitialMemoryBytes(prgrm, inputs, outputs)
	case 931:
		OpCxIrImageWriteInitialMemoryBytes(prgrm, inputs, outputs)
	case 932:
		OpCxIrImageEncodeToFileBytes(prgrm, inputs, outputs)
	case 933:
		OpCxIrImageDecodeFromFileBytes(prgrm, inputs, outputs)
	case 934:
		OpCxIrImageExecute(prgrm, inputs, outputs)
	case 935:
		OpCxIrFunctionReadNameGid(prgrm, inputs, outputs)
	case 936:
		OpCxIrFunctionReadFrameSizeInBytes(prgrm, inputs, outputs)
	case 937:
		OpCxIrFunctionReadInputCount(prgrm, inputs, outputs)
	case 938:
		OpCxIrFunctionReadInputSlot(prgrm, inputs, outputs)
	case 939:
		OpCxIrFunctionReadOutputCount(prgrm, inputs, outputs)
	case 940:
		OpCxIrFunctionReadOutputSlot(prgrm, inputs, outputs)
	case 941:
		OpCxIrFunctionReadLocalVariableCount(prgrm, inputs, outputs)
	case 942:
		OpCxIrFunctionReadLocalVariable(prgrm, inputs, outputs)
	case 943:
		OpCxIrImageAppendFunction(prgrm, inputs, outputs)
	case 944:
		OpCxIrFunctionReadInstructionCount(prgrm, inputs, outputs)
	case 945:
		OpCxIrFunctionReadInstruction(prgrm, inputs, outputs)
	case 946:
		OpCxIrFunctionWriteInstruction(prgrm, inputs, outputs)
	case 947:
		OpCxIrFunctionAppendInstruction(prgrm, inputs, outputs)
	case 948:
		OpCxIrOpcodeReadNameGid(prgrm, inputs, outputs)
	case 949:
		OpCxIrOpcodeFindByNameGid(prgrm, inputs, outputs)
	case 950:
		OpCxIrOpcodeCheckNeedsLibraryEnabled(prgrm, inputs, outputs)
	case 951:
		OpCxIrFunctionReadSourceLineAtProgramCounter(prgrm, inputs, outputs)
	case 952:
		OpCxIrImageReadSourceFileNameGid(prgrm, inputs, outputs)
	case 953:
		OpCxIrImageSetMainFunctionIndex(prgrm, inputs, outputs)
	case 954:
		OpCxIrImageReadLocalVariableNameGid(prgrm, inputs, outputs)
	case 955:
		OpCxStringPoolAppendText(prgrm, inputs, outputs)
	case 956:
		OpCxStringPoolReadText(prgrm, inputs, outputs)
	case 957:
		OpCxIrImageRelease(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
