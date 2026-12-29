package cxabi

// CxAbiHostState holds the strings, buffers and open files of one program and
// answers their commands, so that every host answers them in one way.
type CxAbiHostState struct {
	cxAbiHostStateStrings CxAbiStringMng
	cxAbiHostStateBuffers CxAbiBufferMng
	cxAbiHostStateFiles   CxAbiFileMng
	// CxAbiHostStateFileSystem holds the files, nil for a host without any.
	CxAbiHostStateFileSystem CxAbiHostFileSystem
}

// CxAbiHostStateCommandAnswerFon answers a test, string, buffer or file command in
// place. It gives any other command CxAbiCommandStructErrorCodeCommandUnsupported.
func (state *CxAbiHostState) CxAbiHostStateCommandAnswerFon(command CxAbiCommandStructBytes, bufferMemory []byte) {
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
	default:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
	}
}
