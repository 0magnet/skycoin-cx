package cxabi

import "bytes"

// fileSystemPath returns the string of gid as a path for the file system of the host.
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

func (state *CxAbiHostState) directoryTreeCreate(command CxAbiCommandStructBytes) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryTreeCreateInputOsDirectoryPathStringGidOffset))
	if commandError == CxAbiCommandStructErrorCodeNone {
		commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryTreeCreateFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) directoryTreeRemove(command CxAbiCommandStructBytes) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryTreeRemoveInputOsDirectoryPathStringGidOffset))
	if commandError == CxAbiCommandStructErrorCodeNone {
		commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryTreeRemoveFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// directoryEntryNamesRead writes as many whole names as the part of the byte buffer holds.
// The count of entries is always that of the directory.
func (state *CxAbiHostState) directoryEntryNamesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputOsDirectoryPathStringGidOffset))
	var target, names []byte
	if commandError == CxAbiCommandStructErrorCodeNone {
		target, commandError = state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputByteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputOsDirectoryEntryNamesByteCountToReadOffset), bufferMemory)
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		names, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemDirectoryEntryNamesReadFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
	if commandError != CxAbiCommandStructErrorCodeNone {
		return
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferOutputOsDirectoryEntryCountOffset, int64(bytes.Count(names, []byte{'\n'})))
	if len(names) > len(target) {
		names = names[:bytes.LastIndexByte(names[:len(target)], '\n')+1]
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferOutputOsDirectoryEntryNamesByteCountReadOffset, int64(copy(target, names)))
}

// workingDirectoryPathRead writes the start of a path that is longer than the part of the
// byte buffer. The first output is always the byte count of the whole path.
func (state *CxAbiHostState) workingDirectoryPathRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	target, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputByteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputOsWorkingDirectoryPathByteCountToReadOffset), bufferMemory)
	if commandError == CxAbiCommandStructErrorCodeNone && state.CxAbiHostStateFileSystem == nil {
		commandError = CxAbiCommandStructErrorCodeCommandUnsupported
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		path := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemWorkingDirectoryPathReadFon()
		command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferOutputOsWorkingDirectoryPathByteCountReadOffset, int64(copy(target, path)))
		command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferOutputOsWorkingDirectoryPathByteCountOffset, int64(len(path)))
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
