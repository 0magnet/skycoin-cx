package hostcommand

// HostCommandExecutor runs commands against one host, docs/Sandbox.md section 5. A
// host opcode fills a HostCommand it keeps, hands it to the provider bound to
// the program and reads the result. A recorder wraps a provider and a replay
// provider answers from a record, and the opcode cannot tell them apart.
type HostCommandExecutor interface {
	// HostCommandExecutorCommandClassReadFof returns the class a command of kind has on this
	// provider, which tells a recorder whether to keep its result or its
	// hash. A file kind is host state on the OS backing and pure on the
	// ram disk.
	HostCommandExecutorCommandClassReadFof(kind HostCommandTypeCode) HostCommandClass
	// HostCommandExecutorCommandExecuteFon runs command and sets every field of result.
	// HostCommandResultBytes may point into the provider and stays valid only
	// until the next command.
	HostCommandExecutorCommandExecuteFon(command *HostCommand, result *HostCommandResult)
}

// The modes of HostCommandTypeCodeFileOpen, its HostCommandIntegers[0]. They are fixed
// numbers because the os.O_* flags differ between hosts.
const (
	// HostCommandFileOpenModeRead opens an existing file for reading.
	HostCommandFileOpenModeRead int64 = 1
	// HostCommandFileOpenModeCreate opens for reading and writing, creating the
	// file or emptying it.
	HostCommandFileOpenModeCreate int64 = 2
	// HostCommandFileOpenModeReadWrite opens for reading and writing, creating
	// the file or keeping its content.
	HostCommandFileOpenModeReadWrite int64 = 3
)

// HostCommandFileOpenMakeFof opens the program path for the mode. The result
// resource is the file handle.
func HostCommandFileOpenMakeFof(path []byte, mode int64) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileOpen, HostCommandIntegers: [HostCommandIntegerCount]int64{mode}, HostCommandBytes: path}
}

// HostCommandFileCloseMakeFof closes the file handle resource.
func HostCommandFileCloseMakeFof(resource int64) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileClose, HostCommandResource: resource}
}

// HostCommandFileReadMakeFof reads exactly count bytes from the file handle resource
// into the result bytes. Fewer bytes fail, with the bytes read kept.
func HostCommandFileReadMakeFof(resource int64, count int64) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileRead, HostCommandResource: resource, HostCommandIntegers: [HostCommandIntegerCount]int64{count}}
}

// HostCommandFileReadWholeMakeFof reads the whole file at the program path into
// the result bytes, without a file handle.
func HostCommandFileReadWholeMakeFof(path []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileRead, HostCommandBytes: path}
}

// HostCommandFileWriteMakeFof writes content to the file handle resource. The result
// integer 0 is the count written.
func HostCommandFileWriteMakeFof(resource int64, content []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileWrite, HostCommandResource: resource, HostCommandBytes: content}
}

// HostCommandFileReadAtOffsetMakeFof reads from offset of the file handle resource
// into target, whose length is the count. Fewer bytes fail, with the bytes read kept.
func HostCommandFileReadAtOffsetMakeFof(resource int64, offset int64, target []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileReadAtOffset, HostCommandResource: resource, HostCommandIntegers: [HostCommandIntegerCount]int64{int64(len(target)), offset}, HostCommandTarget: target}
}

// HostCommandFileWriteAtOffsetMakeFof writes content at offset of the file handle resource. The
// result integer 0 is the count written.
func HostCommandFileWriteAtOffsetMakeFof(resource int64, offset int64, content []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileWriteAtOffset, HostCommandResource: resource, HostCommandIntegers: [HostCommandIntegerCount]int64{offset}, HostCommandBytes: content}
}

// HostCommandFileSeekMakeFof moves the file handle resource to offset from whence, the
// io.Seek* number. The result integer 0 is the new offset.
func HostCommandFileSeekMakeFof(resource int64, offset int64, whence int64) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileSeek, HostCommandResource: resource, HostCommandIntegers: [HostCommandIntegerCount]int64{offset, whence}}
}

// HostCommandFileSyncMakeFof commits the writes of the file handle resource.
func HostCommandFileSyncMakeFof(resource int64) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileSync, HostCommandResource: resource}
}

// HostCommandFileRemoveMakeFof removes the file or empty directory at the program
// path.
func HostCommandFileRemoveMakeFof(path []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileRemove, HostCommandBytes: path}
}

// HostCommandDirectoryTreeCreateMakeFof creates the directory at the program path
// and the missing directories above it.
func HostCommandDirectoryTreeCreateMakeFof(path []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeDirectoryTreeCreate, HostCommandBytes: path}
}

// HostCommandDirectoryTreeRemoveMakeFof removes the program path and everything
// below it.
func HostCommandDirectoryTreeRemoveMakeFof(path []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeDirectoryTreeRemove, HostCommandBytes: path}
}

// HostCommandDirectoryEntriesReadMakeFof lists the directory at the program path.
// The result bytes are the sorted names, one per line, a directory name
// ending in '/'.
func HostCommandDirectoryEntriesReadMakeFof(path []byte) HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeDirectoryEntriesRead, HostCommandBytes: path}
}

// HostCommandWorkingDirectoryReadMakeFof reads the working directory of the
// backing into the result bytes, empty for the ram disk.
func HostCommandWorkingDirectoryReadMakeFof() HostCommand {
	return HostCommand{HostCommandTypeCode: HostCommandTypeCodeWorkingDirectoryRead}
}
