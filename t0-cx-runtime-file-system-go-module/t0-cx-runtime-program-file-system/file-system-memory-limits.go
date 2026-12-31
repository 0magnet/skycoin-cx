package sandbox

import "errors"

// FileSystemMemoryByteCountMaximumDefault is how many bytes the files of a ram
// disk hold unless its caller sets another limit. Without one, a write far past
// the end of a file ends the whole process.
const FileSystemMemoryByteCountMaximumDefault = 1 << 30

// The failures of a call that goes over a limit of the ram disk. A write over it writes
// the bytes that fit.
var (
	errFileSystemMemoryEntryCountMaximum = errors.New("too many files and directories")
	errFileSystemMemoryByteCountMaximum  = errors.New("too many bytes in files")
)

// FileSystemMemoryLimitsSet sets how many files and directories the ram disk
// holds without its root, 0 for any number, and how many bytes its files hold together. What is
// over a limit already stays.
func (fileSystem *FileSystemMemory) FileSystemMemoryLimitsSet(entryCountMaximum int, byteCountMaximum int64) {
	fileSystem.fileSystemMemoryLock.Lock()
	defer fileSystem.fileSystemMemoryLock.Unlock()
	fileSystem.fileSystemMemoryEntryCountMaximum = entryCountMaximum
	fileSystem.fileSystemMemoryByteCountMaximum = byteCountMaximum
}

// fileSystemMemoryNodeAdd stores node, an empty file or a directory, unless
// the ram disk is full. The caller holds fileSystemMemoryLock, here and below.
func (fileSystem *FileSystemMemory) fileSystemMemoryNodeAdd(programPath FileSystemPathText, node *fileSystemMemoryNode) error {
	if maximum := fileSystem.fileSystemMemoryEntryCountMaximum; maximum != 0 && fileSystem.fileSystemMemoryEntryCount > maximum {
		return errFileSystemMemoryEntryCountMaximum
	}
	fileSystem.fileSystemMemoryNodes[programPath] = node
	fileSystem.fileSystemMemoryEntryCount++
	return nil
}

// fileSystemMemoryNodeRemove removes the node at programPath. Its content stays
// for the files that are open.
func (fileSystem *FileSystemMemory) fileSystemMemoryNodeRemove(programPath FileSystemPathText) {
	node := fileSystem.fileSystemMemoryNodes[programPath]
	delete(fileSystem.fileSystemMemoryNodes, programPath)
	node.fileSystemMemoryNodeRemoved = true
	fileSystem.fileSystemMemoryNodeRelease(node)
}

// fileSystemMemoryNodeRelease takes a node that is removed and not open out of
// the counts.
func (fileSystem *FileSystemMemory) fileSystemMemoryNodeRelease(node *fileSystemMemoryNode) {
	if node.fileSystemMemoryNodeRemoved && node.fileSystemMemoryNodeOpenCount == 0 {
		fileSystem.fileSystemMemoryEntryCount--
		fileSystem.fileSystemMemoryByteCount -= int64(len(node.fileSystemMemoryNodeContent))
	}
}

// fileSystemMemoryNodeGrow makes the content of node reach to end, with zeros. An
// end below 0 is one that overflowed.
func (fileSystem *FileSystemMemory) fileSystemMemoryNodeGrow(node *fileSystemMemoryNode, end int64) error {
	missing := end - int64(len(node.fileSystemMemoryNodeContent))
	if end >= 0 && missing <= 0 {
		return nil
	}
	if end < 0 || missing > fileSystem.fileSystemMemoryByteCountMaximum-fileSystem.fileSystemMemoryByteCount {
		return errFileSystemMemoryByteCountMaximum
	}
	node.fileSystemMemoryNodeContent = append(node.fileSystemMemoryNodeContent, make([]byte, missing)...)
	fileSystem.fileSystemMemoryByteCount += missing
	return nil
}

// fileSystemMemoryNodeEndMaximum returns how long the content of node may become.
func (fileSystem *FileSystemMemory) fileSystemMemoryNodeEndMaximum(node *fileSystemMemoryNode) int64 {
	return int64(len(node.fileSystemMemoryNodeContent)) + max(0, fileSystem.fileSystemMemoryByteCountMaximum-fileSystem.fileSystemMemoryByteCount)
}
