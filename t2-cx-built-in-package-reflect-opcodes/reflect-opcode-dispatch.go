package reflectopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// ReflectOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupReflect on its operands
// and reports false for any other opcode.
func ReflectOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 880:
		OpCxValueReadType(prgrm, inputs, outputs)
	case 881:
		OpCxTypeReadKind(prgrm, inputs, outputs)
	case 882:
		OpCxTypeReadNameGid(prgrm, inputs, outputs)
	case 883:
		OpCxTypeReadSizeInBytes(prgrm, inputs, outputs)
	case 884:
		OpCxTypeReadAlignmentInBytes(prgrm, inputs, outputs)
	case 885:
		OpCxStructReadFieldCount(prgrm, inputs, outputs)
	case 886:
		OpCxStructReadFieldNameGid(prgrm, inputs, outputs)
	case 887:
		OpCxStructReadFieldType(prgrm, inputs, outputs)
	case 888:
		OpCxStructReadFieldOffsetInBytes(prgrm, inputs, outputs)
	case 889:
		OpCxStructFindFieldOrdinalByNameGid(prgrm, inputs, outputs)
	case 890:
		OpCxStructReadFieldBytes(prgrm, inputs, outputs)
	case 891:
		OpCxStructWriteFieldBytes(prgrm, inputs, outputs)
	case 892:
		OpCxStructReadMethodCount(prgrm, inputs, outputs)
	case 893:
		OpCxStructReadMethodNameGid(prgrm, inputs, outputs)
	case 894:
		OpCxStructReadMethodFunction(prgrm, inputs, outputs)
	case 895:
		OpCxArrayReadElementCount(prgrm, inputs, outputs)
	case 896:
		OpCxArrayReadElementType(prgrm, inputs, outputs)
	case 897:
		OpCxSliceReadElementType(prgrm, inputs, outputs)
	case 898:
		OpCxPointerReadTargetType(prgrm, inputs, outputs)
	case 899:
		OpCxFunctionReadNameGid(prgrm, inputs, outputs)
	case 900:
		OpCxFunctionReadInputCount(prgrm, inputs, outputs)
	case 901:
		OpCxFunctionReadInputType(prgrm, inputs, outputs)
	case 902:
		OpCxFunctionReadOutputCount(prgrm, inputs, outputs)
	case 903:
		OpCxFunctionReadOutputType(prgrm, inputs, outputs)
	case 904:
		OpCxStringPoolReadText(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
