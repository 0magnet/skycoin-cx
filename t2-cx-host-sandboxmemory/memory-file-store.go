package sandboxmemory

import (
	"errors"
	"io"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// memoryFileStore is the hostabi.FileStore over a file system in memory. Paths
// have the rules of sys/os, and errors the numbers of sandbox.FileErrorCode.
type memoryFileStore struct {
	memoryFileStoreFileSystem *sandbox.FileSystemMemory
	memoryFileStoreFiles      filetable.FileTable
}

func fileErrorCommandError(fileError *sandbox.FileError) hostabi.CommandError {
	if fileError == nil {
		return hostabi.CommandErrorNone
	}
	return hostabi.CommandError(fileError.FileErrorCode)
}

func errorCommandError(operation sandbox.FileOperationCode, err error) hostabi.CommandError {
	if err == nil {
		return hostabi.CommandErrorNone
	}
	return fileErrorCommandError(sandbox.FileErrorWrap(operation, "", err))
}

// FileStoreOpen opens path. The read and write mode creates a missing file, so
// a read only open checks before that there is one.
func (store *memoryFileStore) FileStoreOpen(path []byte, access hostabi.FileAccess, created bool) (int64, hostabi.CommandError) {
	programPath, fileError := sandbox.PathClean(nil, path)
	if fileError != nil {
		return 0, fileErrorCommandError(fileError)
	}
	var file filetable.File
	if created {
		file, fileError = sandbox.FileCreate(store.memoryFileStoreFileSystem, programPath)
	} else {
		file, fileError = sandbox.FileOpen(store.memoryFileStoreFileSystem, programPath)
	}
	if fileError == nil && !created && access != hostabi.FileAccessRead {
		if err := file.Close(); err != nil {
			return 0, errorCommandError(sandbox.FileOperationOpenReadWrite, err)
		}
		file, fileError = sandbox.FileOpenReadWrite(store.memoryFileStoreFileSystem, programPath)
	}
	if fileError != nil {
		return 0, fileErrorCommandError(fileError)
	}
	return int64(store.memoryFileStoreFiles.FileIndexTake(file)), hostabi.CommandErrorNone
}

// FileStoreClose closes an open file.
func (store *memoryFileStore) FileStoreClose(resource int64) hostabi.CommandError {
	if !store.memoryFileStoreFiles.FileClose(int32(resource)) {
		return hostabi.CommandError(sandbox.FileErrorCodeResourceNotOpen)
	}
	return hostabi.CommandErrorNone
}

// FileStoreBytesRead reads from position on into target in place.
func (store *memoryFileStore) FileStoreBytesRead(resource int64, position int64, target []byte) (int64, hostabi.CommandError) {
	file, commandError := store.fileAt(resource, position, io.SeekStart)
	if commandError != hostabi.CommandErrorNone {
		return 0, commandError
	}
	byteCount, err := io.ReadFull(file, target)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		err = nil
	}
	return int64(byteCount), errorCommandError(sandbox.FileOperationRead, err)
}

// FileStoreBytesWrite writes content from position on.
func (store *memoryFileStore) FileStoreBytesWrite(resource int64, position int64, content []byte) (int64, hostabi.CommandError) {
	return store.bytesWrite(resource, position, io.SeekStart, content)
}

// FileStoreBytesAppend writes content at the end of the file.
func (store *memoryFileStore) FileStoreBytesAppend(resource int64, content []byte) (int64, hostabi.CommandError) {
	return store.bytesWrite(resource, 0, io.SeekEnd, content)
}

func (store *memoryFileStore) bytesWrite(resource int64, position int64, whence int, content []byte) (int64, hostabi.CommandError) {
	file, commandError := store.fileAt(resource, position, whence)
	if commandError != hostabi.CommandErrorNone {
		return 0, commandError
	}
	byteCount, err := file.Write(content)
	return int64(byteCount), errorCommandError(sandbox.FileOperationWrite, err)
}

// FileStoreByteCountRead returns the size of an open file.
func (store *memoryFileStore) FileStoreByteCountRead(resource int64) (int64, hostabi.CommandError) {
	file := store.memoryFileStoreFiles.FileGet(int32(resource))
	if file == nil {
		return 0, hostabi.CommandError(sandbox.FileErrorCodeResourceNotOpen)
	}
	byteCount, err := file.Seek(0, io.SeekEnd)
	return byteCount, errorCommandError(sandbox.FileOperationRead, err)
}

// FileStoreRemove removes the file or empty directory at path.
func (store *memoryFileStore) FileStoreRemove(path []byte) hostabi.CommandError {
	programPath, fileError := sandbox.PathClean(nil, path)
	if fileError == nil {
		fileError = sandbox.FileRemove(store.memoryFileStoreFileSystem, programPath)
	}
	return fileErrorCommandError(fileError)
}

// fileAt returns the open file of resource, moved to position from whence.
func (store *memoryFileStore) fileAt(resource int64, position int64, whence int) (filetable.File, hostabi.CommandError) {
	file := store.memoryFileStoreFiles.FileGet(int32(resource))
	if file == nil {
		return nil, hostabi.CommandError(sandbox.FileErrorCodeResourceNotOpen)
	}
	_, err := file.Seek(position, whence)
	return file, errorCommandError(sandbox.FileOperationRead, err)
}
