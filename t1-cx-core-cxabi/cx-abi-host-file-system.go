package cxabi

// CxAbiHostFileSystem holds the files of a host by a number it gives each open file.
// CxAbiHostState checks every gid, position and buffer before it calls one.
type CxAbiHostFileSystem interface {
	// CxAbiHostFileSystemFileOpenFon opens path for access. With created it makes the file or
	// empties it, without it a missing file is an error.
	CxAbiHostFileSystemFileOpenFon(path []byte, access CxAbiOsFileDescriptorAccessCode, created bool) (int64, CxAbiCommandStructErrorCode)
	CxAbiHostFileSystemFileCloseFon(resource int64) CxAbiCommandStructErrorCode
	// CxAbiHostFileSystemFileBytesReadFon fills target from position on. The end of the file
	// gives a smaller count and no error.
	CxAbiHostFileSystemFileBytesReadFon(resource int64, position int64, target []byte) (int64, CxAbiCommandStructErrorCode)
	CxAbiHostFileSystemFileBytesWriteFon(resource int64, position int64, content []byte) (int64, CxAbiCommandStructErrorCode)
	CxAbiHostFileSystemFileBytesAppendFon(resource int64, content []byte) (int64, CxAbiCommandStructErrorCode)
	CxAbiHostFileSystemFileByteCountReadFon(resource int64) (int64, CxAbiCommandStructErrorCode)
	CxAbiHostFileSystemFileRemoveFon(path []byte) CxAbiCommandStructErrorCode
}
