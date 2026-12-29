package filelogdriver

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"
)

// FileCreate creates a file that does not exist, in a directory that does.
func (driver *FileLogFileTreeInMemory) FileCreate(filePath FileLogPathText, createdFile FileLogFileSnapshot) error {
	if err := driver.newEntryCheck(filePath); err != nil {
		return err
	}
	if err := createdFile.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	driver.fileTree.Entries[filePath] = FileLogFileTreeNode{FileLogFileTreeNodePermissionCode: createdFile.PermissionCode, FileLogFileTreeNodeBytes: bytes.Clone(createdFile.Bytes)}
	return nil
}

// FileMove moves a file to targetPath, replacing a file there.
func (driver *FileLogFileTreeInMemory) FileMove(sourcePath, targetPath FileLogPathText) error {
	if err := targetPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if sourcePath == targetPath {
		return fmt.Errorf("%w: %s moves onto itself", FileLogOperationInvalidError, sourcePath)
	}
	source, err := driver.fileEntryRead(sourcePath)
	if err != nil {
		return err
	}
	target, found := driver.fileTree.Entries[targetPath]
	if found && target.FileLogFileTreeNodeDirectory {
		return fmt.Errorf("%w: %s is a directory", FileLogOperationConflictError, targetPath)
	}
	if parent, parentFound := driver.fileTree.Entries[FileLogPathText(path.Dir(string(targetPath)))]; !found && (!parentFound || !parent.FileLogFileTreeNodeDirectory) {
		return fmt.Errorf("%w: the directory of %s does not exist", FileLogOperationConflictError, targetPath)
	}
	driver.fileTree.Entries[targetPath] = source
	delete(driver.fileTree.Entries, sourcePath)
	return nil
}

// FileBytesWrite replaces the content of a file.
func (driver *FileLogFileTreeInMemory) FileBytesWrite(filePath FileLogPathText, content []byte) error {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return err
	}
	entry.FileLogFileTreeNodeBytes = bytes.Clone(content)
	driver.fileTree.Entries[filePath] = entry
	return nil
}

// FileBytesAppend adds appended at the end of a file.
func (driver *FileLogFileTreeInMemory) FileBytesAppend(filePath FileLogPathText, appended []byte) error {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return err
	}
	entry.FileLogFileTreeNodeBytes = append(entry.FileLogFileTreeNodeBytes, appended...)
	driver.fileTree.Entries[filePath] = entry
	return nil
}

// FileBytesInsert puts inserted into a file before the byte at offsetIndex,
// or at the end when offsetIndex is the file length.
func (driver *FileLogFileTreeInMemory) FileBytesInsert(filePath FileLogPathText, offsetIndex int, inserted []byte) error {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return err
	}
	if offsetIndex < 0 {
		return fmt.Errorf("%w: negative offset %d", FileLogOperationInvalidError, offsetIndex)
	}
	if offsetIndex > len(entry.FileLogFileTreeNodeBytes) {
		return fmt.Errorf("%w: offset %d is past the end of %s", FileLogOperationConflictError, offsetIndex, filePath)
	}
	entry.FileLogFileTreeNodeBytes = slices.Concat(entry.FileLogFileTreeNodeBytes[:offsetIndex], inserted, entry.FileLogFileTreeNodeBytes[offsetIndex:])
	driver.fileTree.Entries[filePath] = entry
	return nil
}

// FileBytesRemove removes removedByteCount bytes of a file from offsetIndex.
func (driver *FileLogFileTreeInMemory) FileBytesRemove(filePath FileLogPathText, offsetIndex, removedByteCount int) error {
	entry, err := driver.fileEntryRead(filePath)
	if err != nil {
		return err
	}
	if err := fileLogByteRangeCheck(filePath, len(entry.FileLogFileTreeNodeBytes), offsetIndex, removedByteCount); err != nil {
		return err
	}
	entry.FileLogFileTreeNodeBytes = slices.Concat(entry.FileLogFileTreeNodeBytes[:offsetIndex], entry.FileLogFileTreeNodeBytes[offsetIndex+removedByteCount:])
	driver.fileTree.Entries[filePath] = entry
	return nil
}

// FileRemove removes a file.
func (driver *FileLogFileTreeInMemory) FileRemove(filePath FileLogPathText) error {
	if _, err := driver.fileEntryRead(filePath); err != nil {
		return err
	}
	delete(driver.fileTree.Entries, filePath)
	return nil
}

// DirectoryCreate creates a directory that does not exist, with the entries
// of createdDirectory below it.
func (driver *FileLogFileTreeInMemory) DirectoryCreate(directoryPath FileLogPathText, createdDirectory FileLogDirectorySnapshot) error {
	if err := driver.newEntryCheck(directoryPath); err != nil {
		return err
	}
	if err := createdDirectory.EntriesCheck(); err != nil {
		return err
	}
	driver.fileTree.Entries[directoryPath] = FileLogFileTreeNode{FileLogFileTreeNodeDirectory: true, FileLogFileTreeNodePermissionCode: createdDirectory.PermissionCode}
	prefix := fileLogDirectoryPrefix(directoryPath)
	for _, entry := range createdDirectory.Entries {
		driver.fileTree.Entries[FileLogPathText(prefix)+entry.RelativePathText] = FileLogFileTreeNode{
			FileLogFileTreeNodeDirectory:      entry.Directory,
			FileLogFileTreeNodePermissionCode: entry.PermissionCode,
			FileLogFileTreeNodeBytes:          bytes.Clone(entry.Bytes),
		}
	}
	return nil
}

// DirectoryRemove removes a directory other than the root, and everything
// below it.
func (driver *FileLogFileTreeInMemory) DirectoryRemove(directoryPath FileLogPathText) error {
	if err := directoryPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if directoryPath == FileLogPathRootText {
		return fmt.Errorf("%w: the root cannot be removed", FileLogOperationInvalidError)
	}
	if entry, found := driver.fileTree.Entries[directoryPath]; !found || !entry.FileLogFileTreeNodeDirectory {
		return fmt.Errorf("%w: %s is not a directory", FileLogOperationConflictError, directoryPath)
	}
	prefix := fileLogDirectoryPrefix(directoryPath)
	for entryPath := range driver.fileTree.Entries {
		if entryPath == directoryPath || strings.HasPrefix(string(entryPath), prefix) {
			delete(driver.fileTree.Entries, entryPath)
		}
	}
	return nil
}

// FileLogFileTreeInMemoryPermissionCodeSetFon sets the permission of a file or a directory.
func (driver *FileLogFileTreeInMemory) FileLogFileTreeInMemoryPermissionCodeSetFon(entryPath FileLogPathText, permissionCode FileLogPermissionCode) error {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if err := permissionCode.RangeCheck(); err != nil {
		return err
	}
	entry, found := driver.fileTree.Entries[entryPath]
	if !found {
		return fmt.Errorf("%w: %s does not exist", FileLogOperationConflictError, entryPath)
	}
	entry.FileLogFileTreeNodePermissionCode = permissionCode
	driver.fileTree.Entries[entryPath] = entry
	return nil
}

// newEntryCheck fails unless entryPath is a clean absolute path that does
// not exist, in a directory that does.
func (driver *FileLogFileTreeInMemory) newEntryCheck(entryPath FileLogPathText) error {
	if err := entryPath.AbsoluteCleanCheck(); err != nil {
		return err
	}
	if _, found := driver.fileTree.Entries[entryPath]; found {
		return fmt.Errorf("%w: %s exists", FileLogOperationConflictError, entryPath)
	}
	if parent, found := driver.fileTree.Entries[FileLogPathText(path.Dir(string(entryPath)))]; !found || !parent.FileLogFileTreeNodeDirectory {
		return fmt.Errorf("%w: the directory of %s does not exist", FileLogOperationConflictError, entryPath)
	}
	return nil
}

// fileEntryRead returns the file at filePath, which must be a clean
// absolute path. The entry shares its bytes with the tree.
func (driver *FileLogFileTreeInMemory) fileEntryRead(filePath FileLogPathText) (FileLogFileTreeNode, error) {
	if err := filePath.AbsoluteCleanCheck(); err != nil {
		return FileLogFileTreeNode{}, err
	}
	entry, found := driver.fileTree.Entries[filePath]
	if !found || entry.FileLogFileTreeNodeDirectory {
		return FileLogFileTreeNode{}, fmt.Errorf("%w: %s is not a file", FileLogOperationConflictError, filePath)
	}
	return entry, nil
}

// fileLogByteRangeCheck fails unless offsetIndex and byteCount name bytes
// inside a file of fileByteCount bytes.
func fileLogByteRangeCheck(filePath FileLogPathText, fileByteCount, offsetIndex, byteCount int) error {
	if offsetIndex < 0 || byteCount < 0 {
		return fmt.Errorf("%w: negative offset %d or count %d", FileLogOperationInvalidError, offsetIndex, byteCount)
	}
	if offsetIndex+byteCount > fileByteCount {
		return fmt.Errorf("%w: bytes %d to %d are past the end of %s", FileLogOperationConflictError, offsetIndex, offsetIndex+byteCount, filePath)
	}
	return nil
}
