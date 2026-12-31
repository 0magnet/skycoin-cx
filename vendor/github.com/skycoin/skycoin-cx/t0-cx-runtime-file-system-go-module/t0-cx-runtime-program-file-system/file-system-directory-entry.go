package sandbox

// FileSystemDirectoryEntry is one entry of a directory, its name and whether it is a
// directory. It holds no size, mode or time, so no backing leaks them.
type FileSystemDirectoryEntry struct {
	FileSystemDirectoryEntryName      FileSystemPathText
	FileSystemDirectoryEntryDirectory bool
}
