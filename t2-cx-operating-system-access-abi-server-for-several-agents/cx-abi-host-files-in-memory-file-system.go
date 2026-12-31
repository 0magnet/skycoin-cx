package cxabihostserver

import (
	"errors"
	"io"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiHostFilesInMemoryFileSystem is the cxabi.CxAbiHostFileSystem over a file system in memory. Paths
// have the rules of sys/os, and errors the numbers of sandbox.FileErrorCode.
type cxAbiHostFilesInMemoryFileSystem struct {
	cxAbiHostFilesInMemoryFileSystemFileSystem *sandbox.FileSystemMemory
	cxAbiHostFilesInMemoryFileSystemFiles      filetable.FileTable
}

func fileErrorCommandError(fileError *sandbox.FileError) cxabi.CxAbiCommandStructErrorCode {
	if fileError == nil {
		return cxabi.CxAbiCommandStructErrorCodeNone
	}
	return cxabi.CxAbiCommandStructErrorCode(fileError.FileErrorCode)
}

func errorCommandError(operation sandbox.FileOperationCode, err error) cxabi.CxAbiCommandStructErrorCode {
	if err == nil {
		return cxabi.CxAbiCommandStructErrorCodeNone
	}
	return fileErrorCommandError(sandbox.FileErrorWrap(operation, "", err))
}

// CxAbiHostFileSystemFileOpenFon opens path. The read and write mode creates a missing file, so
// a read only open checks before that there is one.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileOpenFon(path []byte, access cxabi.CxAbiOsFileDescriptorAccessCode, created bool) (int64, cxabi.CxAbiCommandStructErrorCode) {
	programPath, fileError := sandbox.CxProgramFilePathInBufferMakeFon(nil, path)
	if fileError != nil {
		return 0, fileErrorCommandError(fileError)
	}
	var file filetable.HostOpenFile
	if created {
		file, fileError = sandbox.FileCreate(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	} else {
		file, fileError = sandbox.FileOpen(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	}
	if fileError == nil && !created && access != cxabi.CxAbiOsFileDescriptorAccessCodeRead {
		if err := file.Close(); err != nil {
			return 0, errorCommandError(sandbox.FileOperationOpenReadWrite, err)
		}
		file, fileError = sandbox.FileOpenReadWrite(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	}
	if fileError != nil {
		return 0, fileErrorCommandError(fileError)
	}
	return int64(store.cxAbiHostFilesInMemoryFileSystemFiles.FileIndexTake(file)), cxabi.CxAbiCommandStructErrorCodeNone
}

// CxAbiHostFileSystemFileCloseFon closes an open file.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileCloseFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	if !store.cxAbiHostFilesInMemoryFileSystemFiles.FileClose(int32(resource)) {
		return cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	return cxabi.CxAbiCommandStructErrorCodeNone
}

// CxAbiHostFileSystemFileBytesReadFon reads from position on into target in place.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileBytesReadFon(resource int64, position int64, target []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	file := store.cxAbiHostFilesInMemoryFileSystemFiles.FileGet(int32(resource))
	if file == nil {
		return 0, cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	byteCount, err := file.ReadAt(target, position)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return int64(byteCount), errorCommandError(sandbox.FileOperationRead, err)
}

// CxAbiHostFileSystemFileBytesWriteFon writes content from position on.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileBytesWriteFon(resource int64, position int64, content []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	file := store.cxAbiHostFilesInMemoryFileSystemFiles.FileGet(int32(resource))
	if file == nil {
		return 0, cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	byteCount, err := file.WriteAt(content, position)
	return int64(byteCount), errorCommandError(sandbox.FileOperationWrite, err)
}

// CxAbiHostFileSystemFileBytesAppendFon writes content at the end of the file.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileBytesAppendFon(resource int64, content []byte) (int64, cxabi.CxAbiCommandStructErrorCode) {
	file := store.cxAbiHostFilesInMemoryFileSystemFiles.FileGet(int32(resource))
	if file == nil {
		return 0, cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		return 0, errorCommandError(sandbox.FileOperationWrite, err)
	}
	byteCount, err := file.Write(content)
	return int64(byteCount), errorCommandError(sandbox.FileOperationWrite, err)
}

// CxAbiHostFileSystemFileByteCountReadFon returns the size of an open file.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileByteCountReadFon(resource int64) (int64, cxabi.CxAbiCommandStructErrorCode) {
	file := store.cxAbiHostFilesInMemoryFileSystemFiles.FileGet(int32(resource))
	if file == nil {
		return 0, cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	byteCount, err := file.Seek(0, io.SeekEnd)
	return byteCount, errorCommandError(sandbox.FileOperationRead, err)
}

// CxAbiHostFileSystemFileRemoveFon removes the file or empty directory at path.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	programPath, fileError := sandbox.CxProgramFilePathInBufferMakeFon(nil, path)
	if fileError == nil {
		fileError = sandbox.FileRemove(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	}
	return fileErrorCommandError(fileError)
}

// CxAbiHostFileSystemFileWrittenBytesSyncFon only checks the file, as memory has no disk.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemFileWrittenBytesSyncFon(resource int64) cxabi.CxAbiCommandStructErrorCode {
	file := store.cxAbiHostFilesInMemoryFileSystemFiles.FileGet(int32(resource))
	if file == nil {
		return cxabi.CxAbiCommandStructErrorCode(sandbox.FileErrorCodeResourceNotOpen)
	}
	return errorCommandError(sandbox.FileOperationWrite, file.Sync())
}

// CxAbiHostFileSystemDirectoryTreeCreateFon makes the directory and each missing one above it.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemDirectoryTreeCreateFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	programPath, fileError := sandbox.CxProgramFilePathInBufferMakeFon(nil, path)
	if fileError == nil {
		fileError = sandbox.DirectoryCreate(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	}
	return fileErrorCommandError(fileError)
}

// CxAbiHostFileSystemDirectoryTreeRemoveFon removes path and everything below it.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemDirectoryTreeRemoveFon(path []byte) cxabi.CxAbiCommandStructErrorCode {
	programPath, fileError := sandbox.CxProgramFilePathInBufferMakeFon(nil, path)
	if fileError == nil {
		fileError = sandbox.DirectoryRemove(store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	}
	return fileErrorCommandError(fileError)
}

// CxAbiHostFileSystemDirectoryEntryNamesReadFon returns the sorted names of the entries.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemDirectoryEntryNamesReadFon(path []byte) ([]byte, cxabi.CxAbiCommandStructErrorCode) {
	programPath, fileError := sandbox.CxProgramFilePathInBufferMakeFon(nil, path)
	if fileError != nil {
		return nil, fileErrorCommandError(fileError)
	}
	entries, fileError := sandbox.DirectoryList(nil, store.cxAbiHostFilesInMemoryFileSystemFileSystem, programPath)
	return entries, fileErrorCommandError(fileError)
}

// CxAbiHostFileSystemWorkingDirectoryPathReadFon returns no path, as the files of memory lie in no
// directory of the computer.
func (store *cxAbiHostFilesInMemoryFileSystem) CxAbiHostFileSystemWorkingDirectoryPathReadFon() []byte {
	return nil
}
