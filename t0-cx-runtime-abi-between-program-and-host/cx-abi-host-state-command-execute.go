package cxabi

// CxAbiHostStateCommandExecuteFon executes command from the state alone, in
// place. It gives any other command CxAbiCommandStructErrorCodeCommandUnsupported.
func (state *CxAbiHostState) CxAbiHostStateCommandExecuteFon(command CxAbiCommandStructBytes, bufferMemory []byte) {
	switch command.CxAbiCommandStructTypeCodeReadFof() {
	case CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct:
		testSumProduct(command)
	case CxAbiCommandStructTypeCodeStringCreate:
		state.stringCreate(command)
	case CxAbiCommandStructTypeCodeStringRemoveReference:
		state.stringReferenceRemove(command)
	case CxAbiCommandStructTypeCodeByteBufferCreate:
		state.bufferCreate(command, bufferMemory)
	case CxAbiCommandStructTypeCodeByteBufferAddReference:
		state.bufferReferenceAdd(command)
	case CxAbiCommandStructTypeCodeByteBufferRemoveReference:
		state.bufferReferenceRemove(command)
	case CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct:
		state.bufferBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeByteBufferReadBytesToCommandStruct:
		state.bufferBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess:
		state.fileOpen(command, CxAbiOsFileDescriptorAccessCodeRead, false)
	case CxAbiCommandStructTypeCodeOsFileOpenWithWriteAccess:
		state.fileOpen(command, CxAbiOsFileDescriptorAccessCodeWrite, false)
	case CxAbiCommandStructTypeCodeOsFileOpenWithAppendAccess:
		state.fileOpen(command, CxAbiOsFileDescriptorAccessCodeAppend, false)
	case CxAbiCommandStructTypeCodeOsFileCreate:
		state.fileOpen(command, CxAbiOsFileDescriptorAccessCodeWrite, true)
	case CxAbiCommandStructTypeCodeOsFileDescriptorClose:
		state.fileClose(command)
	case CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer, CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct:
		state.fileBytesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer, CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromCommandStruct:
		state.fileBytesWrite(command, bufferMemory)
	case CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount:
		state.fileSizeRead(command)
	case CxAbiCommandStructTypeCodeOsFileRemove:
		state.fileRemove(command)
	case CxAbiCommandStructTypeCodeOsFileOpenWithReadWriteAccess:
		state.fileOpen(command, CxAbiOsFileDescriptorAccessCodeReadWrite, false)
	case CxAbiCommandStructTypeCodeOsFileDescriptorSyncWrittenBytesToDisk:
		state.fileWrittenBytesSync(command)
	case CxAbiCommandStructTypeCodeOsDirectoryTreeCreate:
		state.directoryTreeCreate(command)
	case CxAbiCommandStructTypeCodeOsDirectoryTreeRemove:
		state.directoryTreeRemove(command)
	case CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer:
		state.directoryEntryNamesRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer:
		state.workingDirectoryPathRead(command, bufferMemory)
	case CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer:
		state.standardInputBytesReadToByteBuffer(command, bufferMemory)
	case CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct:
		state.standardInputBytesReadToCommandStruct(command)
	case CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds:
		state.clockMonotonicNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockWallReadNanoseconds:
		state.clockWallNanosecondsRead(command)
	case CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds:
		state.clockMonotonicNanosecondsWait(command)
	case CxAbiCommandStructTypeCodeRandomNumberGenerateI64:
		state.randomI64Generate(command)
	default:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
	}
}
