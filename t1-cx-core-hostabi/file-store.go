package hostabi

// FileStore holds the files of a host by a number it gives each open file.
// ResourceTables checks every gid, position and buffer before it calls one.
type FileStore interface {
	// FileStoreOpen opens path for access. With created it makes the file or
	// empties it, without it a missing file is an error.
	FileStoreOpen(path []byte, access FileAccess, created bool) (int64, CommandError)
	FileStoreClose(resource int64) CommandError
	// FileStoreBytesRead fills target from position on. The end of the file
	// gives a smaller count and no error.
	FileStoreBytesRead(resource int64, position int64, target []byte) (int64, CommandError)
	FileStoreBytesWrite(resource int64, position int64, content []byte) (int64, CommandError)
	FileStoreBytesAppend(resource int64, content []byte) (int64, CommandError)
	FileStoreByteCountRead(resource int64) (int64, CommandError)
	FileStoreRemove(path []byte) CommandError
}
