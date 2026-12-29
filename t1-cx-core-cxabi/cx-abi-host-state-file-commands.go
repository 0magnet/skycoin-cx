package cxabi

import "math"

// The offsets of the fields that the commands which open a file share.
const (
	fileOpenPathOffset = CxAbiCommandStructFileReadAccessOpenPathStringGidOffset
	fileOpenFileOffset = CxAbiCommandStructFileReadAccessOpenFileGidOffset
)

func (state *CxAbiHostState) fileOpen(command CxAbiCommandStructBytes, access CxAbiFileAccessCode, created bool) {
	path, stored := state.cxAbiHostStateStrings.CxAbiStringMngStringBytesFindFof(command.CxAbiCommandStructFieldReadFof(fileOpenPathOffset))
	switch {
	case !stored:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeStringGidInvalid)
		return
	case state.cxAbiHostStateFiles.CxAbiFileMngFullCheckFof():
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeFileMngFull)
		return
	case state.CxAbiHostStateFileSystem == nil:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
		return
	}
	resource, commandError := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileOpenFon(path, access, created)
	if commandError == CxAbiCommandStructErrorCodeNone {
		var gid int64
		gid, commandError = state.cxAbiHostStateFiles.CxAbiFileMngFileAddFon(resource, access)
		command.CxAbiCommandStructFieldWriteFon(fileOpenFileOffset, gid)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) fileClose(command CxAbiCommandStructBytes) {
	gid := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileCloseFileGidOffset)
	resource, _, open := state.cxAbiHostStateFiles.CxAbiFileMngFileFindFof(gid)
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeFileGidInvalid)
		return
	}
	state.cxAbiHostStateFiles.CxAbiFileMngFileRemoveFon(gid)
	command.CxAbiCommandStructErrorCodeWriteFon(state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileCloseFon(resource))
}

// fileBytesRead reads into the buffer in place.
func (state *CxAbiHostState) fileBytesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	resource, access, content, commandError := state.fileBytes(command, bufferMemory)
	if commandError == CxAbiCommandStructErrorCodeNone && access != CxAbiFileAccessCodeRead {
		commandError = CxAbiCommandStructErrorCodeFileAccessRefused
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		var byteCountRead int64
		byteCountRead, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesReadFon(resource, command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadFilePositionOffset), content)
		command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileBytesReadByteCountReadOffset, byteCountRead)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// fileBytesWrite writes the bytes of the buffer in place. A file opened to append
// takes them at its end, with a position of 0.
func (state *CxAbiHostState) fileBytesWrite(command CxAbiCommandStructBytes, bufferMemory []byte) {
	resource, access, content, commandError := state.fileBytes(command, bufferMemory)
	position, byteCountWritten := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesWriteFilePositionOffset), int64(0)
	switch {
	case commandError != CxAbiCommandStructErrorCodeNone:
	case access == CxAbiFileAccessCodeRead:
		commandError = CxAbiCommandStructErrorCodeFileAccessRefused
	case access == CxAbiFileAccessCodeAppend && position != 0:
		commandError = CxAbiCommandStructErrorCodeInputOutOfRange
	case access == CxAbiFileAccessCodeAppend:
		byteCountWritten, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesAppendFon(resource, content)
	default:
		byteCountWritten, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesWriteFon(resource, position, content)
	}
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileBytesWriteByteCountWrittenOffset, byteCountWritten)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// fileBytes checks the inputs of file_bytes-read and file_bytes-write, which have the same
// layout, and returns the part of the buffer they name.
func (state *CxAbiHostState) fileBytes(command CxAbiCommandStructBytes, bufferMemory []byte) (int64, CxAbiFileAccessCode, []byte, CxAbiCommandStructErrorCode) {
	resource, access, open := state.cxAbiHostStateFiles.CxAbiFileMngFileFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadFileGidOffset))
	if !open {
		return 0, 0, nil, CxAbiCommandStructErrorCodeFileGidInvalid
	}
	content, commandError := state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadBufferPositionOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadByteCountOffset), bufferMemory)
	if commandError != CxAbiCommandStructErrorCodeNone {
		return 0, 0, nil, commandError
	}
	if position := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileBytesReadFilePositionOffset); position < 0 || position > math.MaxInt64-int64(len(content)) {
		return 0, 0, nil, CxAbiCommandStructErrorCodeInputOutOfRange
	}
	return resource, access, content, CxAbiCommandStructErrorCodeNone
}

func (state *CxAbiHostState) fileSizeRead(command CxAbiCommandStructBytes) {
	resource, _, open := state.cxAbiHostStateFiles.CxAbiFileMngFileFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileByteCountReadFileGidOffset))
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeFileGidInvalid)
		return
	}
	byteCount, commandError := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileByteCountReadFon(resource)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructFileByteCountReadFileByteCountOffset, byteCount)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) fileRemove(command CxAbiCommandStructBytes) {
	path, stored := state.cxAbiHostStateStrings.CxAbiStringMngStringBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructFileRemovePathStringGidOffset))
	switch {
	case !stored:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeStringGidInvalid)
	case state.CxAbiHostStateFileSystem == nil:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
	default:
		command.CxAbiCommandStructErrorCodeWriteFon(state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileRemoveFon(path))
	}
}
