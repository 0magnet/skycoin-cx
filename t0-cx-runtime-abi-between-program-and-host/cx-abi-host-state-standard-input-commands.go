package cxabi

func (state *CxAbiHostState) standardInputBytesReadToByteBuffer(command CxAbiCommandStructBytes, bufferMemory []byte) {
	target, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStandardInputReadBytesToByteBufferInputByteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStandardInputReadBytesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStandardInputReadBytesToByteBufferInputStandardInputByteCountToReadOffset), bufferMemory)
	state.standardInputBytesRead(command, target, commandError, CxAbiCommandStructStandardInputReadBytesToByteBufferOutputStandardInputByteCountReadOffset)
}

func (state *CxAbiHostState) standardInputBytesReadToCommandStruct(command CxAbiCommandStructBytes) {
	commandError := CxAbiCommandStructErrorCodeNone
	target, inside := commandBytes(command, CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputBytesReadOffset, command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructStandardInputReadBytesToCommandStructInputStandardInputByteCountToReadOffset))
	if !inside {
		commandError = CxAbiCommandStructErrorCodeInputOutOfRange
	}
	state.standardInputBytesRead(command, target, commandError, CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputByteCountReadOffset)
}

// standardInputBytesRead fills target unless commandError is set, and writes the count of
// bytes to the output at outputOffset.
func (state *CxAbiHostState) standardInputBytesRead(command CxAbiCommandStructBytes, target []byte, commandError CxAbiCommandStructErrorCode, outputOffset int) {
	if commandError == CxAbiCommandStructErrorCodeNone && state.CxAbiHostStateStandardInput == nil {
		commandError = CxAbiCommandStructErrorCodeCommandUnsupported
	}
	var byteCount int64
	if commandError == CxAbiCommandStructErrorCodeNone {
		byteCount, commandError = state.CxAbiHostStateStandardInput.CxAbiHostStandardInputBytesReadFon(target)
	}
	command.CxAbiCommandStructFieldWriteFon(outputOffset, byteCount)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
