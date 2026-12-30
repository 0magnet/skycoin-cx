package reflectopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// ReflectOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupReflect on its operands
// and reports false for any other opcode.
func ReflectOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 880:
		OpCxValueTypeReadFof(prgrm, inputs, outputs)
	case 881:
		OpCxTypeKindReadFof(prgrm, inputs, outputs)
	case 882:
		OpCxTypeNameGidReadFof(prgrm, inputs, outputs)
	case 883:
		OpCxTypeSizeInBytesReadFof(prgrm, inputs, outputs)
	case 884:
		OpCxTypeAlignmentInBytesReadFof(prgrm, inputs, outputs)
	case 885:
		OpCxStructFieldCountReadFof(prgrm, inputs, outputs)
	case 886:
		OpCxStructFieldNameGidReadFof(prgrm, inputs, outputs)
	case 887:
		OpCxStructFieldTypeReadFof(prgrm, inputs, outputs)
	case 888:
		OpCxStructFieldOffsetInBytesFromStructStartReadFof(prgrm, inputs, outputs)
	case 889:
		OpCxStructFieldOrdinalByNameFindFof(prgrm, inputs, outputs)
	case 890:
		OpCxStructFieldBytesReadFon(prgrm, inputs, outputs)
	case 891:
		OpCxStructFieldBytesWriteFon(prgrm, inputs, outputs)
	case 892:
		OpCxStructMethodCountReadFof(prgrm, inputs, outputs)
	case 893:
		OpCxStructMethodNameGidReadFof(prgrm, inputs, outputs)
	case 894:
		OpCxStructMethodFunctionReadFof(prgrm, inputs, outputs)
	case 895:
		OpCxArrayElementCountReadFof(prgrm, inputs, outputs)
	case 896:
		OpCxArrayElementTypeReadFof(prgrm, inputs, outputs)
	case 897:
		OpCxSliceElementTypeReadFof(prgrm, inputs, outputs)
	case 898:
		OpCxPointerTargetTypeReadFof(prgrm, inputs, outputs)
	case 899:
		OpCxFunctionNameGidReadFof(prgrm, inputs, outputs)
	case 900:
		OpCxFunctionInputCountReadFof(prgrm, inputs, outputs)
	case 901:
		OpCxFunctionInputTypeReadFof(prgrm, inputs, outputs)
	case 902:
		OpCxFunctionOutputCountReadFof(prgrm, inputs, outputs)
	case 903:
		OpCxFunctionOutputTypeReadFof(prgrm, inputs, outputs)
	case 904:
		OpCxStringPoolTextReadFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
