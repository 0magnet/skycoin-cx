package cxabiopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxAbiOpcodeCommandStructWithBytesSendFon runs a command that copies bytes between a ui8 array
// or slice of the program and its struct. The i64 input before them is the count of bytes.
func CxAbiOpcodeCommandStructWithBytesSendFon(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, inputs []ast.CXValue, outputs []ast.CXValue) {
	inputCount := cxabi.CxAbiCommandStructInputFieldCountTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]
	signature := inputs[inputCount].TypeSignature
	var content []byte
	switch {
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeArrayAtomic:
		offset := inputs[inputCount].Offset
		content = prgrm.Memory[offset : offset+signature.ArraySizeGet(prgrm)]
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeSliceAtomic:
		content = inputs[inputCount].SliceBytesGet(prgrm)
	default:
		ast.RuntimeFaultRaise(prgrm, cxAbiBytesTypeInvalid{})
		return
	}
	count := inputs[inputCount-1].I64Get(prgrm)
	if count < 0 || count > int64(len(content)) {
		cxAbiErrorSet(prgrm, outputs, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	command, taken := cxAbiCommandTake(prgrm, commandType, int(count), outputs)
	if !taken {
		return
	}
	for index := range inputCount {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, inputs[index].I64Get(prgrm))
	}
	if commandType.CxAbiCommandStructTypeCodeInputBytesCheckFof() {
		copy(command[cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]:], content[:count])
	}
	if cxAbiCommandFinish(prgrm, command, inputCount, outputs) {
		copy(content[:count], command.CxAbiCommandStructOutputBytesReadFof())
	}
}
