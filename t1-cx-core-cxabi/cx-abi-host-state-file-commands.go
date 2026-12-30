package cxabi

import "math"

// The offsets of the fields that the commands which open a file share.
const (
	fileOpenPathOffset = CxAbiCommandStructOsFileOpenWithReadAccessInputOsFilePathStringGidOffset
	fileOpenFileOffset = CxAbiCommandStructOsFileOpenWithReadAccessOutputOsFileDescriptorOffset
)

func (state *CxAbiHostState) fileOpen(command CxAbiCommandStructBytes, access CxAbiOsFileDescriptorAccessCode, created bool) {
	path, stored := state.cxAbiHostStateStrings.CxAbiStringMngStringBytesFindFof(command.CxAbiCommandStructFieldReadFof(fileOpenPathOffset))
	switch {
	case !stored:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeStringGidInvalid)
		return
	case state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngFullCheckFof():
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeOsFileDescriptorMngFull)
		return
	case state.CxAbiHostStateFileSystem == nil:
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeCommandUnsupported)
		return
	}
	resource, commandError := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileOpenFon(path, access, created)
	if commandError == CxAbiCommandStructErrorCodeNone {
		var descriptor int64
		descriptor, commandError = state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorAddFon(resource, access)
		command.CxAbiCommandStructFieldWriteFon(fileOpenFileOffset, descriptor)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) fileClose(command CxAbiCommandStructBytes) {
	descriptor := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorCloseInputOsFileDescriptorOffset)
	resource, _, open := state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorFindFof(descriptor)
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeOsFileDescriptorInvalid)
		return
	}
	state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorRemoveFon(descriptor)
	command.CxAbiCommandStructErrorCodeWriteFon(state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileCloseFon(resource))
}

// fileBytesRead reads into the byte buffer or the struct in place.
func (state *CxAbiHostState) fileBytesRead(command CxAbiCommandStructBytes, bufferMemory []byte) {
	resource, access, content, commandError := state.fileBytes(command, bufferMemory)
	if commandError == CxAbiCommandStructErrorCodeNone && access != CxAbiOsFileDescriptorAccessCodeRead && access != CxAbiOsFileDescriptorAccessCodeReadWrite {
		commandError = CxAbiCommandStructErrorCodeOsFileDescriptorAccessRefused
	}
	if commandError == CxAbiCommandStructErrorCodeNone {
		var byteCountRead int64
		byteCountRead, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesReadFon(resource, command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileReadFirstByteOffsetFromFileStartOffset), content)
		command.CxAbiCommandStructFieldWriteFon(fileByteCountOutputOffset(command), byteCountRead)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// fileBytesWrite writes the bytes of the byte buffer or the struct in place. A file opened to append
// takes them at its end, with a position of 0.
func (state *CxAbiHostState) fileBytesWrite(command CxAbiCommandStructBytes, bufferMemory []byte) {
	resource, access, content, commandError := state.fileBytes(command, bufferMemory)
	position, byteCountWritten := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorWriteBytesFromByteBufferInputOsFileWriteFirstByteOffsetFromFileStartOffset), int64(0)
	switch {
	case commandError != CxAbiCommandStructErrorCodeNone:
	case access == CxAbiOsFileDescriptorAccessCodeRead:
		commandError = CxAbiCommandStructErrorCodeOsFileDescriptorAccessRefused
	case access == CxAbiOsFileDescriptorAccessCodeAppend && position != 0:
		commandError = CxAbiCommandStructErrorCodeInputOutOfRange
	case access == CxAbiOsFileDescriptorAccessCodeAppend:
		byteCountWritten, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesAppendFon(resource, content)
	default:
		byteCountWritten, commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileBytesWriteFon(resource, position, content)
	}
	command.CxAbiCommandStructFieldWriteFon(fileByteCountOutputOffset(command), byteCountWritten)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

// fileBytes checks the inputs of a command that reads or writes a file, whose descriptor and
// offset are the first two fields, and returns the bytes it names.
func (state *CxAbiHostState) fileBytes(command CxAbiCommandStructBytes, bufferMemory []byte) (int64, CxAbiOsFileDescriptorAccessCode, []byte, CxAbiCommandStructErrorCode) {
	resource, access, open := state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileDescriptorOffset))
	if !open {
		return 0, 0, nil, CxAbiCommandStructErrorCodeOsFileDescriptorInvalid
	}
	content, commandError := state.fileCommandBytes(command, bufferMemory)
	if commandError != CxAbiCommandStructErrorCodeNone {
		return 0, 0, nil, commandError
	}
	if position := command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileReadFirstByteOffsetFromFileStartOffset); position < 0 || position > math.MaxInt64-int64(len(content)) {
		return 0, 0, nil, CxAbiCommandStructErrorCodeInputOutOfRange
	}
	return resource, access, content, CxAbiCommandStructErrorCodeNone
}

// fileCommandBytes returns the part of the byte buffer that command names, or the bytes in
// its struct.
func (state *CxAbiHostState) fileCommandBytes(command CxAbiCommandStructBytes, bufferMemory []byte) ([]byte, CxAbiCommandStructErrorCode) {
	if !command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		return state.cxAbiHostStateBuffers.CxAbiBufferMngBufferBytesFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferGidOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferFirstByteOffsetFromByteBufferStartOffset), command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputOsFileByteCountToReadOffset), bufferMemory)
	}
	content, inside := commandBytes(command, CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileBytesReadOffset, command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructInputOsFileByteCountToReadOffset))
	if !inside {
		return nil, CxAbiCommandStructErrorCodeInputOutOfRange
	}
	return content, CxAbiCommandStructErrorCodeNone
}

// fileByteCountOutputOffset returns the offset of the only output of a command that reads or
// writes a file.
func fileByteCountOutputOffset(command CxAbiCommandStructBytes) int {
	if command.CxAbiCommandStructTypeCodeReadFof().CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
		return CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileByteCountReadOffset
	}
	return CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferOutputOsFileByteCountReadOffset
}

func (state *CxAbiHostState) fileSizeRead(command CxAbiCommandStructBytes) {
	resource, _, open := state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorReadFileByteCountInputOsFileDescriptorOffset))
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeOsFileDescriptorInvalid)
		return
	}
	byteCount, commandError := state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileByteCountReadFon(resource)
	command.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructOsFileDescriptorReadFileByteCountOutputOsFileByteCountOffset, byteCount)
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}

func (state *CxAbiHostState) fileWrittenBytesSync(command CxAbiCommandStructBytes) {
	resource, _, open := state.cxAbiHostStateOsFileDescriptors.CxAbiOsFileDescriptorMngDescriptorFindFof(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileDescriptorSyncWrittenBytesToDiskInputOsFileDescriptorOffset))
	if !open {
		command.CxAbiCommandStructErrorCodeWriteFon(CxAbiCommandStructErrorCodeOsFileDescriptorInvalid)
		return
	}
	command.CxAbiCommandStructErrorCodeWriteFon(state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileWrittenBytesSyncFon(resource))
}

func (state *CxAbiHostState) fileRemove(command CxAbiCommandStructBytes) {
	path, commandError := state.fileSystemPath(command.CxAbiCommandStructFieldReadFof(CxAbiCommandStructOsFileRemoveInputOsFilePathStringGidOffset))
	if commandError == CxAbiCommandStructErrorCodeNone {
		commandError = state.CxAbiHostStateFileSystem.CxAbiHostFileSystemFileRemoveFon(path)
	}
	command.CxAbiCommandStructErrorCodeWriteFon(commandError)
}
