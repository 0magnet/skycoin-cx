package cxiropcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CxirOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupCxir on its operands
// and reports false for any other opcode.
func CxirOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 923:
		OpCxIrImageRunningReadFof(prgrm, inputs, outputs)
	case 924:
		OpCxIrImageCreateFon(prgrm, inputs, outputs)
	case 925:
		OpCxIrImageFunctionCountReadFof(prgrm, inputs, outputs)
	case 926:
		OpCxIrImageMainFunctionIndexReadFof(prgrm, inputs, outputs)
	case 927:
		OpCxIrImageInitializationFunctionIndexReadFof(prgrm, inputs, outputs)
	case 928:
		OpCxIrImageStackSizeInBytesReadFof(prgrm, inputs, outputs)
	case 929:
		OpCxIrImageInitialMemoryStartAddressReadFof(prgrm, inputs, outputs)
	case 930:
		OpCxIrImageInitialMemoryBytesReadFon(prgrm, inputs, outputs)
	case 931:
		OpCxIrImageInitialMemoryBytesWriteFon(prgrm, inputs, outputs)
	case 932:
		OpCxIrImageToFileBytesEncodeFon(prgrm, inputs, outputs)
	case 933:
		OpCxIrImageFromFileBytesDecodeFon(prgrm, inputs, outputs)
	case 934:
		OpCxIrImageExecuteFon(prgrm, inputs, outputs)
	case 935:
		OpCxIrFunctionNameGidReadFof(prgrm, inputs, outputs)
	case 936:
		OpCxIrFunctionFrameSizeInBytesReadFof(prgrm, inputs, outputs)
	case 937:
		OpCxIrFunctionInputCountReadFof(prgrm, inputs, outputs)
	case 938:
		OpCxIrFunctionInputSlotReadFon(prgrm, inputs, outputs)
	case 939:
		OpCxIrFunctionOutputCountReadFof(prgrm, inputs, outputs)
	case 940:
		OpCxIrFunctionOutputSlotReadFon(prgrm, inputs, outputs)
	case 941:
		OpCxIrFunctionLocalVariableCountReadFof(prgrm, inputs, outputs)
	case 942:
		OpCxIrFunctionLocalVariableReadFon(prgrm, inputs, outputs)
	case 943:
		OpCxIrFunctionAppendFon(prgrm, inputs, outputs)
	case 944:
		OpCxIrFunctionInstructionCountReadFof(prgrm, inputs, outputs)
	case 945:
		OpCxIrFunctionInstructionReadFon(prgrm, inputs, outputs)
	case 946:
		OpCxIrFunctionInstructionWriteFon(prgrm, inputs, outputs)
	case 947:
		OpCxIrFunctionInstructionAppendFon(prgrm, inputs, outputs)
	case 948:
		OpCxIrOpcodeNameGidReadFof(prgrm, inputs, outputs)
	case 949:
		OpCxIrOpcodeByNameFindFof(prgrm, inputs, outputs)
	case 950:
		OpCxIrOpcodeLibraryRequiredCheckFof(prgrm, inputs, outputs)
	case 951:
		OpCxIrFunctionSourceLineAtProgramCounterReadFon(prgrm, inputs, outputs)
	case 952:
		OpCxIrImageSourceFileNameGidReadFof(prgrm, inputs, outputs)
	case 953:
		OpCxIrImageMainFunctionIndexSetFon(prgrm, inputs, outputs)
	case 954:
		OpCxIrImageLocalVariableNameGidReadFof(prgrm, inputs, outputs)
	case 955:
		OpCxStringPoolTextAppendFon(prgrm, inputs, outputs)
	case 956:
		OpCxStringPoolTextReadFon(prgrm, inputs, outputs)
	case 957:
		OpCxIrImageReleaseFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
