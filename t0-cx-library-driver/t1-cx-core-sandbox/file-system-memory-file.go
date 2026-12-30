package sandbox

import (
	"io"
	"io/fs"
)

// fileSystemMemoryFile is an open file of the ram disk.
type fileSystemMemoryFile struct {
	fileSystemMemoryFileOwner    *FileSystemMemory
	fileSystemMemoryFileNode     *fileSystemMemoryNode
	fileSystemMemoryFileName     FileSystemPathText
	fileSystemMemoryFilePosition int64
	fileSystemMemoryFileWritable bool
	fileSystemMemoryFileClosed   bool
}

// fileSystemMemoryFileCheck returns the error of a call on a closed file or a
// directory, as the OS gives it.
func (file *fileSystemMemoryFile) fileSystemMemoryFileCheck(operation fileSystemCallName) error {
	switch {
	case file.fileSystemMemoryFileClosed:
		return &fs.PathError{Op: string(operation), Path: string(file.fileSystemMemoryFileName), Err: fs.ErrClosed}
	case file.fileSystemMemoryFileNode.fileSystemMemoryNodeDirectory:
		return &fs.PathError{Op: string(operation), Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryDirectory}
	}
	return nil
}

// Read reads from the position, io.EOF at the end.
func (file *fileSystemMemoryFile) Read(buffer []byte) (int, error) {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	count, err := file.fileSystemMemoryFileBytesRead(buffer, file.fileSystemMemoryFilePosition)
	file.fileSystemMemoryFilePosition += int64(count)
	return count, err
}

// ReadAt reads from offset and leaves the position. Fewer bytes than buffer holds give io.EOF.
func (file *fileSystemMemoryFile) ReadAt(buffer []byte, offset int64) (int, error) {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	if offset < 0 {
		return 0, &fs.PathError{Op: "readat", Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryOffsetInvalid}
	}
	count, err := file.fileSystemMemoryFileBytesRead(buffer, offset)
	if err == nil && count < len(buffer) {
		err = io.EOF
	}
	return count, err
}

// fileSystemMemoryFileBytesRead reads from offset. The caller holds the lock.
func (file *fileSystemMemoryFile) fileSystemMemoryFileBytesRead(buffer []byte, offset int64) (int, error) {
	if err := file.fileSystemMemoryFileCheck(fileSystemCallRead); err != nil {
		return 0, err
	}
	content := file.fileSystemMemoryFileNode.fileSystemMemoryNodeContent
	if offset >= int64(len(content)) {
		if len(buffer) == 0 {
			return 0, nil
		}
		return 0, io.EOF
	}
	return copy(buffer, content[offset:]), nil
}

// Write writes at the position, filling a gap past the end with zeros. Without room for
// all of buffer it writes what fits and returns the count with the error, as the OS does.
func (file *fileSystemMemoryFile) Write(buffer []byte) (int, error) {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	count, err := file.fileSystemMemoryFileBytesWrite(buffer, file.fileSystemMemoryFilePosition)
	file.fileSystemMemoryFilePosition += int64(count)
	return count, err
}

// WriteAt writes at offset as Write does and leaves the position.
func (file *fileSystemMemoryFile) WriteAt(buffer []byte, offset int64) (int, error) {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	if offset < 0 {
		return 0, &fs.PathError{Op: "writeat", Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryOffsetInvalid}
	}
	return file.fileSystemMemoryFileBytesWrite(buffer, offset)
}

// fileSystemMemoryFileBytesWrite writes at offset. The caller holds the lock.
func (file *fileSystemMemoryFile) fileSystemMemoryFileBytesWrite(buffer []byte, offset int64) (int, error) {
	if err := file.fileSystemMemoryFileCheck(fileSystemCallWrite); err != nil {
		return 0, err
	}
	if !file.fileSystemMemoryFileWritable {
		return 0, &fs.PathError{Op: "write", Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryReadOnly}
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	node := file.fileSystemMemoryFileNode
	end := offset + int64(len(buffer))
	var writeError error
	if err := file.fileSystemMemoryFileOwner.fileSystemMemoryNodeGrow(node, end); err != nil {
		writeError = &fs.PathError{Op: string(fileSystemCallWrite), Path: string(file.fileSystemMemoryFileName), Err: err}
		end = file.fileSystemMemoryFileOwner.fileSystemMemoryNodeEndMaximum(node)
		if end <= offset {
			return 0, writeError
		}
		if err := file.fileSystemMemoryFileOwner.fileSystemMemoryNodeGrow(node, end); err != nil {
			return 0, writeError
		}
	}
	return copy(node.fileSystemMemoryNodeContent[offset:end], buffer), writeError
}

// Seek moves the position as os.File.Seek does. A position before the start
// is refused.
func (file *fileSystemMemoryFile) Seek(offset int64, whence int) (int64, error) {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	if file.fileSystemMemoryFileClosed {
		return 0, &fs.PathError{Op: "seek", Path: string(file.fileSystemMemoryFileName), Err: fs.ErrClosed}
	}
	var base int64
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		base = file.fileSystemMemoryFilePosition
	case io.SeekEnd:
		base = int64(len(file.fileSystemMemoryFileNode.fileSystemMemoryNodeContent))
	default:
		return 0, &fs.PathError{Op: "seek", Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryOffsetInvalid}
	}
	if base+offset < 0 {
		return 0, &fs.PathError{Op: "seek", Path: string(file.fileSystemMemoryFileName), Err: errFileSystemMemoryOffsetInvalid}
	}
	file.fileSystemMemoryFilePosition = base + offset
	return file.fileSystemMemoryFilePosition, nil
}

// Sync does nothing, the ram disk has no storage to commit to.
func (file *fileSystemMemoryFile) Sync() error {
	if file.fileSystemMemoryFileClosed {
		return &fs.PathError{Op: "sync", Path: string(file.fileSystemMemoryFileName), Err: fs.ErrClosed}
	}
	return nil
}

// Close closes the file. The content stays on the ram disk, unless the file was
// removed.
func (file *fileSystemMemoryFile) Close() error {
	file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Lock()
	defer file.fileSystemMemoryFileOwner.fileSystemMemoryLock.Unlock()
	if file.fileSystemMemoryFileClosed {
		return &fs.PathError{Op: "close", Path: string(file.fileSystemMemoryFileName), Err: fs.ErrClosed}
	}
	file.fileSystemMemoryFileClosed = true
	file.fileSystemMemoryFileNode.fileSystemMemoryNodeOpenCount--
	file.fileSystemMemoryFileOwner.fileSystemMemoryNodeRelease(file.fileSystemMemoryFileNode)
	return nil
}
