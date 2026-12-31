package cxabiopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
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
	CxAbiOpcodeCommandStructWithBytesSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct, inputs, outputs)
}

// OpByteBufferReadBytesToCommandStruct takes (buffer i64, start i64, count i64, bytes),
// and returns (error i64). An error leaves the bytes of the program as they were.
func OpByteBufferReadBytesToCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructWithBytesSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct, inputs, outputs)
}

// OpClockMonotonicReadNanoseconds and OpClockWallReadNanoseconds belong to the
// library clock, as time.ClockWallReadNanosecondsSince1970 does.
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

// OpClockMonotonicWaitNanoseconds belongs to the library clock, as time.ClockMonotonicWaitMilliseconds.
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

// OpStandardInputReadBytesToByteBuffer and OpStandardInputReadBytesToCommandStruct belong to
// the library terminal, as os.StandardInputReadLine does.
func OpStandardInputReadBytesToByteBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer, inputs, outputs)
}

// OpStandardInputReadBytesToCommandStruct takes (count i64, bytes) and returns (read i64, error
// i64). The other bytes of the program stay as they were.
func OpStandardInputReadBytesToCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructWithBytesSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct, inputs, outputs)
}
