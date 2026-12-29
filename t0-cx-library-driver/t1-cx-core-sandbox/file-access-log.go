package sandbox

import (
	"fmt"
	"io"
)

// FileAccessLog is the file log of one program run, which os.FileAccessLogEnabledSetFon and cx
// --debug-file-access turn on. The path a program passes carries it to the
// file operations, so programs that run at the same time log apart. The zero
// value and nil log nothing.
type FileAccessLog struct {
	// FileAccessLogWriter takes one line for each file operation, nil for none.
	FileAccessLogWriter io.Writer
}

// fileLogEnabled reports whether the file operations are logged.
func (fileLog *FileAccessLog) fileLogEnabled() bool {
	return fileLog != nil && fileLog.FileAccessLogWriter != nil
}

// fileLogPrint prints one line of the file log that os.FileAccessLogEnabledSetFon turns on: the
// operation on cxProgramFilePathText in root, or its failure when fileError is not nil.
// A writer that fails gets no more lines, as the log is advice.
// VIOLATION STRHOT-357: B, the file log text, only while os.FileAccessLogEnabledSetFon has turned it on, #412.
func (fileLog *FileAccessLog) fileLogPrint(operation FileOperationCode, fileSystem FileSystem, pathText []byte, fileError *FileError) {
	var err error
	switch {
	case fileError != nil && operation == FileOperationPathValidate:
		_, err = fmt.Fprintf(fileLog.FileAccessLogWriter, "program path rejected: %s\n", fileError.FileErrorTextOf(pathText))
	case fileError != nil:
		_, err = fmt.Fprintf(fileLog.FileAccessLogWriter, "program file operation %d failed: %s\n", operation, fileError.FileErrorTextOf(pathText))
	default:
		_, err = fmt.Fprintf(fileLog.FileAccessLogWriter, "%s '%s' in '%s'\n", fileOperationName(operation), pathText, fileSystem.FileSystemName())
	}
	if err != nil {
		fileLog.FileAccessLogWriter = nil
	}
}
