package sandbox

// HostOpenFile is an open file of a file system backing, an *os.File for the OS
// backing and an in memory file for the ram disk, see
// t0-cx-runtime-program-file-system.FileSystem. ReadAt and WriteAt do not use the position of the file
// and leave it as it is.
type HostOpenFile interface {
	Read(buffer []byte) (int, error)
	ReadAt(buffer []byte, offset int64) (int, error)
	Write(buffer []byte) (int, error)
	WriteAt(buffer []byte, offset int64) (int, error)
	Seek(offset int64, whence int) (int64, error)
	Sync() error
	Close() error
}
