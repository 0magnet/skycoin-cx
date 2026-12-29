// VIOLATION HOST-014: F, passes the open flags of the host, whose numbers differ by system.
// cx-host-abi.file_open-write replaces it.

package sandbox

import (
	"io"
	"os"
	"sort"
	"unsafe"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
)

// CxProgramFilePathLengthMaximum is the longest path a program may pass, in bytes. Synth
// set "Path lengths max of 255 characters" on 2026-12-08, #414.
const CxProgramFilePathLengthMaximum = 255

// A program path holds only printable ASCII, the bytes from space to tilde,
// as Synth set "Unicode banned in path names" on 2026-12-08, #414.
const (
	pathByteAsciiPrintableFirstCode = 0x20
	pathByteAsciiPrintableLastCode  = 0x7e
)

// pathCleanAppend appends the shortest path equal to the relative path in
// cxProgramFilePathText, the result of path.Clean in go/src/path/path.go, without a Go string.
func pathCleanAppend(dst []byte, pathText []byte) []byte {
	start := len(dst)
	dotdot := start
	for r := 0; r < len(pathText); {
		switch {
		case pathText[r] == '/':
			r++
		case pathText[r] == '.' && (r+1 == len(pathText) || pathText[r+1] == '/'):
			r++
		case pathText[r] == '.' && pathText[r+1] == '.' && (r+2 == len(pathText) || pathText[r+2] == '/'):
			r += 2
			switch {
			case len(dst) > dotdot:
				w := len(dst) - 1
				for w > dotdot && dst[w] != '/' {
					w--
				}
				dst = dst[:w]
			default:
				if len(dst) > start {
					dst = append(dst, '/')
				}
				dst = append(dst, '.', '.')
				dotdot = len(dst)
			}
		default:
			if len(dst) > start {
				dst = append(dst, '/')
			}
			for ; r < len(pathText) && pathText[r] != '/'; r++ {
				dst = append(dst, pathText[r])
			}
		}
	}
	if len(dst) == start {
		dst = append(dst, '.')
	}
	return dst
}

func pathDriveLetter(letter byte) bool {
	return letter >= 'A' && letter <= 'Z' || letter >= 'a' && letter <= 'z'
}

func pathReject(fileLog *FileAccessLog, code FileErrorCode, reason FilePathReason, pathBytes []byte) (CxProgramFilePath, *FileError) {
	fileError := &FileError{
		FileErrorCode:      code,
		FileErrorOperation: FileOperationPathValidate,
		FileErrorReason:    reason,
	}
	if fileLog.fileLogEnabled() {
		fileLog.fileLogPrint(FileOperationPathValidate, nil, pathBytes, fileError)
	}
	return CxProgramFilePath{}, fileError
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func rootCheck(fileSystem FileSystem, operation FileOperationCode) *FileError {
	if fileSystem != nil {
		return nil
	}
	return &FileError{
		FileErrorCode:      FileErrorCodeSandboxRootMissing,
		FileErrorOperation: operation,
		FileErrorReason:    FilePathReasonRootMissing,
	}
}

// FileOpen opens a program path for reading inside root.
// VIOLATION STRHOT-272: B, the path to os.Root.Open as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func FileOpen(fileSystem FileSystem, programPath CxProgramFilePath) (filetable.HostOpenFile, *FileError) {
	if fileError := rootCheck(fileSystem, FileOperationOpen); fileError != nil {
		return nil, fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationOpen, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	file, err := fileSystem.FileSystemFileOpen(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText))), os.O_RDONLY)
	if err != nil {
		return nil, pathFileError(FileOperationOpen, programPath, err)
	}
	return file, nil
}

// FileCreate creates or truncates a program path inside root.
// VIOLATION STRHOT-270: B, the path to os.Root.Create as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func FileCreate(fileSystem FileSystem, programPath CxProgramFilePath) (filetable.HostOpenFile, *FileError) {
	if fileError := rootCheck(fileSystem, FileOperationCreate); fileError != nil {
		return nil, fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationCreate, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	file, err := fileSystem.FileSystemFileOpen(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText))), os.O_RDWR|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return nil, pathFileError(FileOperationCreate, programPath, err)
	}
	return file, nil
}

// FileOpenReadWrite opens a program path inside root for
// reading and writing at any offset, creating it when it does not exist and
// keeping its content when it does.
// VIOLATION STRHOT-349: B, the path to os.Root.OpenFile as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func FileOpenReadWrite(fileSystem FileSystem, programPath CxProgramFilePath) (filetable.HostOpenFile, *FileError) {
	if fileError := rootCheck(fileSystem, FileOperationOpenReadWrite); fileError != nil {
		return nil, fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationOpenReadWrite, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	file, err := fileSystem.FileSystemFileOpen(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText))), os.O_RDWR|os.O_CREATE)
	if err != nil {
		return nil, pathFileError(FileOperationOpenReadWrite, programPath, err)
	}
	return file, nil
}

// FileRemove removes a program path inside root, a file or an
// empty directory. A symlink is removed itself, never what it points to.
// VIOLATION STRHOT-350: B, the path to os.Root.Remove as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func FileRemove(fileSystem FileSystem, programPath CxProgramFilePath) *FileError {
	if fileError := rootCheck(fileSystem, FileOperationRemove); fileError != nil {
		return fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationRemove, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	if err := fileSystem.FileSystemFileRemove(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText)))); err != nil {
		return pathFileError(FileOperationRemove, programPath, err)
	}
	return nil
}

// DirectoryCreate creates the directory at a program path inside root and
// every missing directory above it. An existing directory is no failure.
// VIOLATION STRHOT-365: B, the path to os.Root.MkdirAll as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func DirectoryCreate(fileSystem FileSystem, programPath CxProgramFilePath) *FileError {
	if fileError := rootCheck(fileSystem, FileOperationDirectoryCreate); fileError != nil {
		return fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationDirectoryCreate, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	if err := fileSystem.FileSystemDirectoryTreeCreate(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText)))); err != nil {
		return pathFileError(FileOperationDirectoryCreate, programPath, err)
	}
	return nil
}

// DirectoryRemove removes the file or directory at a program path inside
// root and everything below it. It refuses the sandbox root itself.
// VIOLATION STRHOT-366: B, the path to os.Root.RemoveAll as a view of pool bytes, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func DirectoryRemove(fileSystem FileSystem, programPath CxProgramFilePath) *FileError {
	if fileError := rootCheck(fileSystem, FileOperationDirectoryRemove); fileError != nil {
		return fileError
	}
	if len(programPath.cxProgramFilePathText) == 1 && programPath.cxProgramFilePathText[0] == '.' {
		fileError := &FileError{
			FileErrorCode:      FileErrorCodePathInvalid,
			FileErrorOperation: FileOperationDirectoryRemove,
			FileErrorReason:    FilePathReasonSandboxRoot,
		}
		if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
			programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationDirectoryRemove, nil, programPath.cxProgramFilePathText, fileError)
		}
		return fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationDirectoryRemove, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	if err := fileSystem.FileSystemDirectoryTreeRemove(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText)))); err != nil {
		return pathFileError(FileOperationDirectoryRemove, programPath, err)
	}
	return nil
}

// DirectoryList appends the names of the entries of the directory at a
// program path inside root to dst, sorted, one per line, each ending in a
// new line and a directory name in '/' before it.
// VIOLATION STRHOT-367: B, the path to os.Root.Open as a view of pool bytes, and the entry names Go gives as strings, sorted and copied out, #412.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func DirectoryList(dst []byte, fileSystem FileSystem, programPath CxProgramFilePath) ([]byte, *FileError) {
	if fileError := rootCheck(fileSystem, FileOperationDirectoryList); fileError != nil {
		return dst, fileError
	}
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(FileOperationDirectoryList, fileSystem, programPath.cxProgramFilePathText, nil)
	}
	entries, err := fileSystem.FileSystemDirectoryEntriesRead(FileSystemPathText(unsafe.String(unsafe.SliceData(programPath.cxProgramFilePathText), len(programPath.cxProgramFilePathText))))
	if err != nil {
		return dst, pathFileError(FileOperationDirectoryList, programPath, err)
	}
	sort.Slice(entries, func(left int, right int) bool {
		return entries[left].FileSystemDirectoryEntryName < entries[right].FileSystemDirectoryEntryName
	})
	for _, entry := range entries {
		dst = append(dst, entry.FileSystemDirectoryEntryName...)
		if entry.FileSystemDirectoryEntryDirectory {
			dst = append(dst, '/')
		}
		dst = append(dst, '\n')
	}
	return dst, nil
}

// FileRead reads a whole program path inside root.
func FileRead(fileSystem FileSystem, programPath CxProgramFilePath) ([]byte, *FileError) {
	file, fileError := FileOpen(fileSystem, programPath)
	if fileError != nil {
		fileError.FileErrorOperation = FileOperationRead
		return nil, fileError
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, pathFileError(FileOperationRead, programPath, err)
	}
	return content, nil
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func pathFileError(operation FileOperationCode, programPath CxProgramFilePath, err error) *FileError {
	fileError := fileErrorFromFileSystemError(operation, programPath.cxProgramFilePathText, err)
	if programPath.cxProgramFilePathFileLog.fileLogEnabled() {
		programPath.cxProgramFilePathFileLog.fileLogPrint(operation, nil, programPath.cxProgramFilePathText, fileError)
	}
	return fileError
}

func fileOperationName(operation FileOperationCode) FileAccessLogOperationNameText {
	switch operation {
	case FileOperationOpen:
		return "FileOpen: Opening"
	case FileOperationCreate:
		return "FileCreate: Creating"
	case FileOperationOpenReadWrite:
		return "FileOpenReadWrite: Opening"
	case FileOperationRemove:
		return "FileRemove: Removing"
	case FileOperationDirectoryCreate:
		return "DirectoryCreate: Creating"
	case FileOperationDirectoryRemove:
		return "DirectoryRemove: Removing"
	case FileOperationDirectoryList:
		return "DirectoryList: Listing"
	}
	return "file operation"
}

// pathByteOutsidePrintableAsciiIndexFind returns the offset of the first
// byte of pathBytes that is not printable ASCII, or -1.
func pathByteOutsidePrintableAsciiIndexFind(pathBytes []byte) int {
	for index := 0; index < len(pathBytes); index++ {
		if pathBytes[index] < pathByteAsciiPrintableFirstCode || pathBytes[index] > pathByteAsciiPrintableLastCode {
			return index
		}
	}
	return -1
}
