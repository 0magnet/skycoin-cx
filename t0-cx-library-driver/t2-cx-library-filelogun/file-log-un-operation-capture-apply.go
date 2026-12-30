package filelogun

import (
	"bytes"
	"encoding/json"
	"fmt"

	filelogdriver "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-library-filelogdriver"
	filelogre "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-library-filelogre"
)

// FileLogUnOperationPairCapture reads from the driver what a Re operation
// would destroy, changing nothing, and returns the Un operation with its undo.
func FileLogUnOperationPairCapture(driver *filelogdriver.FileLogFileTreeInMemory, operation filelogre.FileLogReOperation) (FileLogUnOperationPair, error) {
	switch operation.TypeCode {
	case filelogre.FileLogReOperationTypeCodeFileCreate:
		create := FileLogUnOperationFileCreate(operation.FileCreate)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileCreate, FileCreate: create},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: create.PathText, RemovedFile: create.CreatedFile}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileMove:
		move := FileLogUnOperationFileMove{SourcePathText: operation.FileMove.SourcePathText, TargetPathText: operation.FileMove.TargetPathText}
		if overwritten, err := driver.FileSnapshotRead(move.TargetPathText); err == nil {
			move.TargetOverwrittenFile = &overwritten
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: move},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileMove, FileMove: FileLogUnOperationFileMove{
				SourcePathText:        move.TargetPathText,
				TargetPathText:        move.SourcePathText,
				SourceReplacementFile: move.TargetOverwrittenFile,
			}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileTextDeltaApply:
		delta := FileLogUnOperationFileTextDeltaApply(operation.FileTextDeltaApply)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: delta},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: FileLogUnOperationFileTextDeltaApply{
				PathText: delta.PathText,
				Hunks:    filelogre.FileLogTextDeltaHunksInvert(delta.Hunks),
			}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileBytesAppend:
		appended := FileLogUnOperationFileBytesAppend(operation.FileBytesAppend)
		byteCount, err := driver.FileByteCountRead(appended.PathText)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesAppend, FileBytesAppend: appended},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: appended.PathText, OffsetIndex: byteCount, RemovedBytes: appended.Bytes}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileBytesInsert:
		insert := FileLogUnOperationFileBytesInsert(operation.FileBytesInsert)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesInsert, FileBytesInsert: insert},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: insert.PathText, OffsetIndex: insert.OffsetIndex, RemovedBytes: insert.Bytes}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileBytesRemove:
		remove := operation.FileBytesRemove
		removed, err := driver.FileBytesRead(remove.PathText, remove.OffsetIndex, remove.RemovedByteCount)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesRemove, FileBytesRemove: FileLogUnOperationFileBytesRemove{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, RemovedBytes: removed}},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileBytesInsert, FileBytesInsert: FileLogUnOperationFileBytesInsert{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, Bytes: removed}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileRemove:
		filePath := operation.FileRemove.PathText
		removed, err := driver.FileSnapshotRead(filePath)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileRemove, FileRemove: FileLogUnOperationFileRemove{PathText: filePath, RemovedFile: removed}},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileCreate, FileCreate: FileLogUnOperationFileCreate{PathText: filePath, CreatedFile: removed}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeDirectoryCreate:
		create := FileLogUnOperationDirectoryCreate(operation.DirectoryCreate)
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeDirectoryCreate, DirectoryCreate: create},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: create.PathText, RemovedDirectory: create.CreatedDirectory}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeDirectoryRemove:
		directoryPath := operation.DirectoryRemove.PathText
		removed, err := driver.DirectorySnapshotRead(directoryPath)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeDirectoryRemove, DirectoryRemove: FileLogUnOperationDirectoryRemove{PathText: directoryPath, RemovedDirectory: removed}},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeDirectoryCreate, DirectoryCreate: FileLogUnOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: removed}},
		}, nil
	case filelogre.FileLogReOperationTypeCodeFileModeSet:
		modeSet := operation.FileModeSet
		previous, err := driver.FileLogFileTreeInMemoryPermissionCodeReadFof(modeSet.PathText)
		if err != nil {
			return FileLogUnOperationPair{}, err
		}
		return FileLogUnOperationPair{
			Redo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: modeSet.PermissionCode, PreviousPermissionCode: previous}},
			Undo: FileLogUnOperation{TypeCode: FileLogUnOperationTypeCodeFileModeSet, FileModeSet: FileLogUnOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: previous, PreviousPermissionCode: modeSet.PermissionCode}},
		}, nil
	}
	return FileLogUnOperationPair{}, fmt.Errorf("%w: unknown operation kind %d", filelogdriver.FileLogOperationInvalidError, int(operation.TypeCode))
}

// ReOperationConvert returns the operation without what it destroys. A
// FileMove loses its SourceReplacementFile, which only an undo sets.
func (operation FileLogUnOperation) ReOperationConvert() filelogre.FileLogReOperation {
	switch operation.TypeCode {
	case FileLogUnOperationTypeCodeFileCreate:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate(operation.FileCreate)}
	case FileLogUnOperationTypeCodeFileMove:
		move := operation.FileMove
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: move.SourcePathText, TargetPathText: move.TargetPathText}}
	case FileLogUnOperationTypeCodeFileTextDeltaApply:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply(operation.FileTextDeltaApply)}
	case FileLogUnOperationTypeCodeFileBytesAppend:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend(operation.FileBytesAppend)}
	case FileLogUnOperationTypeCodeFileBytesInsert:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert(operation.FileBytesInsert)}
	case FileLogUnOperationTypeCodeFileBytesRemove:
		remove := operation.FileBytesRemove
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: remove.PathText, OffsetIndex: remove.OffsetIndex, RemovedByteCount: len(remove.RemovedBytes)}}
	case FileLogUnOperationTypeCodeFileRemove:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: operation.FileRemove.PathText}}
	case FileLogUnOperationTypeCodeDirectoryCreate:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate(operation.DirectoryCreate)}
	case FileLogUnOperationTypeCodeDirectoryRemove:
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: operation.DirectoryRemove.PathText}}
	case FileLogUnOperationTypeCodeFileModeSet:
		modeSet := operation.FileModeSet
		return filelogre.FileLogReOperation{TypeCode: filelogre.FileLogReOperationTypeCodeFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: modeSet.PathText, PermissionCode: modeSet.PermissionCode}}
	}
	return filelogre.FileLogReOperation{}
}

// FileLogUnOperationApply applies a Un operation when what it says it
// destroys is what the driver holds, else changes nothing and returns a conflict.
func FileLogUnOperationApply(driver *filelogdriver.FileLogFileTreeInMemory, operation FileLogUnOperation) (FileLogUnOperationPair, error) {
	captured, err := fileLogUnOperationPairRecapture(driver, operation)
	if err != nil {
		return FileLogUnOperationPair{}, err
	}
	if !fileLogUnOperationsEqual(captured.Redo, operation) {
		return FileLogUnOperationPair{}, fmt.Errorf("%w: the operation was made on another tree", filelogdriver.FileLogOperationConflictError)
	}
	return captured, fileLogUnOperationMutate(driver, operation)
}

// fileLogUnOperationPairRecapture captures the pair of a Un operation again
// from the driver, keeping the SourceReplacementFile of a move.
func fileLogUnOperationPairRecapture(driver *filelogdriver.FileLogFileTreeInMemory, operation FileLogUnOperation) (FileLogUnOperationPair, error) {
	pair, err := FileLogUnOperationPairCapture(driver, operation.ReOperationConvert())
	if err != nil || operation.TypeCode != FileLogUnOperationTypeCodeFileMove || operation.FileMove.SourceReplacementFile == nil {
		return pair, err
	}
	pair.Redo.FileMove.SourceReplacementFile = operation.FileMove.SourceReplacementFile
	pair.Undo.FileMove.TargetOverwrittenFile = operation.FileMove.SourceReplacementFile
	return pair, nil
}

// fileLogUnOperationMutate changes the driver by a Un operation, or changes
// nothing and returns the error.
func fileLogUnOperationMutate(driver *filelogdriver.FileLogFileTreeInMemory, operation FileLogUnOperation) error {
	replacement := operation.FileMove.SourceReplacementFile
	if operation.TypeCode != FileLogUnOperationTypeCodeFileMove || replacement == nil {
		return filelogre.FileLogReOperationApply(driver, operation.ReOperationConvert())
	}
	if err := replacement.PermissionCode.RangeCheck(); err != nil {
		return err
	}
	if err := filelogre.FileLogReOperationApply(driver, operation.ReOperationConvert()); err != nil {
		return err
	}
	return driver.FileCreate(operation.FileMove.SourcePathText, *replacement)
}

// fileLogUnOperationsEqual compares the JSON forms, where an empty slice and
// a nil one are the same.
func fileLogUnOperationsEqual(left, right FileLogUnOperation) bool {
	leftEncoded, leftErr := json.Marshal(left)
	rightEncoded, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftEncoded, rightEncoded)
}
