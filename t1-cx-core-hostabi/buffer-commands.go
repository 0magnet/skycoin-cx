package hostabi

func (tables *ResourceTables) bufferCreate(command Command, bufferMemory []byte) {
	gid, address, commandError := tables.resourceTablesBuffers.BufferTableCreate(command.CommandField(BufferCreateByteCountOffset), bufferMemory)
	command.CommandFieldSet(BufferCreateBufferGidOffset, gid)
	command.CommandFieldSet(BufferCreateBufferAddressOffset, address)
	command.CommandErrorSet(commandError)
}

func (tables *ResourceTables) bufferReferenceAdd(command Command) {
	command.CommandErrorSet(tables.resourceTablesBuffers.BufferTableReferenceAdd(command.CommandField(BufferReferenceAddBufferGidOffset)))
}

func (tables *ResourceTables) bufferReferenceRemove(command Command) {
	command.CommandErrorSet(tables.resourceTablesBuffers.BufferTableReferenceRemove(command.CommandField(BufferReferenceRemoveBufferGidOffset)))
}

func (tables *ResourceTables) bufferBytesWrite(command Command, bufferMemory []byte) {
	count := command.CommandField(BufferBytesWriteByteCountOffset)
	content, inside := commandBytes(command, BufferBytesWriteBytesOffset, count)
	if !inside {
		command.CommandErrorSet(CommandErrorRange)
		return
	}
	target, commandError := tables.resourceTablesBuffers.BufferTableRange(command.CommandField(BufferBytesWriteBufferGidOffset), command.CommandField(BufferBytesWriteBufferPositionOffset), count, bufferMemory)
	copy(target, content)
	command.CommandErrorSet(commandError)
}

func (tables *ResourceTables) bufferBytesRead(command Command, bufferMemory []byte) {
	count := command.CommandField(BufferBytesReadByteCountOffset)
	content, inside := commandBytes(command, BufferBytesReadBytesOffset, count)
	if !inside {
		command.CommandErrorSet(CommandErrorRange)
		return
	}
	source, commandError := tables.resourceTablesBuffers.BufferTableRange(command.CommandField(BufferBytesReadBufferGidOffset), command.CommandField(BufferBytesReadBufferPositionOffset), count, bufferMemory)
	copy(content, source)
	command.CommandErrorSet(commandError)
}
