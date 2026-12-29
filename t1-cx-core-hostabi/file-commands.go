package hostabi

import "math"

// The offsets of the fields that the commands which open a file share.
const (
	fileOpenPathOffset = FileOpenReadPathStringGidOffset
	fileOpenFileOffset = FileOpenReadFileGidOffset
)

func (tables *ResourceTables) fileOpen(command Command, access FileAccess, created bool) {
	path, stored := tables.resourceTablesStrings.StringTableText(command.CommandField(fileOpenPathOffset))
	switch {
	case !stored:
		command.CommandErrorSet(CommandErrorStringInvalid)
		return
	case tables.resourceTablesFiles.FileTableFull():
		command.CommandErrorSet(CommandErrorFileTableFull)
		return
	case tables.ResourceTablesFileStore == nil:
		command.CommandErrorSet(CommandErrorUnsupported)
		return
	}
	resource, commandError := tables.ResourceTablesFileStore.FileStoreOpen(path, access, created)
	if commandError == CommandErrorNone {
		var gid int64
		gid, commandError = tables.resourceTablesFiles.FileTableAdd(resource, access)
		command.CommandFieldSet(fileOpenFileOffset, gid)
	}
	command.CommandErrorSet(commandError)
}

func (tables *ResourceTables) fileClose(command Command) {
	gid := command.CommandField(FileCloseFileGidOffset)
	resource, _, open := tables.resourceTablesFiles.FileTableOpen(gid)
	if !open {
		command.CommandErrorSet(CommandErrorFileInvalid)
		return
	}
	tables.resourceTablesFiles.FileTableRemove(gid)
	command.CommandErrorSet(tables.ResourceTablesFileStore.FileStoreClose(resource))
}

// fileBytesRead reads into the buffer in place.
func (tables *ResourceTables) fileBytesRead(command Command, bufferMemory []byte) {
	resource, access, content, commandError := tables.fileBytes(command, bufferMemory)
	if commandError == CommandErrorNone && access != FileAccessRead {
		commandError = CommandErrorFileAccess
	}
	if commandError == CommandErrorNone {
		var byteCountRead int64
		byteCountRead, commandError = tables.ResourceTablesFileStore.FileStoreBytesRead(resource, command.CommandField(FileBytesReadFilePositionOffset), content)
		command.CommandFieldSet(FileBytesReadByteCountReadOffset, byteCountRead)
	}
	command.CommandErrorSet(commandError)
}

// fileBytesWrite writes the bytes of the buffer in place. A file opened to append
// takes them at its end, with a position of 0.
func (tables *ResourceTables) fileBytesWrite(command Command, bufferMemory []byte) {
	resource, access, content, commandError := tables.fileBytes(command, bufferMemory)
	position, byteCountWritten := command.CommandField(FileBytesWriteFilePositionOffset), int64(0)
	switch {
	case commandError != CommandErrorNone:
	case access == FileAccessRead:
		commandError = CommandErrorFileAccess
	case access == FileAccessAppend && position != 0:
		commandError = CommandErrorRange
	case access == FileAccessAppend:
		byteCountWritten, commandError = tables.ResourceTablesFileStore.FileStoreBytesAppend(resource, content)
	default:
		byteCountWritten, commandError = tables.ResourceTablesFileStore.FileStoreBytesWrite(resource, position, content)
	}
	command.CommandFieldSet(FileBytesWriteByteCountWrittenOffset, byteCountWritten)
	command.CommandErrorSet(commandError)
}

// fileBytes checks the inputs of file_bytes-read and file_bytes-write, which have the same
// layout, and returns the part of the buffer they name.
func (tables *ResourceTables) fileBytes(command Command, bufferMemory []byte) (int64, FileAccess, []byte, CommandError) {
	resource, access, open := tables.resourceTablesFiles.FileTableOpen(command.CommandField(FileBytesReadFileGidOffset))
	if !open {
		return 0, 0, nil, CommandErrorFileInvalid
	}
	content, commandError := tables.resourceTablesBuffers.BufferTableRange(command.CommandField(FileBytesReadBufferGidOffset), command.CommandField(FileBytesReadBufferPositionOffset), command.CommandField(FileBytesReadByteCountOffset), bufferMemory)
	if commandError != CommandErrorNone {
		return 0, 0, nil, commandError
	}
	if position := command.CommandField(FileBytesReadFilePositionOffset); position < 0 || position > math.MaxInt64-int64(len(content)) {
		return 0, 0, nil, CommandErrorRange
	}
	return resource, access, content, CommandErrorNone
}

func (tables *ResourceTables) fileSizeRead(command Command) {
	resource, _, open := tables.resourceTablesFiles.FileTableOpen(command.CommandField(FileSizeReadFileGidOffset))
	if !open {
		command.CommandErrorSet(CommandErrorFileInvalid)
		return
	}
	byteCount, commandError := tables.ResourceTablesFileStore.FileStoreByteCountRead(resource)
	command.CommandFieldSet(FileSizeReadFileByteCountOffset, byteCount)
	command.CommandErrorSet(commandError)
}

func (tables *ResourceTables) fileRemove(command Command) {
	path, stored := tables.resourceTablesStrings.StringTableText(command.CommandField(FileRemovePathStringGidOffset))
	switch {
	case !stored:
		command.CommandErrorSet(CommandErrorStringInvalid)
	case tables.ResourceTablesFileStore == nil:
		command.CommandErrorSet(CommandErrorUnsupported)
	default:
		command.CommandErrorSet(tables.ResourceTablesFileStore.FileStoreRemove(path))
	}
}
