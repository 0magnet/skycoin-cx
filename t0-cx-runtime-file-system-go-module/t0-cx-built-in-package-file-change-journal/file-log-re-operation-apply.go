package filelog

import (
	"fmt"
	"strings"
)

// FileLogReOperationApply changes the driver by one operation, or changes
// nothing and returns the error.
func FileLogReOperationApply(driver *FileLogFileTreeInMemory, operation FileLogReOperation) error {
	switch operation.TypeCode {
	case FileLogReOperationTypeCodeFileCreate:
		return driver.FileCreate(operation.FileCreate.PathText, operation.FileCreate.CreatedFile)
	case FileLogReOperationTypeCodeFileMove:
		return driver.FileMove(operation.FileMove.SourcePathText, operation.FileMove.TargetPathText)
	case FileLogReOperationTypeCodeFileTextDeltaApply:
		return fileLogTextDeltaFileApply(driver, operation.FileTextDeltaApply)
	case FileLogReOperationTypeCodeFileBytesAppend:
		return driver.FileBytesAppend(operation.FileBytesAppend.PathText, operation.FileBytesAppend.Bytes)
	case FileLogReOperationTypeCodeFileBytesInsert:
		insert := operation.FileBytesInsert
		return driver.FileBytesInsert(insert.PathText, insert.OffsetIndex, insert.Bytes)
	case FileLogReOperationTypeCodeFileBytesRemove:
		remove := operation.FileBytesRemove
		return driver.FileBytesRemove(remove.PathText, remove.OffsetIndex, remove.RemovedByteCount)
	case FileLogReOperationTypeCodeFileRemove:
		return driver.FileRemove(operation.FileRemove.PathText)
	case FileLogReOperationTypeCodeDirectoryCreate:
		return driver.DirectoryCreate(operation.DirectoryCreate.PathText, operation.DirectoryCreate.CreatedDirectory)
	case FileLogReOperationTypeCodeDirectoryRemove:
		return driver.DirectoryRemove(operation.DirectoryRemove.PathText)
	case FileLogReOperationTypeCodeFileModeSet:
		return driver.FileLogFileTreeInMemoryPermissionCodeSetFon(operation.FileModeSet.PathText, operation.FileModeSet.PermissionCode)
	}
	return fmt.Errorf("%w: unknown operation kind %d", FileLogOperationInvalidError, int(operation.TypeCode))
}

// fileLogTextDeltaFileApply reads the file, applies the hunks to its lines
// and writes it back.
func fileLogTextDeltaFileApply(driver *FileLogFileTreeInMemory, delta FileLogReOperationFileTextDeltaApply) error {
	file, err := driver.FileSnapshotRead(delta.PathText)
	if err != nil {
		return err
	}
	lines, err := FileLogTextDeltaHunksApply(FileLogTextLinesSplit(file.Bytes), delta.Hunks)
	if err != nil {
		return err
	}
	var content strings.Builder
	for _, line := range lines {
		content.WriteString(string(line))
	}
	return driver.FileBytesWrite(delta.PathText, []byte(content.String()))
}
