package filelogdriver

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"path"
	"slices"
	"strings"
)

// FileLogFileTreeEmptyCreate returns a file tree holding only the root, with
// FileLogPermissionCodeRootDefault, which a replay starts from.
func FileLogFileTreeEmptyCreate() FileLogFileTree {
	return FileLogFileTree{Entries: map[FileLogPathText]FileLogFileTreeNode{
		FileLogPathRootText: {FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: FileLogPermissionCodeRootDefault},
	}}
}

// FileLogFileTreeInMemoryMakeFof returns a driver holding a copy of fileTree.
func FileLogFileTreeInMemoryMakeFof(fileTree FileLogFileTree) (*FileLogFileTreeInMemory, error) {
	if err := fileTree.EntriesCheck(); err != nil {
		return nil, err
	}
	return &FileLogFileTreeInMemory{fileTree: fileTree.FileLogFileTreeCopyMakeFof()}, nil
}

// FileTreeCopy returns a copy of the file tree the driver holds.
func (driver *FileLogFileTreeInMemory) FileTreeCopy() FileLogFileTree {
	return driver.fileTree.FileLogFileTreeCopyMakeFof()
}

// FileLogFileTreeCopyMakeFof returns a copy of the tree that shares no byte slice with it.
func (fileTree FileLogFileTree) FileLogFileTreeCopyMakeFof() FileLogFileTree {
	copied := FileLogFileTree{Entries: make(map[FileLogPathText]FileLogFileTreeNode, len(fileTree.Entries))}
	for entryPath, entry := range fileTree.Entries {
		entry.FileLogFileTreeNodeBytes = bytes.Clone(entry.FileLogFileTreeNodeBytes)
		copied.Entries[entryPath] = entry
	}
	return copied
}

// EntriesCheck fails unless the root is a directory and every other path is
// absolute and clean, below a directory, with its permission in range.
func (fileTree FileLogFileTree) EntriesCheck() error {
	if root, found := fileTree.Entries[FileLogPathRootText]; !found || !root.FileLogFileTreeNodeDirectory {
		return fmt.Errorf("%w: the file tree has no root directory", FileLogOperationInvalidError)
	}
	for entryPath, entry := range fileTree.Entries {
		if err := entryPath.AbsoluteCleanCheck(); err != nil {
			return err
		}
		if err := entry.FileLogFileTreeNodePermissionCode.RangeCheck(); err != nil {
			return err
		}
		if entry.FileLogFileTreeNodeDirectory && len(entry.FileLogFileTreeNodeBytes) > 0 {
			return fmt.Errorf("%w: directory %s has bytes", FileLogOperationInvalidError, entryPath)
		}
		if entryPath == FileLogPathRootText {
			continue
		}
		if parent, found := fileTree.Entries[FileLogPathText(path.Dir(string(entryPath)))]; !found || !parent.FileLogFileTreeNodeDirectory {
			return fmt.Errorf("%w: %s has no directory above it", FileLogOperationInvalidError, entryPath)
		}
	}
	return nil
}

// FileSnapshotRead returns a copy of the file at filePath.
func (driver *FileLogFileTreeInMemory) FileSnapshotRead(filePath FileLogPathText) (FileLogFileSnapshot, error) {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return FileLogFileSnapshot{}, err
	}
	return FileLogFileSnapshot{Bytes: bytes.Clone(entry.FileLogFileTreeNodeBytes), PermissionCode: entry.FileLogFileTreeNodePermissionCode}, nil
}

// FileByteCountRead returns the length of the file at filePath.
func (driver *FileLogFileTreeInMemory) FileByteCountRead(filePath FileLogPathText) (int, error) {
	entry, err := driver.fileEntryRead(filePath)
	return len(entry.FileLogFileTreeNodeBytes), err
}

// FileBytesRead returns a copy of byteCount bytes of a file from offsetIndex.
func (driver *FileLogFileTreeInMemory) FileBytesRead(filePath FileLogPathText, offsetIndex, byteCount int) ([]byte, error) {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return nil, err
	}
	if err := fileLogByteRangeCheck(filePath, len(entry.FileLogFileTreeNodeBytes), offsetIndex, byteCount); err != nil {
		return nil, err
	}
	return bytes.Clone(entry.FileLogFileTreeNodeBytes[offsetIndex : offsetIndex+byteCount]), nil
}

// FileLogFileTreeInMemoryPermissionCodeReadFof returns the permission of a file or a directory.
func (driver *FileLogFileTreeInMemory) FileLogFileTreeInMemoryPermissionCodeReadFof(entryPath FileLogPathText) (FileLogPermissionCode, error) {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return 0, err
	}
	entry, found := driver.fileTree.Entries[entryPath]
	if !found {
		return 0, fmt.Errorf("%w: %s does not exist", FileLogOperationConflictError, entryPath)
	}
	return entry.FileLogFileTreeNodePermissionCode, nil
}

// DirectorySnapshotRead returns a copy of the directory at directoryPath
// and everything below it.
func (driver *FileLogFileTreeInMemory) DirectorySnapshotRead(directoryPath FileLogPathText) (FileLogDirectorySnapshot, error) {
	if err := directoryPath.AbsoluteCleanCheck(); err != nil {
		return FileLogDirectorySnapshot{}, err
	}
	entry, found := driver.fileTree.Entries[directoryPath]
	if !found || !entry.FileLogFileTreeNodeDirectory {
		return FileLogDirectorySnapshot{}, fmt.Errorf("%w: %s is not a directory", FileLogOperationConflictError, directoryPath)
	}
	snapshot := FileLogDirectorySnapshot{PermissionCode: entry.FileLogFileTreeNodePermissionCode}
	prefix := fileLogDirectoryPrefix(directoryPath)
	for entryPath, below := range driver.fileTree.Entries {
		if entryPath != directoryPath && strings.HasPrefix(string(entryPath), prefix) {
			snapshot.Entries = append(snapshot.Entries, FileLogDirectoryEntry{
				RelativePathText: entryPath[len(prefix):],
				Directory:        below.FileLogFileTreeNodeDirectory,
				PermissionCode:   below.FileLogFileTreeNodePermissionCode,
				Bytes:            bytes.Clone(below.FileLogFileTreeNodeBytes),
			})
		}
	}
	slices.SortFunc(snapshot.Entries, func(left, right FileLogDirectoryEntry) int {
		return strings.Compare(string(left.RelativePathText), string(right.RelativePathText))
	})
	return snapshot, nil
}

// FileTreeHashBytes is the SHA-256 of every path, kind, permission and content,
// equal for two drivers exactly when they hold the same file tree.
func (driver *FileLogFileTreeInMemory) FileTreeHashBytes() [sha256.Size]byte {
	paths := make([]FileLogPathText, 0, len(driver.fileTree.Entries))
	for entryPath := range driver.fileTree.Entries {
		paths = append(paths, entryPath)
	}
	slices.Sort(paths)
	hash := sha256.New()
	for _, entryPath := range paths {
		entry := driver.fileTree.Entries[entryPath]
		var header []byte
		header = binary.AppendUvarint(header, uint64(len(entryPath)))
		header = append(header, entryPath...)
		if entry.FileLogFileTreeNodeDirectory {
			header = append(header, 'd')
		} else {
			header = append(header, 'f')
		}
		header = binary.AppendUvarint(header, uint64(entry.FileLogFileTreeNodePermissionCode))
		header = binary.AppendUvarint(header, uint64(len(entry.FileLogFileTreeNodeBytes)))
		hash.Write(header)
		hash.Write(entry.FileLogFileTreeNodeBytes)
	}
	return [sha256.Size]byte(hash.Sum(nil))
}

// EntriesCheck fails unless the permissions are in range and the entries
// are sorted, relative and clean, each below a directory listed before it.
func (snapshot FileLogDirectorySnapshot) EntriesCheck() error {
	if err := snapshot.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	directories := map[FileLogPathText]bool{".": true}
	for entryIndex, entry := range snapshot.Entries {
		if err := entry.RelativePathText.RelativeCleanCheck(); err != nil {
			return err
		}
		if err := entry.PermissionCode.RangeCheck(); err != nil {
			return err
		}
		if entryIndex > 0 && snapshot.Entries[entryIndex-1].RelativePathText >= entry.RelativePathText {
			return fmt.Errorf("%w: entry %s is not sorted after the one before", FileLogOperationInvalidError, entry.RelativePathText)
		}
		if !directories[FileLogPathText(path.Dir(string(entry.RelativePathText)))] {
			return fmt.Errorf("%w: entry %s has no directory above it", FileLogOperationInvalidError, entry.RelativePathText)
		}
		if entry.Directory {
			if len(entry.Bytes) > 0 {
				return fmt.Errorf("%w: directory entry %s has bytes", FileLogOperationInvalidError, entry.RelativePathText)
			}
			directories[entry.RelativePathText] = true
		}
	}
	return nil
}

// fileLogDirectoryPrefix is what every path below directoryPath starts with.
func fileLogDirectoryPrefix(directoryPath FileLogPathText) string {
	if directoryPath == FileLogPathRootText {
		return "/"
	}
	return string(directoryPath) + "/"
}
