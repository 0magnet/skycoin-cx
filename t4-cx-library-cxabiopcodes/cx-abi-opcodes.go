package cxabiopcodes

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

func OpTestSumProduct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeTestSumProduct, inputs, outputs)
}

// OpStringCreate is string_create(text str) (string i64, error i64).
func OpStringCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	text := inputs[0].StrBytesGet(prgrm)
	command, taken := cxAbiCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeStringCreate, len(text), outputs)
	if !taken {
		return
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructStringCreateByteCountOffset, int64(len(text)))
	copy(command[cxabi.CxAbiCommandStructStringCreateBytesOffset:], text)
	cxAbiCommandFinish(prgrm, command, 1, outputs)
}

func OpStringReferenceRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeStringReferenceRemove, inputs, outputs)
}

func OpBufferCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeBufferCreate, inputs, outputs)
}

func OpBufferReferenceAdd(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeBufferReferenceAdd, inputs, outputs)
}

func OpBufferReferenceRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeBufferReferenceRemove, inputs, outputs)
}

// OpBufferBytesWrite is buffer_bytes_write(buffer i64, start i64, count i64, bytes)
// (error i64), with the bytes in a ui8 array or slice.
func OpBufferBytesWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	command, content := cxAbiBytesCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeBufferBytesWrite, inputs, outputs)
	if command == nil {
		return
	}
	copy(command[cxabi.CxAbiCommandStructBufferBytesWriteBytesOffset:], content)
	cxAbiCommandFinish(prgrm, command, 3, outputs)
}

// OpBufferBytesRead is buffer_bytes_read(buffer i64, start i64, count i64, bytes)
// (error i64). An error leaves the bytes of the program as they were.
func OpBufferBytesRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	command, content := cxAbiBytesCommandTake(prgrm, cxabi.CxAbiCommandStructTypeCodeBufferBytesRead, inputs, outputs)
	if command == nil {
		return
	}
	if cxAbiCommandFinish(prgrm, command, 3, outputs) && command.CxAbiCommandStructErrorCodeReadFof() == cxabi.CxAbiCommandStructErrorCodeNone {
		copy(content, command[cxabi.CxAbiCommandStructBufferBytesReadBytesOffset:])
	}
}

// cxAbiBytesCommandTake takes a command with the inputs buffer, start, count
// and bytes. It returns the count bytes in program memory, or a nil command.
func cxAbiBytesCommandTake(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, inputs []ast.CXValue, outputs []ast.CXValue) (cxabi.CxAbiCommandStructBytes, []byte) {
	signature := inputs[3].TypeSignature
	var content []byte
	switch {
	case signature.TypeGet(prgrm) == valuetypes.UI8 && signature.Type == ast.TypeArrayAtomic:
		content = prgrm.Memory[inputs[3].Offset : inputs[3].Offset+signature.ArraySizeGet(prgrm)]
	case signature.TypeGet(prgrm) == valuetypes.UI8 && signature.Type == ast.TypeSliceAtomic:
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

// OpClockMonotonicNanosecondsRead and OpClockWallNanosecondsRead belong to the
// library clock, as time.UnixNano does.
func OpClockMonotonicNanosecondsRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead, inputs, outputs)
}

func OpClockWallNanosecondsRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead, inputs, outputs)
}

// OpRandomI64Generate belongs to the library random, as i64.rand does.
func OpRandomI64Generate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeRandomI64Generate, inputs, outputs)
}

// OpClockMonotonicNanosecondsWait belongs to the library clock, as time.Sleep.
func OpClockMonotonicNanosecondsWait(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, inputs, outputs)
	prgrm.ProgramTimeWaitRun()
}

func OpLlmContextContextCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate, inputs, outputs)
}

func OpLlmContextContextRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmContextContextRemove, inputs, outputs)
}

func OpLlmAsynchronousDecodeQueueContextAdd(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextAdd, inputs, outputs)
}

// OpLlmAsynchronousDecodeTokensRead waits for the output before the command runs, so
// nothing of the program shows the wait.
func OpLlmAsynchronousDecodeTokensRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if !prgrm.ProgramDecodeWaitRun(inputs[0].I64Get(prgrm)) {
		return
	}
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeTokensRead, inputs, outputs)
	if commandError := cxabi.CxAbiCommandStructErrorCode(outputs[2].I64Get(prgrm)); commandError.CxAbiCommandStructErrorCodeRunEndCheckFof() && !prgrm.RuntimeFaultRaised() {
		ast.RuntimeFaultRaise(prgrm, cxabi.CxAbiLlmDecodeRunEndError(commandError))
	}
}

func OpLlmAsynchronousDecodeQueueContextRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeLlmAsynchronousDecodeQueueContextRemove, inputs, outputs)
}
