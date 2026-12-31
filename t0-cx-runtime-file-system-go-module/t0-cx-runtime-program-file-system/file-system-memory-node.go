package sandbox

// fileSystemMemoryNode is a file or a directory of the ram disk.
type fileSystemMemoryNode struct {
	fileSystemMemoryNodeDirectory bool
	fileSystemMemoryNodeContent   []byte
	// fileSystemMemoryNodeOpenCount is how many open files name the node. A
	// removed node counts for the limits until the last one closes.
	fileSystemMemoryNodeOpenCount int
	fileSystemMemoryNodeRemoved   bool
}
