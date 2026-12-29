package cxabihostcommandoutputfile

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// bufferBytesWrittenCountOffset returns the offset of the output that counts the bytes a
// command wrote into a buffer, 0 for a command that writes none. They follow its entry.
func bufferBytesWrittenCountOffset(commandType cxabi.CxAbiCommandStructTypeCode) int {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeFileBytesRead:
		return cxabi.CxAbiCommandStructFileBytesReadByteCountReadOffset
	case cxabi.CxAbiCommandStructTypeCodeFileDirectoryEntriesRead:
		return cxabi.CxAbiCommandStructFileDirectoryEntriesReadByteCountWrittenOffset
	case cxabi.CxAbiCommandStructTypeCodeFileDirectoryWorkingPathRead:
		return cxabi.CxAbiCommandStructFileDirectoryWorkingPathReadByteCountWrittenOffset
	}
	return 0
}

// bufferGidOffset returns the offset of the buffer_gid of a command that names a buffer
// part. Its buffer_position is the next field.
func bufferGidOffset(commandType cxabi.CxAbiCommandStructTypeCode) int {
	switch commandType {
	case cxabi.CxAbiCommandStructTypeCodeFileDirectoryEntriesRead:
		return cxabi.CxAbiCommandStructFileDirectoryEntriesReadBufferGidOffset
	case cxabi.CxAbiCommandStructTypeCodeFileDirectoryWorkingPathRead:
		return cxabi.CxAbiCommandStructFileDirectoryWorkingPathReadBufferGidOffset
	}
	return cxabi.CxAbiCommandStructFileBytesReadBufferGidOffset
}
