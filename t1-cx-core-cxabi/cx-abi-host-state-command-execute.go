package cxabi

// CxAbiHostStateCommandExecuteFon executes command from the state alone, in
// place. It gives any other command CxAbiCommandStructErrorCodeCommandUnsupported.
func (state *CxAbiHostState) CxAbiHostStateCommandExecuteFon(command CxAbiCommandStructBytes, bufferMemory []byte) {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case CxAbiCommandStructTypeCodeTestSumProduct:
		testSumProduct(command)
	case CxAbiCommandStructTypeCodeStringCreate:
		state.stringCreate(command)
	case CxAbiCommandStructTypeCodeStringReferenceRemove:
		state.stringReferenceRemove(command)
	case CxAbiCommandStructTypeCodeBufferCreate:
		state.bufferCreate(command, bufferMemory)
	case CxAbiCommandStructTypeCodeBufferReferenceAdd:
		state.bufferReferenceAdd(command)
	case CxAbiCommandStructTypeCodeBufferReferenceRemove:
		state.bufferReferenceRemove(command)
	case CxAbiCommandStructTypeCodeBufferBytesWrite:
		state.bufferBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeBufferBytesRead:
		state.bufferBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileOpenRead:
		state.fileOpen(command, CxAbiFileAccessCodeRead, false)
	case CxAbiCommandStructTypeCodeFileOpenWrite:
		state.fileOpen(command, CxAbiFileAccessCodeWrite, false)
	case CxAbiCommandStructTypeCodeFileOpenAppend:
		state.fileOpen(command, CxAbiFileAccessCodeAppend, false)
	case CxAbiCommandStructTypeCodeFileCreate:
		state.fileOpen(command, CxAbiFileAccessCodeWrite, true)
	case CxAbiCommandStructTypeCodeFileClose:
		state.fileClose(command)
	case CxAbiCommandStructTypeCodeFileBytesRead:
		state.fileBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileBytesWrite:
		state.fileBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileSizeRead:
		state.fileSizeRead(command)
	case CxAbiCommandStructTypeCodeFileRemove:
		state.fileRemove(command)
	case CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead:
		state.clockMonotonicNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockWallNanosecondsRead:
		state.clockWallNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait:
		state.clockMonotonicNanosecondsWait(command)
	case CxAbiCommandStructTypeCodeRandomI64Generate:
		state.randomI64Generate(command)
	default:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
	}
}
