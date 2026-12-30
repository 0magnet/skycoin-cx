package cxabihostcommandoutputfile

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// hostBytesReadCountOffset returns the offset of the output that counts the bytes a
// command read from outside, 0 for a command that reads none. They follow its entry.
func hostBytesReadCountOffset(commandType cxabi.CxAbiCommandStructTypeCode) int {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer:
		return cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferOutputOsFileByteCountReadOffset
	case cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct:
		return cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileByteCountReadOffset
	case cxabi.CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer:
		return cxabi.CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferOutputOsDirectoryEntryNamesByteCountReadOffset
	case cxabi.CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer:
		return cxabi.CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferOutputOsWorkingDirectoryPathByteCountReadOffset
	}
	return 0
}

// bufferGidOffset returns the offset of the gid of the byte buffer that a command names. The
// offset of the first byte in that buffer is the next field.
func bufferGidOffset(commandType cxabi.CxAbiCommandStructTypeCode) int {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer:
		return cxabi.CxAbiCommandStructOsDirectoryReadEntryNamesToByteBufferInputByteBufferGidOffset
	case cxabi.CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer:
		return cxabi.CxAbiCommandStructOsWorkingDirectoryReadPathToByteBufferInputByteBufferGidOffset
	}
	return cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferGidOffset
}
