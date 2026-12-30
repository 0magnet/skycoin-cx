package filelogre

// FileLogReOperationTypeCode says which field of a FileLogReOperation holds it.
// In JSON it is the name after FileLogReOperationTypeCode, such as FileCreate.
type FileLogReOperationTypeCode int

// The kinds of file system operation. The zero kind is no operation.
const (
	FileLogReOperationTypeCodeFileCreate FileLogReOperationTypeCode = iota + 1
	FileLogReOperationTypeCodeFileMove
	FileLogReOperationTypeCodeFileTextDeltaApply
	FileLogReOperationTypeCodeFileBytesAppend
	FileLogReOperationTypeCodeFileBytesInsert
	FileLogReOperationTypeCodeFileBytesRemove
	FileLogReOperationTypeCodeFileRemove
	FileLogReOperationTypeCodeDirectoryCreate
	FileLogReOperationTypeCodeDirectoryRemove
	FileLogReOperationTypeCodeFileModeSet
)

// fileLogReOperationTypeCodeTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var fileLogReOperationTypeCodeTexts = map[FileLogReOperationTypeCode]string{
	FileLogReOperationTypeCodeFileCreate:         "FileCreate",
	FileLogReOperationTypeCodeFileMove:           "FileMove",
	FileLogReOperationTypeCodeFileTextDeltaApply: "FileTextDeltaApply",
	FileLogReOperationTypeCodeFileBytesAppend:    "FileBytesAppend",
	FileLogReOperationTypeCodeFileBytesInsert:    "FileBytesInsert",
	FileLogReOperationTypeCodeFileBytesRemove:    "FileBytesRemove",
	FileLogReOperationTypeCodeFileRemove:         "FileRemove",
	FileLogReOperationTypeCodeDirectoryCreate:    "DirectoryCreate",
	FileLogReOperationTypeCodeDirectoryRemove:    "DirectoryRemove",
	FileLogReOperationTypeCodeFileModeSet:        "FileModeSet",
}
