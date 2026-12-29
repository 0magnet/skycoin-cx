package cxabi

// CxAbiHostStateCommandExecuteFon executes command from the state alone, in
// place. It gives any other command CxAbiCommandStructErrorCodeCommandUnsupported.
func (state *CxAbiHostState) CxAbiHostStateCommandExecuteFon(command CxAbiCommandStructBytes, bufferMemory []byte) {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case CxAbiCommandStructTypeCodeTestSumProductCalculate:
		testSumProduct(command)
	case CxAbiCommandStructTypeCodeStringCreate:
		state.stringCreate(command)
	case CxAbiCommandStructTypeCodeStringReferenceRemove:
		state.stringReferenceRemove(command)
	case CxAbiCommandStructTypeCodeByteBufferCreate:
		state.bufferCreate(command, bufferMemory)
	case CxAbiCommandStructTypeCodeByteBufferReferenceAdd:
		state.bufferReferenceAdd(command)
	case CxAbiCommandStructTypeCodeByteBufferReferenceRemove:
		state.bufferReferenceRemove(command)
	case CxAbiCommandStructTypeCodeByteBufferBytesWrite:
		state.bufferBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeByteBufferBytesRead:
		state.bufferBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileReadAccessOpen:
		state.fileOpen(command, CxAbiFileAccessCodeRead, false)
	case CxAbiCommandStructTypeCodeFileWriteAccessOpen:
		state.fileOpen(command, CxAbiFileAccessCodeWrite, false)
	case CxAbiCommandStructTypeCodeFileAppendAccessOpen:
		state.fileOpen(command, CxAbiFileAccessCodeAppend, false)
	case CxAbiCommandStructTypeCodeFileCreate:
		state.fileOpen(command, CxAbiFileAccessCodeWrite, true)
	case CxAbiCommandStructTypeCodeFileClose:
		state.fileClose(command)
	case CxAbiCommandStructTypeCodeFileBytesRead:
		state.fileBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileBytesWrite:
		state.fileBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileByteCountRead:
		state.fileSizeRead(command)
	case CxAbiCommandStructTypeCodeFileRemove:
		state.fileRemove(command)
	case CxAbiCommandStructTypeCodeFileBytesSync:
		state.fileBytesSync(command)
	case CxAbiCommandStructTypeCodeFileReadWriteAccessOpen:
		state.fileOpen(command, CxAbiFileAccessCodeReadWrite, false)
	case CxAbiCommandStructTypeCodeFileDirectoryTreeCreate:
		state.fileDirectoryTreeCreate(command)
	case CxAbiCommandStructTypeCodeFileDirectoryTreeRemove:
		state.fileDirectoryTreeRemove(command)
	case CxAbiCommandStructTypeCodeFileDirectoryEntriesRead:
		state.fileDirectoryEntriesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeFileDirectoryWorkingPathRead:
		state.fileDirectoryWorkingPathRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead:
		state.clockMonotonicNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockWallNanosecondsRead:
		state.clockWallNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait:
		state.clockMonotonicNanosecondsWait(command)
	case CxAbiCommandStructTypeCodeRandomNumberI64Generate:
		state.randomI64Generate(command)
	default:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
	}
}
