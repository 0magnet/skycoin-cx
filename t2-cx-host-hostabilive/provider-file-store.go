package hostabilive

import (
	"io"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

const fileErrorEndOfFile = 1010

// providerFileStore is the hostabi.FileStore of the provider of a program, the
// one os.Open uses, so the same sandbox applies.
type providerFileStore struct {
	providerFileStoreProviderOf func() hostcommand.Provider
	providerFileStoreCommand    hostcommand.Command
	providerFileStoreResult     hostcommand.CommandResult
}

func (store *providerFileStore) commandRun(command hostcommand.Command) hostabi.CommandError {
	store.providerFileStoreCommand = command
	store.providerFileStoreProviderOf().ProviderCommandRun(&store.providerFileStoreCommand, &store.providerFileStoreResult)
	return hostabi.CommandError(store.providerFileStoreResult.CommandResultCode)
}

// FileStoreOpen opens path. The read and write mode creates a missing file, so
// a read only open checks before that there is one.
func (store *providerFileStore) FileStoreOpen(path []byte, access hostabi.FileAccess, created bool) (int64, hostabi.CommandError) {
	mode := hostcommand.CommandFileOpenModeRead
	switch {
	case created:
		mode = hostcommand.CommandFileOpenModeCreate
	case access != hostabi.FileAccessRead:
		mode = hostcommand.CommandFileOpenModeReadWrite
		resource, commandError := store.FileStoreOpen(path, hostabi.FileAccessRead, false)
		if commandError == hostabi.CommandErrorNone {
			commandError = store.FileStoreClose(resource)
		}
		if commandError != hostabi.CommandErrorNone {
			return 0, commandError
		}
	}
	commandError := store.commandRun(hostcommand.CommandFileOpenMake(path, mode))
	return store.providerFileStoreResult.CommandResultResource, commandError
}

// FileStoreClose closes an open file.
func (store *providerFileStore) FileStoreClose(resource int64) hostabi.CommandError {
	return store.commandRun(hostcommand.CommandFileCloseMake(resource))
}

// FileStoreBytesRead reads from position on into target in place.
func (store *providerFileStore) FileStoreBytesRead(resource int64, position int64, target []byte) (int64, hostabi.CommandError) {
	if commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, position, io.SeekStart)); commandError != hostabi.CommandErrorNone {
		return 0, commandError
	}
	read := hostcommand.CommandFileReadMake(resource, int64(len(target)))
	read.CommandTarget = target
	commandError := store.commandRun(read)
	if commandError == fileErrorEndOfFile {
		commandError = hostabi.CommandErrorNone
	}
	return store.providerFileStoreResult.CommandResultIntegers[0], commandError
}

// FileStoreBytesWrite writes content from position on.
func (store *providerFileStore) FileStoreBytesWrite(resource int64, position int64, content []byte) (int64, hostabi.CommandError) {
	return store.bytesWrite(resource, position, io.SeekStart, content)
}

// FileStoreBytesAppend writes content at the end of the file.
func (store *providerFileStore) FileStoreBytesAppend(resource int64, content []byte) (int64, hostabi.CommandError) {
	return store.bytesWrite(resource, 0, io.SeekEnd, content)
}

func (store *providerFileStore) bytesWrite(resource int64, position int64, whence int64, content []byte) (int64, hostabi.CommandError) {
	if commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, position, whence)); commandError != hostabi.CommandErrorNone {
		return 0, commandError
	}
	commandError := store.commandRun(hostcommand.CommandFileWriteMake(resource, content))
	return store.providerFileStoreResult.CommandResultIntegers[0], commandError
}

// FileStoreByteCountRead returns the size of an open file.
func (store *providerFileStore) FileStoreByteCountRead(resource int64) (int64, hostabi.CommandError) {
	commandError := store.commandRun(hostcommand.CommandFileSeekMake(resource, 0, io.SeekEnd))
	return store.providerFileStoreResult.CommandResultIntegers[0], commandError
}

// FileStoreRemove removes the file at path.
func (store *providerFileStore) FileStoreRemove(path []byte) hostabi.CommandError {
	return store.commandRun(hostcommand.CommandFileRemoveMake(path))
}
