package cxabi

func (state *CxAbiHostState) bufferCreate(command CxAbiCommandStructBytes, bufferMemory []byte) {
	gid, address, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferCreateFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferCreateByteCountOffset), bufferMemory)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructBufferCreateBufferGidOffset, gid)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructBufferCreateBufferAddressOffset, address)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) bufferReferenceAdd(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructErrorCodeWriteFon(state.cxAbiHostStateBuffers.CxAbiBufferMngReferenceAddFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferReferenceAddBufferGidOffset)))
}

func (state *CxAbiHostState) bufferReferenceRemove(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructErrorCodeWriteFon(state.cxAbiHostStateBuffers.CxAbiBufferMngReferenceRemoveFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferReferenceRemoveBufferGidOffset)))
}

func (state *CxAbiHostState) bufferBytesWrite(command CxAbiCommandStructBytes, bufferMemory []byte) {
	count := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesWriteByteCountOffset)
	content, inside := commandBytes(command, CxAbiCommandStructBufferBytesWriteBytesOffset, count)
	if !inside {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	target, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesWriteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesWriteBufferPositionOffset), count, bufferMemory)
	copy(target, content)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) bufferBytesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	count := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesReadByteCountOffset)
	content, inside := commandBytes(command, CxAbiCommandStructBufferBytesReadBytesOffset, count)
	if !inside {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	source, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesReadBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructBufferBytesReadBufferPositionOffset), count, bufferMemory)
	copy(content, source)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
