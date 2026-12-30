package cxabihostoperatingsystem

import (
	"io"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

const fileErrorEndOfFile = 1010

// cxAbiHostOperatingSystemFileSystem is the cxabi.CxAbiHostFileSystem of the provider of a program, the
// one os.FileWithReadAccessOpenFon uses, so the same sandbox applies.
type cxAbiHostOperatingSystemFileSystem struct {
	cxAbiHostOperatingSystemFileSystemProviderOf func() hostcommand.HostCommandExecutor
	cxAbiHostOperatingSystemFileSystemCommand    hostcommand.HostCommand
	cxAbiHostOperatingSystemFileSystemResult     hostcommand.HostCommandResult
}

func (store *cxAbiHostOperatingSystemFileSystem) commandRun(command hostcommand.HostCommand) cxabi.CxAbiCommandStructErrorCode {
	store.cxAbiHostOperatingSystemFileSystemCommand = command
	store.cxAbiHostOperatingSystemFileSystemProviderOf().HostCommandExecutorCommandExecuteFon(&store.cxAbiHostOperatingSystemFileSystemCommand, &store.cxAbiHostOperatingSystemFileSystemResult)
	return cxabi.CxAbiCommandStructErrorCode(store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultCode)
}

// CxAbiHostFileSystemFileOpenFon opens path. The read and write mode creates a missing file, so
// a read only open checks before that there is one.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileOpenFon(path []byte, access cxabi.CxAbiOsFileDescriptorAccessCode, created bool) (int64, cxabi.CxAbiCommandStructErrorCode) {
	mode := hostcommand.HostCommandFileOpenModeRead
	switch {
	case created:
		mode = hostcommand.HostCommandFileOpenModeCreate
	case access != cxabi.CxAbiOsFileDescriptorAccessCodeRead:
		mode = hostcommand.HostCommandFileOpenModeReadWrite
		resource, commandError := store.CxAbiHostFileSystemFileOpenFon(path, cxabi.CxAbiOsFileDescriptorAccessCodeRead, false)
		if commandError == cxabi.CxAbiCommandStructErrorCodeNone {
			commandError = store.CxAbiHostFileSystemFileCloseFon(resource)
		}
		if commandError != cxabi.CxAbiCommandStructErrorCodeNone {
			return 0, commandError
		}
	}
	commandError := store.commandRun(hostcommand.HostCommandFileOpenMakeFof(path, mode))
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultResource, commandError
}

// CxAbiHostFileSystemFileCloseFon closes an open file.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileCloseFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.HostCommandFileCloseMakeFof(resource))
}

// CxAbiHostFileSystemFileBytesReadFon reads from position on into target in place.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileBytesReadFon(resource int64, position int64, target []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	if commandError := store.commandRun(hostcommand.HostCommandFileSeekMakeFof(resource, position, io.SeekStart)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return 0, commandError
	}
	read := hostcommand.HostCommandFileReadMakeFof(resource, int64(len(target)))
	read.HostCommandTarget = target
	commandError := store.commandRun(read)
	if commandError == fileErrorEndOfFile {
		commandError = cxabi.CxAbiCommandStructErrorCodeNone
	}
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultIntegers[0], commandError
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
	if commandError := store.commandRun(hostcommand.HostCommandFileSeekMakeFof(resource, position, whence)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		return 0, commandError
	}
	commandError := store.commandRun(hostcommand.HostCommandFileWriteMakeFof(resource, content))
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultIntegers[0], commandError
}

// CxAbiHostFileSystemFileByteCountReadFon returns the size of an open file.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileByteCountReadFon(resource int64) (int64, cxabi.CxAbiCommandStructErrorCode) {
	commandError := store.commandRun(hostcommand.HostCommandFileSeekMakeFof(resource, 0, io.SeekEnd))
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultIntegers[0], commandError
}

// CxAbiHostFileSystemFileRemoveFon removes the file at path.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.HostCommandFileRemoveMakeFof(path))
}

// CxAbiHostFileSystemFileWrittenBytesSyncFon returns when the written bytes are on the disk.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemFileWrittenBytesSyncFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.HostCommandFileSyncMakeFof(resource))
}

// CxAbiHostFileSystemDirectoryTreeCreateFon makes the directory and each missing one above it.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryTreeCreateFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.HostCommandDirectoryTreeCreateMakeFof(path))
}

// CxAbiHostFileSystemDirectoryTreeRemoveFon removes path and everything below it.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryTreeRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	return store.commandRun(hostcommand.HostCommandDirectoryTreeRemoveMakeFof(path))
}

// CxAbiHostFileSystemDirectoryEntryNamesReadFon returns the sorted names of the entries.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemDirectoryEntryNamesReadFon(path []byte) ([]byte, cxabi.CxAbiCommandStructErrorCode) {
	commandError := store.commandRun(hostcommand.HostCommandDirectoryEntriesReadMakeFof(path))
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultBytes, commandError
}

// CxAbiHostFileSystemWorkingDirectoryPathReadFon returns the working directory of cx.
func (store *cxAbiHostOperatingSystemFileSystem) CxAbiHostFileSystemWorkingDirectoryPathReadFon() []byte {
	store.commandRun(hostcommand.HostCommandWorkingDirectoryReadMakeFof())
	return store.cxAbiHostOperatingSystemFileSystemResult.HostCommandResultBytes
}
