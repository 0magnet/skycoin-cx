package cxabihostoperatingsystem

import (
	"io"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

const fileErrorEndOfFile = 1010

// cxAbiHostOperatingSystemFileSystem is the cxabi.CxAbiHostFileSystem of the provider of a program, the
// one os.Open uses, so the same sandbox applies.
type cxAbiHostOperatingSystemFileSystem struct {
	cxAbiHostOperatingSystemFileSystemProviderOf func() hostcommand.Provider
	cxAbiHostOperatingSystemFileSystemCommand    hostcommand.Command
	cxAbiHostOperatingSystemFileSystemResult     hostcommand.CommandResult
}

func (store *cxAbiHostOperatingSystemFileSystem) commandRun(command hostcommand.Command) cxabi.CxAbiCommandStructErrorCode {
	store.cxAbiHostOperatingSystemFileSystemCommand = command
	store.cxAbiHostOperatingSystemFileSystemProviderOf().ProviderCommandRun(&store.cxAbiHostOperatingSystemFileSystemCommand, &store.cxAbiHostOperatingSystemFileSystemResult)
	return cxabi.CxAbiCommandStructErrorCode(store.cxAbiHostOperatingSystemFileSystemResult.CommandResultCode)
}

// CxAbiHostFileSystemFileOpenFon opens path. The read and write mode creates a missing file, so
// a read only open checks before that there is one.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileOpenFon(path []byte, access cxabi.CxAbiFileAccessCode, created bool) (int64, cxabi.CxAbiCommandStructErrorCode) {
	mode := hostcommand.CommandFileOpenModeRead
	switch {
	case created:
		mode = hostcommand.CommandFileOpenModeCreate
	case access != cxabi.CxAbiFileAccessCodeRead:
		mode = hostcommand.CommandFileOpenModeReadWrite
		resource, commandError := store.CxAbiHostFileSystemFileOpenFon(path, cxabi.CxAbiFileAccessCodeRead, false)
		if commandError == cxabi.CxAbiCommandStructErrorCodeNone {
			commandError = store.CxAbiHostFileSystemFileCloseFon(resource)
		}
		if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
			return 0, commandError
		}
	}
	commandError := store.commandRun(hostcommand.CommandFileOpenMake(path, mode))
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultResource, commandError
}

// CxAbiHostFileSystemFileCloseFon closes an open file.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileCloseFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.CommandFileCloseMake(resource))
}

// CxAbiHostFileSystemFileBytesReadFon reads from position on into target in place.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileBytesReadFon(resource int64, position int64, target []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	if commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, position, io.SeekStart)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return 0, commandError
	}
	read := hostcommand.CommandFileReadMake(resource, int64(len(target)))
	read.CommandTarget = target
	commandError := store.commandRun(read)
	if commandError == fileErrorEndOfFile {
		commandError = cxabi.CxAbiCommandStructErrorCodeNone
	}
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultIntegers[0], commandError
}

// CxAbiHostFileSystemFileBytesWriteFon writes content from position on.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileBytesWriteFon(resource int64, position int64, content []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	return store.bytesWrite(resource, position, io.SeekStart, content)
}

// CxAbiHostFileSystemFileBytesAppendFon writes content at the end of the file.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileBytesAppendFon(resource int64, content []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	return store.bytesWrite(resource, 0, io.SeekEnd, content)
}

func (store *cxAbiHostOperatingSystemFileSystem) bytesWrite(resource int64, position int64, whence int64, content []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	if commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, position, whence)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return 0, commandError
	}
	commandError := store.commandRun(hostcommand.CommandFileWriteMake(resource, content))
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultIntegers[0], commandError
}

// CxAbiHostFileSystemFileByteCountReadFon returns the size of an open file.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileByteCountReadFon(resource int64) (int64, cxabi.CxAbiCommandStructErrorCode) {
	commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, 0, io.SeekEnd))
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultIntegers[0], commandError
}

// CxAbiHostFileSystemFileRemoveFon removes the file at path.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.CommandFileRemoveMake(path))
}

// CxAbiHostFileSystemFileBytesSyncFon returns when the written bytes are on the disk.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileBytesSyncFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.CommandFileSyncMake(resource))
}

// CxAbiHostFileSystemDirectoryTreeCreateFon makes the directory and each missing one above it.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryTreeCreateFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.CommandDirectoryTreeCreateMake(path))
}

// CxAbiHostFileSystemDirectoryTreeRemoveFon removes path and everything below it.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryTreeRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.CommandDirectoryTreeRemoveMake(path))
}

// CxAbiHostFileSystemDirectoryEntriesReadFof returns the sorted names of the entries.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryEntriesReadFof(path []byte) ([]byte, cxabi.CxAbiCommandStructErrorCode) {
	commandError := store.commandRun(hostcommand.CommandDirectoryEntriesReadMake(path))
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultBytes, commandError
}

// CxAbiHostFileSystemDirectoryWorkingPathReadFof returns the working directory of cx.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryWorkingPathReadFof() []byte {
	store.commandRun(hostcommand.CommandWorkingDirectoryReadMake())
	return store.cxAbiHostOperatingSystemFileSystemResult.CommandResultBytes
}
