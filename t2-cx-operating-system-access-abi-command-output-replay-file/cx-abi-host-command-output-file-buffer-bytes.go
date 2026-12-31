package cxabihostcommandoutputfile

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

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
	case cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer:
		return cxabi.CxAbiCommandStructStandardInputReadBytesToByteBufferOutputStandardInputByteCountReadOffset
	case cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct:
		return cxabi.CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputByteCountReadOffset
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
	case cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToByteBuffer:
		return cxabi.CxAbiCommandStructStandardInputReadBytesToByteBufferInputByteBufferGidOffset
	}
	return cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToByteBufferInputByteBufferGidOffset
}

// hostBytesInStructOffset returns the offset of the bytes that a command read from outside to
// its struct, 0 for one that reads them to a byte buffer.
func hostBytesInStructOffset(commandType cxabi.CxAbiCommandStructTypeCode) int {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct:
		return cxabi.CxAbiCommandStructOsFileDescriptorReadBytesToCommandStructOutputOsFileBytesReadOffset
	case cxabi.CxAbiCommandStructTypeCodeStandardInputReadBytesToCommandStruct:
		return cxabi.CxAbiCommandStructStandardInputReadBytesToCommandStructOutputStandardInputBytesReadOffset
	}
	return 0
}
