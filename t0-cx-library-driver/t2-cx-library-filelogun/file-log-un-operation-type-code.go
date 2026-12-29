package filelogun

// FileLogUnOperationTypeCode says which field of a FileLogUnOperation holds it.
// In JSON it is the name after FileLogUnOperationTypeCode, such as FileCreate.
type FileLogUnOperationTypeCode int

// The kinds of file system operation. The zero kind is no operation.
const (
	FileLogUnOperationTypeCodeFileCreate FileLogUnOperationTypeCode = iota + 1
	FileLogUnOperationTypeCodeFileMove
	FileLogUnOperationTypeCodeFileTextDeltaApply
	FileLogUnOperationTypeCodeFileBytesAppend
	FileLogUnOperationTypeCodeFileBytesInsert
	FileLogUnOperationTypeCodeFileBytesRemove
	FileLogUnOperationTypeCodeFileRemove
	FileLogUnOperationTypeCodeDirectoryCreate
	FileLogUnOperationTypeCodeDirectoryRemove
	FileLogUnOperationTypeCodeFileModeSet
)

// fileLogUnOperationTypeCodeTexts are the JSON names of the kinds. They leave
// the process, so they are never renamed.
var fileLogUnOperationTypeCodeTexts = map[FileLogUnOperationTypeCode]string{
	FileLogUnOperationTypeCodeFileCreate:         "FileCreate",
	FileLogUnOperationTypeCodeFileMove:           "FileMove",
	FileLogUnOperationTypeCodeFileTextDeltaApply: "FileTextDeltaApply",
	FileLogUnOperationTypeCodeFileBytesAppend:    "FileBytesAppend",
	FileLogUnOperationTypeCodeFileBytesInsert:    "FileBytesInsert",
	FileLogUnOperationTypeCodeFileBytesRemove:    "FileBytesRemove",
	FileLogUnOperationTypeCodeFileRemove:         "FileRemove",
	FileLogUnOperationTypeCodeDirectoryCreate:    "DirectoryCreate",
	FileLogUnOperationTypeCodeDirectoryRemove:    "DirectoryRemove",
	FileLogUnOperationTypeCodeFileModeSet:        "FileModeSet",
}
