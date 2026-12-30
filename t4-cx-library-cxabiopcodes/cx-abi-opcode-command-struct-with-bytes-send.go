package cxabiopcodes

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// cxAbiCommandWithBytesInputCount is the count of i64 inputs before the bytes. The last one
// is the count of bytes.
const cxAbiCommandWithBytesInputCount = 3

// CxAbiOpcodeCommandStructWithBytesSendFon runs a command that copies bytes between a ui8 array
// or slice of the program and its struct, with three i64 inputs before them.
func CxAbiOpcodeCommandStructWithBytesSendFon(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, inputs []ast.CXValue, outputs []ast.CXValue) {
	signature := inputs[cxAbiCommandWithBytesInputCount].TypeSignature
	var content []byte
	switch {
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeArrayAtomic:
		offset := inputs[cxAbiCommandWithBytesInputCount].Offset
		content = prgrm.Memory[offset : offset+signature.ArraySizeGet(prgrm)]
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeSliceAtomic:
		content = inputs[cxAbiCommandWithBytesInputCount].SliceBytesGet(prgrm)
	default:
		ast.RuntimeFaultRaise(prgrm, cxAbiBytesTypeInvalid{})
		return
	}
	count := inputs[cxAbiCommandWithBytesInputCount-1].I64Get(prgrm)
	if count < 0 || count > int64(len(content)) {
		cxAbiErrorSet(prgrm, outputs, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	command, taken := cxAbiCommandTake(prgrm, commandType, int(count), outputs)
	if !taken {
		return
	}
	for index := range cxAbiCommandWithBytesInputCount {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, inputs[index].I64Get(prgrm))
	}
	if commandType.CxAbiCommandStructTypeCodeInputBytesCheckFof() {
		copy(command[cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]:], content[:count])
	}
	if cxAbiCommandFinish(prgrm, command, cxAbiCommandWithBytesInputCount, outputs) {
		copy(content[:count], command.CxAbiCommandStructOutputBytesReadFof())
	}
}
