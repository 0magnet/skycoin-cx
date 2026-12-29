package cxabiopcodes

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

func OpCommandStructTestCalculateI64SumAndProduct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, inputs, outputs)
}

// OpStringCreate is string_create(text str) (string i64, error i64).
func OpStringCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	text := inputs[0].StrBytesGet(prgrm)
	command, taken := cxAbiCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeStringCreate, len(text), outputs)
	if !taken {
		return
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructStringCreateInputStringByteCountOffset, int64(len(text)))
	copy(command[cxabi.CxAbiCommandStructStringCreateInputStringBytesOffset:], text)
	cxAbiCommandFinish(prgrm, command, 1, outputs)
}

func OpStringRemoveReference(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeStringRemoveReference, inputs, outputs)
}

func OpByteBufferCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferCreate, inputs, outputs)
}

func OpByteBufferAddReference(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferAddReference, inputs, outputs)
}

func OpByteBufferRemoveReference(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferRemoveReference, inputs, outputs)
}

// OpByteBufferWriteBytesFromCommandStruct takes (buffer i64, start i64, count i64, bytes)
// and returns (error i64), with the bytes in a ui8 array or slice.
func OpByteBufferWriteBytesFromCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	command, content := cxAbiBytesCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct, inputs, outputs)
	if command == nil {
		return
	}
	copy(command[cxabi.CxAbiCommandStructByteBufferWriteBytesFromCommandStructInputByteBufferBytesToWriteOffset:], content)
	cxAbiCommandFinish(prgrm, command, 3, outputs)
}

// OpByteBufferReadBytesToCommandStruct takes (buffer i64, start i64, count i64, bytes),
// and returns (error i64). An error leaves the bytes of the program as they were.
func OpByteBufferReadBytesToCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	command, content := cxAbiBytesCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct, inputs, outputs)
	if command == nil {
		return
	}
	if cxAbiCommandFinish(prgrm, command, 3, outputs) && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		copy(content, command[cxabi.CxAbiCommandStructByteBufferReadBytesToCommandStructOutputByteBufferBytesReadOffset:])
	}
}

// cxAbiBytesCommandTake takes a command with the inputs buffer, start, count
// and bytes. It returns the count bytes in program memory, or a nil command.
func cxAbiBytesCommandTake(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, inputs []ast.CXValue, outputs []ast.CXValue) (cxabi.CxAbiCommandStructBytes, []byte) {
	signature := inputs[3].TypeSignature
	var content []byte
	switch {
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeArrayAtomic:
		content = prgrm.Memory[inputs[3].Offset : inputs[3].Offset+signature.ArraySizeGet(prgrm)]
	case signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 && signature.Type == ast.TypeSliceAtomic:
		content = inputs[3].SliceBytesGet(prgrm)
	default:
		ast.RuntimeFaultRaise(prgrm, cxAbiBytesTypeInvalid{})
		return nil, nil
	}
	count := inputs[2].I64Get(prgrm)
	if count < 0 || count > int64(len(content)) {
		cxAbiErrorSet(prgrm, outputs, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange)
		return nil, nil
	}
	command, taken := cxAbiCommandTake(prgrm, commandType, int(count), outputs)
	if !taken {
		return nil, nil
	}
	for index := range 3 {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, inputs[index].I64Get(prgrm))
	}
	return command, content[:count]
}

// OpClockMonotonicReadNanoseconds and OpClockWallReadNanoseconds belong to the
// library clock, as time.UnixTimeInNanosecondsReadFof does.
func OpClockMonotonicReadNanoseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, inputs, outputs)
}

func OpClockWallReadNanoseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds, inputs, outputs)
}

// OpRandomNumberGenerateI64 belongs to the library random, as i64.rand does.
func OpRandomNumberGenerateI64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, inputs, outputs)
}

// OpClockMonotonicWaitNanoseconds belongs to the library clock, as time.ClockMonotonicMillisecondsWaitFon.
func OpClockMonotonicWaitNanoseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, inputs, outputs)
	prgrm.ProgramTimeWaitRun()
}

func OpLlmContextCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmContextCreate, inputs, outputs)
}

func OpLlmContextRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmContextRemove, inputs, outputs)
}

func OpLlmDecodeQueueAddLlmContext(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueAddLlmContext, inputs, outputs)
}

// OpLlmDecodeReadDecodedTokens waits for the output before the command runs, so
// nothing of the program shows the wait.
func OpLlmDecodeReadDecodedTokens(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if !prgrm.ProgramDecodeWaitRun(inputs[0].I64Get(prgrm)) {
		return
	}
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmDecodeReadDecodedTokens, inputs, outputs)
	if commandError := cxabi.CxAbiCommandStructErrorCode(outputs[2].I64Get(prgrm)); commandError.CxAbiCommandStructErrorCodeRunEndCheckFof() && !prgrm.RuntimeFaultRaised() {
		ast.RuntimeFaultRaise(prgrm, cxabi.CxAbiLlmDecodeRunEndError(commandError))
	}
}

func OpLlmDecodeQueueRemoveLlmDecode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmDecodeQueueRemoveLlmDecode, inputs, outputs)
}
