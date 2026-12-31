package cxtaskserver

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// fileWatched is an open file of a fileSystemWatched. It counts the bytes
// the program reads and writes, under the lock of its owner.
type fileWatched struct {
	fileWatchedFile  sandbox.HostOpenFile
	fileWatchedOwner *fileSystemWatched
	// fileWatchedRecord holds the counts so far and fileWatchedReported
	// the counts the server last got.
	fileWatchedRecord   TaskOpenFile
	fileWatchedReported TaskOpenFile
}

func (watched *fileWatched) Read(buffer []byte) (int, error) {
	count, err := watched.fileWatchedFile.Read(buffer)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileReadBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) Write(buffer []byte) (int, error) {
	count, err := watched.fileWatchedFile.Write(buffer)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileWrittenBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) ReadAt(buffer []byte, offset int64) (int, error) {
	count, err := watched.fileWatchedFile.ReadAt(buffer, offset)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileReadBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) WriteAt(buffer []byte, offset int64) (int, error) {
	count, err := watched.fileWatchedFile.WriteAt(buffer, offset)
	watched.fileWatchedOwner.fileSystemWatchedLock.Lock()
	watched.fileWatchedRecord.TaskOpenFileWrittenBytes += int64(count)
	watched.fileWatchedOwner.fileSystemWatchedLock.Unlock()
	return count, err
}

func (watched *fileWatched) Seek(offset int64, whence int) (int64, error) {
	return watched.fileWatchedFile.Seek(offset, whence)
}

func (watched *fileWatched) Sync() error {
	return watched.fileWatchedFile.Sync()
}

// Close closes the file and reports the close.
func (watched *fileWatched) Close() error {
	err := watched.fileWatchedFile.Close()
	watched.fileWatchedOwner.fileSystemWatchedClosed(watched)
	return err
}
