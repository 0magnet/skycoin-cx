package sandbox

import (
	"bytes"
)

// CxProgramFilePath is a path a running CX program passes to a file opcode, validated to
// stay inside the sandbox root, see #414 and #433. It views the cleaned bytes
// that CxProgramFilePathInBufferMakeFon appended, which the calling library keeps in its pool (D139).
type CxProgramFilePath struct {
	cxProgramFilePathText    []byte
	cxProgramFilePathFileLog *FileAccessLog
}

// CxProgramFilePathTextReadFof returns the cleaned, slash separated path. The caller must not write
// to it.
func (programPath CxProgramFilePath) CxProgramFilePathTextReadFof() []byte {
	return programPath.cxProgramFilePathText
}

// CxProgramFilePathFromBytesMakeFof validates a path read from program memory and returns it
// cleaned in new bytes.
func CxProgramFilePathFromBytesMakeFof(pathBytes []byte) (CxProgramFilePath, *FileError) {
	return CxProgramFilePathInBufferMakeFon(nil, pathBytes)
}

// CxProgramFilePathInBufferMakeFon validates a path read from program memory and appends it cleaned
// to dst, returning a Path that views the appended bytes. It must be
// relative, use only '/' and not start with ".." once cleaned.
func CxProgramFilePathInBufferMakeFon(dst []byte, pathBytes []byte) (CxProgramFilePath, *FileError) {
	return CxProgramFilePathInBufferWithFileAccessLogMakeFon(dst, pathBytes, nil)
}

// CxProgramFilePathInBufferWithFileAccessLogMakeFon is CxProgramFilePathInBufferMakeFon for a program with the file log fileLog, which
// gets a refused path and every operation on the Path it returns.
func CxProgramFilePathInBufferWithFileAccessLogMakeFon(dst []byte, pathBytes []byte, fileLog *FileAccessLog) (CxProgramFilePath, *FileError) {
	switch {
	case len(pathBytes) == 0:
		return pathReject(fileLog, FileErrorCodePathInvalid, FilePathReasonEmpty, pathBytes)
	case len(pathBytes) > CxProgramFilePathLengthMaximum:
		return pathReject(fileLog, FileErrorCodePathInvalid, FilePathReasonTooLong, pathBytes)
	case bytes.IndexByte(pathBytes, 0) >= 0:
		return pathReject(fileLog, FileErrorCodePathInvalid, FilePathReasonNul, pathBytes)
	case pathByteOutsidePrintableAsciiIndexFind(pathBytes) >= 0:
		return pathReject(fileLog, FileErrorCodePathInvalid, FilePathReasonByteOutsidePrintableAscii, pathBytes)
	case bytes.IndexByte(pathBytes, '\\') >= 0:
		return pathReject(fileLog, FileErrorCodePathInvalid, FilePathReasonBackslash, pathBytes)
	case pathBytes[0] == '/':
		return pathReject(fileLog, FileErrorCodePathOutsideSandbox, FilePathReasonAbsolute, pathBytes)
	case len(pathBytes) >= 2 && pathBytes[1] == ':' && pathDriveLetter(pathBytes[0]):
		return pathReject(fileLog, FileErrorCodePathOutsideSandbox, FilePathReasonVolume, pathBytes)
	}
	start := len(dst)
	dst = pathCleanAppend(dst, pathBytes)
	cleaned := dst[start:len(dst):len(dst)]
	if len(cleaned) == 2 && cleaned[0] == '.' && cleaned[1] == '.' || len(cleaned) >= 3 && cleaned[0] == '.' && cleaned[1] == '.' && cleaned[2] == '/' {
		return pathReject(fileLog, FileErrorCodePathOutsideSandbox, FilePathReasonLeavesSandbox, pathBytes)
	}
	return CxProgramFilePath{cxProgramFilePathText: cleaned, cxProgramFilePathFileLog: fileLog}, nil
}

// CxProgramFilePathWithOtherBytesMakeFof returns programPath viewing text, which holds the same bytes, as
// when the caller has interned them in its pool. Other bytes give the empty
// Path, which no file operation accepts.
func CxProgramFilePathWithOtherBytesMakeFof(programPath CxProgramFilePath, text []byte) CxProgramFilePath {
	if !bytes.Equal(programPath.cxProgramFilePathText, text) {
		return CxProgramFilePath{}
	}
	return CxProgramFilePath{cxProgramFilePathText: text, cxProgramFilePathFileLog: programPath.cxProgramFilePathFileLog}
}
