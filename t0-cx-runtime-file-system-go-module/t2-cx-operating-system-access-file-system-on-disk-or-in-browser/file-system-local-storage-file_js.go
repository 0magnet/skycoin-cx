//go:build js

package sandboxfiles

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// fileSystemLocalStorageFile is an open file of the local storage backing,
// a ram disk file that saves after every write.
type fileSystemLocalStorageFile struct {
	fileSystemLocalStorageFileMemory sandbox.HostOpenFile
	fileSystemLocalStorageFileOwner  *FileSystemLocalStorage
}

func (file *fileSystemLocalStorageFile) Read(buffer []byte) (int, error) {
	return file.fileSystemLocalStorageFileMemory.Read(buffer)
}

func (file *fileSystemLocalStorageFile) Write(buffer []byte) (int, error) {
	count, err := file.fileSystemLocalStorageFileMemory.Write(buffer)
	if count > 0 {
		file.fileSystemLocalStorageFileOwner.fileSystemLocalStorageSave()
	}
	return count, err
}

func (file *fileSystemLocalStorageFile) ReadAt(buffer []byte, offset int64) (int, error) {
	return file.fileSystemLocalStorageFileMemory.ReadAt(buffer, offset)
}

func (file *fileSystemLocalStorageFile) WriteAt(buffer []byte, offset int64) (int, error) {
	count, err := file.fileSystemLocalStorageFileMemory.WriteAt(buffer, offset)
	if count > 0 {
		file.fileSystemLocalStorageFileOwner.fileSystemLocalStorageSave()
	}
	return count, err
}

func (file *fileSystemLocalStorageFile) Seek(offset int64, whence int) (int64, error) {
	return file.fileSystemLocalStorageFileMemory.Seek(offset, whence)
}

func (file *fileSystemLocalStorageFile) Sync() error {
	return file.fileSystemLocalStorageFileMemory.Sync()
}

func (file *fileSystemLocalStorageFile) Close() error {
	return file.fileSystemLocalStorageFileMemory.Close()
}
