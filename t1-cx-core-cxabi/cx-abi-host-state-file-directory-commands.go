package cxabi

import "bytes"

// fileSystemPath returns the string gid as a path for the file system of the host.
func (state *CxAbiHostState) fileSystemPath(gid int64) ([]byte, CxAbiCommandStructErrorCode) {
	path, stored := state.cxAbiHostStateStrings.CxAbiStringMngStringBytesFindFof(gid)
	switch {
	case !stored:
		return nil, CxAbiCommandStructErrorCodeStringGidInvalid
	case state.CxAbiHostStateFileSystem == nil:
		return nil, CxAbiCommandStructErrorCodeCommandUnsupported
	}
	return path, CxAbiCommandStructErrorCodeNone
}

func (state *CxAbiHostState) fileBytesSync(command CxAbiCommandStructBytes) {
	resource, _, open := state.cxAbiHostStateFiles.CxAbiFileMngFileFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesSyncFileGidOffset))
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeFileGidInvalid)
		return
	}
	command.CxAbiCommandStructErrorCodeWriteFon(state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesSyncFon(resource))
}

func (state *CxAbiHostState) fileDirectoryTreeCreate(command CxAbiCommandStructBytes) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryTreeCreatePathStringGidOffset))
	if commandError == CxAbiCommandStructErrorCodeNone {
		commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryTreeCreateFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) fileDirectoryTreeRemove(command CxAbiCommandStructBytes) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryTreeRemovePathStringGidOffset))
	if commandError == CxAbiCommandStructErrorCodeNone {
		commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryTreeRemoveFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// fileDirectoryEntriesRead writes as many whole entries as the buffer part holds, and
// entry_count is always all of them.
func (state *CxAbiHostState) fileDirectoryEntriesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryEntriesReadPathStringGidOffset))
	var target, entries []byte
	if commandError == CxAbiCommandStructErrorCodeNone {
		target, commandError = state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryEntriesReadBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryEntriesReadBufferPositionOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryEntriesReadByteCountOffset), bufferMemory)
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		entries, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryEntriesReadFof(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
	if commandError != CxAbiCommandStructErrorCodeNone {
		return
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileDirectoryEntriesReadEntryCountOffset, int64(bytes.Count(entries, []byte{'\n'})))
	if len(entries) > len(target) {
		entries = entries[:bytes.LastIndexByte(entries[:len(target)], '\n')+1]
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileDirectoryEntriesReadByteCountWrittenOffset, int64(copy(target, entries)))
}

// fileDirectoryWorkingPathRead writes the start of a path that is longer than the buffer
// part, and path_byte_count is always the whole length.
func (state *CxAbiHostState) fileDirectoryWorkingPathRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	target, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryWorkingPathReadBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryWorkingPathReadBufferPositionOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileDirectoryWorkingPathReadByteCountOffset), bufferMemory)
	if commandError == CxAbiCommandStructErrorCodeNone && state.CxAbiHostStateFileSystem == nil {
		commandError = CxAbiCommandStructErrorCodeCommandUnsupported
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		path := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryWorkingPathReadFof()
		command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileDirectoryWorkingPathReadByteCountWrittenOffset, int64(copy(target, path)))
		command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileDirectoryWorkingPathReadPathByteCountOffset, int64(len(path)))
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
