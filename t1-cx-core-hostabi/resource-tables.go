package hostabi

// ResourceTables holds the strings, buffers and open files of one program and
// answers their commands, so that every host answers them in one way.
type ResourceTables struct {
	resourceTablesStrings StringTable
	resourceTablesBuffers BufferTable
	resourceTablesFiles   FileTable
	// ResourceTablesFileStore holds the files, nil for a host without any.
	ResourceTablesFileStore FileStore
}

// ResourceTablesCommandRun answers a test, string, buffer or file command in
// place. It gives any other command CommandErrorUnsupported.
func (tables *ResourceTables) ResourceTablesCommandRun(command Command, bufferMemory []byte) {
	switch command.CommandTypeOf() {
	case CommandTypeTestSumProduct:
		testSumProduct(command)
	case CommandTypeStringCreate:
		tables.stringCreate(command)
	case CommandTypeStringReferenceRemove:
		tables.stringReferenceRemove(command)
	case CommandTypeBufferCreate:
		tables.bufferCreate(command, bufferMemory)
	case CommandTypeBufferReferenceAdd:
		tables.bufferReferenceAdd(command)
	case CommandTypeBufferReferenceRemove:
		tables.bufferReferenceRemove(command)
	case CommandTypeBufferBytesWrite:
		tables.bufferBytesWrite(command, bufferMemory)
	case CommandTypeBufferBytesRead:
		tables.bufferBytesRead(command, bufferMemory)
	case CommandTypeFileOpenRead:
		tables.fileOpen(command, FileAccessRead, false)
	case CommandTypeFileOpenWrite:
		tables.fileOpen(command, FileAccessWrite, false)
	case CommandTypeFileOpenAppend:
		tables.fileOpen(command, FileAccessAppend, false)
	case CommandTypeFileCreate:
		tables.fileOpen(command, FileAccessWrite, true)
	case CommandTypeFileClose:
		tables.fileClose(command)
	case CommandTypeFileBytesRead:
		tables.fileBytesRead(command, bufferMemory)
	case CommandTypeFileBytesWrite:
		tables.fileBytesWrite(command, bufferMemory)
	case CommandTypeFileSizeRead:
		tables.fileSizeRead(command)
	case CommandTypeFileRemove:
		tables.fileRemove(command)
	default:
		command.CommandErrorSet(CommandErrorUnsupported)
	}
}
