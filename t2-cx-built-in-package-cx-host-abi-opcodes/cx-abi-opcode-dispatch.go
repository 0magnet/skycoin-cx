package cxabiopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxAbiOpcodeDispatchFon runs the opcode code of opcodetable.OpcodeGroupHostAbi on its operands
// and reports false for any other opcode.
func CxAbiOpcodeDispatchFon(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 1045:
		OpCommandStructTestCalculateI64SumAndProduct(prgrm, inputs, outputs)
	case 1046:
		OpStringCreate(prgrm, inputs, outputs)
	case 1047:
		OpStringRemoveReference(prgrm, inputs, outputs)
	case 1048:
		OpByteBufferCreate(prgrm, inputs, outputs)
	case 1049:
		OpByteBufferAddReference(prgrm, inputs, outputs)
	case 1050:
		OpByteBufferRemoveReference(prgrm, inputs, outputs)
	case 1051:
		OpByteBufferWriteBytesFromCommandStruct(prgrm, inputs, outputs)
	case 1052:
		OpByteBufferReadBytesToCommandStruct(prgrm, inputs, outputs)
	case 1062:
		OpClockMonotonicReadNanoseconds(prgrm, inputs, outputs)
	case 1063:
		OpRandomNumberGenerateI64(prgrm, inputs, outputs)
	case 1064:
		OpClockWallReadNanoseconds(prgrm, inputs, outputs)
	case 1065:
		OpClockMonotonicWaitNanoseconds(prgrm, inputs, outputs)
	case 1066:
		OpLlmContextCreate(prgrm, inputs, outputs)
	case 1067:
		OpLlmContextRemove(prgrm, inputs, outputs)
	case 1068:
		OpLlmDecodeQueueAddLlmContext(prgrm, inputs, outputs)
	case 1069:
		OpLlmDecodeReadDecodedTokens(prgrm, inputs, outputs)
	case 1070:
		OpLlmDecodeQueueRemoveLlmDecode(prgrm, inputs, outputs)
	case 1079:
		OpStandardInputReadBytesToByteBuffer(prgrm, inputs, outputs)
	case 1080:
		OpStandardInputReadBytesToCommandStruct(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
