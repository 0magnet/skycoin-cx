package cxabi

func (state *CxAbiHostState) bufferCreate(command CxAbiCommandStructBytes, bufferMemory []byte) {
	gid, address, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferCreateFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferCreateByteCountOffset), bufferMemory)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructByteBufferCreateBufferGidOffset, gid)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructByteBufferCreateBufferAddressOffset, address)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) bufferReferenceAdd(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructErrorCodeWriteFon(state.cxAbiHostStateBuffers.CxAbiBufferMngReferenceAddFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferReferenceAddBufferGidOffset)))
}

func (state *CxAbiHostState) bufferReferenceRemove(command CxAbiCommandStructBytes) {
	command.CxAbiCommandStructErrorCodeWriteFon(state.cxAbiHostStateBuffers.CxAbiBufferMngReferenceRemoveFon(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferReferenceRemoveBufferGidOffset)))
}

func (state *CxAbiHostState) bufferBytesWrite(command CxAbiCommandStructBytes, bufferMemory []byte) {
	count := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesWriteByteCountOffset)
	content, inside := commandBytes(command, CxAbiCommandStructByteBufferBytesWriteBytesOffset, count)
	if !inside {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	target, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesWriteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesWriteBufferPositionOffset), count, bufferMemory)
	copy(target, content)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) bufferBytesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	count := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesReadByteCountOffset)
	content, inside := commandBytes(command, CxAbiCommandStructByteBufferBytesReadBytesOffset, count)
	if !inside {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeInputOutOfRange)
		return
	}
	source, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesReadBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructByteBufferBytesReadBufferPositionOffset), count, bufferMemory)
	copy(content, source)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
