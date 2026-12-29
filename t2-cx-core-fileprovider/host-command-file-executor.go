// Package fileprovider runs the file commands of hostcommand on a
// sandbox.FileSystem, the host and memory providers of docs/Sandbox.md
// section 5 for the file kinds. The open files of a program are kept by index
// in its HostCommandFileExecutorState, which the old loop and the vm share.
package fileprovider

import (
	"errors"
	"io"
	"math"
	"unsafe"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// fileSystemProviderReadKeep is the largest read buffer the provider keeps
// for the next read. A larger read gets a buffer of its own.
const fileSystemProviderReadKeep = 1 << 16

// HostCommandFileExecutor runs the file kinds on HostCommandFileExecutorFileSystem,
// any backing: os, memory or localstorage. A nil file system fails every
// path command with FileErrorCodeSandboxRootMissing, as the file opcodes
// did before commands. The zero value is ready to use.
type HostCommandFileExecutor struct {
	HostCommandFileExecutorFileSystem sandbox.FileSystem
	// HostCommandFileExecutorFiles holds the open files and the file log of the
	// program. Nil keeps them in the provider.
	HostCommandFileExecutorFiles    *HostCommandFileExecutorState
	hostCommandFileExecutorFilesOwn HostCommandFileExecutorState
	// fileSystemProviderPath holds the path PathClean checks again, sized
	// once for the longest path so it never grows.
	hostCommandFileExecutorPath []byte
	hostCommandFileExecutorRead []byte
	hostCommandFileExecutorList []byte
}

// HostCommandFileExecutorMakeFof returns a provider over fileSystem.
func HostCommandFileExecutorMakeFof(fileSystem sandbox.FileSystem) *HostCommandFileExecutor {
	return &HostCommandFileExecutor{HostCommandFileExecutorFileSystem: fileSystem}
}

// fileSystemProviderFilesOf returns the open files and the file log of the
// program of provider.
func (provider *HostCommandFileExecutor) fileSystemProviderFilesOf() *HostCommandFileExecutorState {
	if provider.HostCommandFileExecutorFiles != nil {
		return provider.HostCommandFileExecutorFiles
	}
	return &provider.hostCommandFileExecutorFilesOwn
}

// HostCommandExecutorCommandClassReadFof returns pure for the file kinds on the ram disk and
// without a backing, whose results follow from the run, and the class of
// HostCommandTypeTable, host state for the file kinds, otherwise.
func (provider *HostCommandFileExecutor) HostCommandExecutorCommandClassReadFof(kind hostcommand.HostCommandTypeCode) hostcommand.HostCommandClass {
	row, found := hostcommand.HostCommandTypeTableRowFindFof(kind)
	if !found {
		return hostcommand.HostCommandClassExternal
	}
	if row.HostCommandTypeTableRowGroup == hostcommand.HostCommandGroupFile {
		switch provider.HostCommandFileExecutorFileSystem.(type) {
		case nil, *sandbox.FileSystemMemory:
			return hostcommand.HostCommandClassPure
		}
	}
	return row.HostCommandTypeTableRowClass
}

// HostCommandExecutorCommandExecuteFon runs one file command. A kind outside the file group
// fails with FileErrorCodeCommandInvalid.
func (provider *HostCommandFileExecutor) HostCommandExecutorCommandExecuteFon(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	*commandResult = hostcommand.HostCommandResult{}
	switch command.HostCommandTypeCode {
	case hostcommand.HostCommandTypeCodeFileOpen:
		provider.fileOpen(command, commandResult)
	case hostcommand.HostCommandTypeCodeFileClose:
		index, file := provider.fileSystemProviderFileOf(command.HostCommandResource)
		switch {
		case file == nil:
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeResourceNotOpen)
		case !provider.fileSystemProviderFilesOf().HostCommandFileExecutorStateTable.FileClose(index):
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeFileSystemCallFailure)
		}
	case hostcommand.HostCommandTypeCodeFileRead:
		if len(command.HostCommandBytes) > 0 {
			provider.fileReadWhole(command, commandResult)
			return
		}
		provider.fileRead(command, commandResult)
	case hostcommand.HostCommandTypeCodeFileWrite:
		_, file := provider.fileSystemProviderFileOf(command.HostCommandResource)
		if file == nil {
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeResourceNotOpen)
			return
		}
		written, err := file.Write(command.HostCommandBytes)
		commandResult.HostCommandResultIntegers[0] = int64(written)
		if err != nil {
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeFileSystemCallFailure)
		}
	case hostcommand.HostCommandTypeCodeFileSeek:
		_, file := provider.fileSystemProviderFileOf(command.HostCommandResource)
		if file == nil {
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeResourceNotOpen)
			return
		}
		position, err := file.Seek(command.HostCommandIntegers[0], int(command.HostCommandIntegers[1]))
		if err != nil {
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeFileSystemCallFailure)
			return
		}
		commandResult.HostCommandResultIntegers[0] = position
	case hostcommand.HostCommandTypeCodeFileSync:
		_, file := provider.fileSystemProviderFileOf(command.HostCommandResource)
		switch {
		case file == nil:
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeResourceNotOpen)
		case file.Sync() != nil:
			fileSystemProviderFail(commandResult, sandbox.FileErrorCodeFileSystemCallFailure)
		}
	case hostcommand.HostCommandTypeCodeFileRemove, hostcommand.HostCommandTypeCodeDirectoryTreeCreate, hostcommand.HostCommandTypeCodeDirectoryTreeRemove, hostcommand.HostCommandTypeCodeDirectoryEntriesRead:
		provider.pathCommand(command, commandResult)
	case hostcommand.HostCommandTypeCodeWorkingDirectoryRead:
		commandResult.HostCommandResultBytes = provider.fileSystemProviderWorkingDirectoryRead()
	default:
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeCommandInvalid)
	}
}

// fileSystemProviderWorkingDirectoryRead returns the working directory of
// the backing, nil without one.
// VIOLATION STRHOT-376: B, the backing gives the directory only as a Go string, viewed for the copy into program memory, #412.
func (provider *HostCommandFileExecutor) fileSystemProviderWorkingDirectoryRead() []byte {
	if provider.HostCommandFileExecutorFileSystem == nil {
		return nil
	}
	directory := provider.HostCommandFileExecutorFileSystem.FileSystemWorkingDirectoryRead()
	return unsafe.Slice(unsafe.StringData(directory), len(directory))
}

// path checks the program path of command again with sandbox.PathClean, so
// a provider never trusts the bytes it is given, see docs/Sandbox.md
// section 8. A refused path sets the failure in commandResult.
func (provider *HostCommandFileExecutor) path(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) (sandbox.Path, bool) {
	if provider.hostCommandFileExecutorPath == nil {
		provider.hostCommandFileExecutorPath = make([]byte, 0, sandbox.PathLengthMaximum)
	}
	programPath, fileError := sandbox.PathCleanLogged(provider.hostCommandFileExecutorPath[:0], command.HostCommandBytes, &provider.fileSystemProviderFilesOf().HostCommandFileExecutorStateLog)
	if fileError != nil {
		fileSystemProviderFail(commandResult, fileError.FileErrorCode)
		return sandbox.Path{}, false
	}
	return programPath, true
}

func (provider *HostCommandFileExecutor) fileOpen(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	programPath, valid := provider.path(command, commandResult)
	if !valid {
		return
	}
	fileSystem := provider.HostCommandFileExecutorFileSystem
	var file filetable.File
	var fileError *sandbox.FileError
	switch command.HostCommandIntegers[0] {
	case hostcommand.HostCommandFileOpenModeRead:
		file, fileError = sandbox.FileOpen(fileSystem, programPath)
	case hostcommand.HostCommandFileOpenModeCreate:
		file, fileError = sandbox.FileCreate(fileSystem, programPath)
	case hostcommand.HostCommandFileOpenModeReadWrite:
		file, fileError = sandbox.FileOpenReadWrite(fileSystem, programPath)
	default:
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeCommandInvalid)
		return
	}
	if fileError != nil {
		fileSystemProviderFail(commandResult, fileError.FileErrorCode)
		return
	}
	commandResult.HostCommandResultResource = int64(provider.fileSystemProviderFilesOf().HostCommandFileExecutorStateTable.FileIndexTake(file))
}

func (provider *HostCommandFileExecutor) fileReadWhole(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	programPath, valid := provider.path(command, commandResult)
	if !valid {
		return
	}
	content, fileError := sandbox.FileRead(provider.HostCommandFileExecutorFileSystem, programPath)
	if fileError != nil {
		fileSystemProviderFail(commandResult, fileError.FileErrorCode)
		return
	}
	commandResult.HostCommandResultBytes = content
}

// fileRead reads exactly the count of command, as binary.Read did before
// commands: io.ReadFull, so a short read fails.
func (provider *HostCommandFileExecutor) fileRead(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	_, file := provider.fileSystemProviderFileOf(command.HostCommandResource)
	if file == nil {
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeResourceNotOpen)
		return
	}
	count := command.HostCommandIntegers[0]
	if uint64(count) > math.MaxInt {
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeCommandInvalid)
		return
	}
	buffer := provider.hostCommandFileExecutorRead
	switch {
	case count > 0 && int64(len(command.HostCommandTarget)) == count:
		buffer = command.HostCommandTarget
	case count > fileSystemProviderReadKeep:
		buffer = make([]byte, count)
	case int64(cap(buffer)) < count:
		buffer = make([]byte, fileSystemProviderReadKeep)
		provider.hostCommandFileExecutorRead = buffer
	}
	read, err := io.ReadFull(file, buffer[:count])
	commandResult.HostCommandResultIntegers[0] = int64(read)
	commandResult.HostCommandResultBytes = buffer[:read]
	switch {
	case errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF):
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeEndOfFile)
	case err != nil:
		fileSystemProviderFail(commandResult, sandbox.FileErrorCodeFileSystemCallFailure)
	}
}

// pathCommand runs the commands that name a path and return no file handle.
func (provider *HostCommandFileExecutor) pathCommand(command *hostcommand.HostCommand, commandResult *hostcommand.HostCommandResult) {
	programPath, valid := provider.path(command, commandResult)
	if !valid {
		return
	}
	fileSystem := provider.HostCommandFileExecutorFileSystem
	var fileError *sandbox.FileError
	switch command.HostCommandTypeCode {
	case hostcommand.HostCommandTypeCodeFileRemove:
		fileError = sandbox.FileRemove(fileSystem, programPath)
	case hostcommand.HostCommandTypeCodeDirectoryTreeCreate:
		fileError = sandbox.DirectoryCreate(fileSystem, programPath)
	case hostcommand.HostCommandTypeCodeDirectoryTreeRemove:
		fileError = sandbox.DirectoryRemove(fileSystem, programPath)
	case hostcommand.HostCommandTypeCodeDirectoryEntriesRead:
		var text []byte
		text, fileError = sandbox.DirectoryList(provider.hostCommandFileExecutorList[:0], fileSystem, programPath)
		provider.hostCommandFileExecutorList = text
		if fileError == nil {
			commandResult.HostCommandResultBytes = text
		}
	}
	if fileError != nil {
		fileSystemProviderFail(commandResult, fileError.FileErrorCode)
	}
}

// fileSystemProviderFileOf returns the file table index in resource and
// its open file, nil for one that is not open or outside int32.
func (provider *HostCommandFileExecutor) fileSystemProviderFileOf(resource int64) (int32, filetable.File) {
	if resource < math.MinInt32 || resource > math.MaxInt32 {
		return -1, nil
	}
	index := int32(resource)
	return index, provider.fileSystemProviderFilesOf().HostCommandFileExecutorStateTable.FileGet(index)
}

func fileSystemProviderFail(commandResult *hostcommand.HostCommandResult, code sandbox.FileErrorCode) {
	commandResult.HostCommandResultCode = int32(code)
}
