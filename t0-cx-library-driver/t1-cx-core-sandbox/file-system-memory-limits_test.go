package sandbox

import (
	"io"
	"math"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-filetable"
)

func limitsTestPath(t *testing.T, text string) CxProgramFilePath {
	t.Helper()
	programPath, fileError := CxProgramFilePathFromBytesMakeFof([]byte(text))
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf([]byte(text)))
	}
	return programPath
}

// limitsTestCreate creates the file text and checks the code of its failure.
func limitsTestCreate(t *testing.T, fileSystem FileSystem, text string, want FileErrorCode) filetable.HostOpenFile {
	t.Helper()
	file, fileError := FileCreate(fileSystem, limitsTestPath(t, text))
	if fileError == nil {
		fileError = &FileError{}
	}
	if fileError.FileErrorCode != want {
		t.Fatalf("create %s: code %d, want %d", text, fileError.FileErrorCode, want)
	}
	return file
}

func limitsTestWrite(t *testing.T, file filetable.HostOpenFile, position int64, byteCount int, writtenWant int, want FileErrorCode) {
	t.Helper()
	if _, err := file.Seek(position, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	written, err := file.Write(make([]byte, byteCount))
	var code FileErrorCode
	if err != nil {
		code = FileErrorWrap(FileOperationWrite, "", err).FileErrorCode
	}
	if code != want || written != writtenWant {
		t.Fatalf("write of %d bytes at %d: %d written, code %d, want %d and %d", byteCount, position, written, code, writtenWant, want)
	}
}

func limitsTestClose(t *testing.T, file filetable.HostOpenFile) {
	t.Helper()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// A removed file counts until it is closed, so a program cannot keep more than
// the limits, and a refused call leaves room for a smaller one.
func TestFunctionalFileSystemMemoryLimits(t *testing.T) {
	fileSystem := FileSystemMemoryMake()
	fileSystem.FileSystemMemoryLimitsSet(3, 100)
	if fileError := DirectoryCreate(fileSystem, limitsTestPath(t, "d")); fileError != nil {
		t.Fatal(fileError.FileErrorText)
	}
	first := limitsTestCreate(t, fileSystem, "d/first", 0)
	second := limitsTestCreate(t, fileSystem, "second", 0)
	limitsTestCreate(t, fileSystem, "third", FileErrorCodeDirectoryEntryCountMaximum)
	if fileError := DirectoryCreate(fileSystem, limitsTestPath(t, "e")); fileError == nil || fileError.FileErrorCode != FileErrorCodeDirectoryEntryCountMaximum {
		t.Errorf("a directory over the limit gives %v", fileError)
	}
	limitsTestWrite(t, first, 0, 60, 60, 0)
	limitsTestWrite(t, second, 0, 41, 40, FileErrorCodeByteCountMaximum)
	content := make([]byte, 41)
	if _, err := second.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if count, err := second.Read(content); count != 40 || err != nil {
		t.Errorf("a write over the limit left %d bytes, %v", count, err)
	}
	limitsTestWrite(t, second, 30, 10, 10, 0)
	limitsTestWrite(t, second, 0, 40, 40, 0)
	limitsTestWrite(t, second, 40, 1, 0, FileErrorCodeByteCountMaximum)

	if fileError := FileRemove(fileSystem, limitsTestPath(t, "d/first")); fileError != nil {
		t.Fatal(fileError.FileErrorText)
	}
	limitsTestCreate(t, fileSystem, "third", FileErrorCodeDirectoryEntryCountMaximum)
	limitsTestWrite(t, second, 40, 1, 0, FileErrorCodeByteCountMaximum)
	limitsTestClose(t, first)
	third := limitsTestCreate(t, fileSystem, "third", 0)
	limitsTestWrite(t, third, 0, 60, 60, 0)

	// A file that is created again starts empty and gives its bytes back.
	limitsTestClose(t, limitsTestCreate(t, fileSystem, "third", 0))
	limitsTestWrite(t, second, 40, 60, 60, 0)
	limitsTestClose(t, second)
	limitsTestClose(t, third)
	if fileError := DirectoryRemove(fileSystem, limitsTestPath(t, "d")); fileError != nil {
		t.Fatal(fileError.FileErrorText)
	}
	fileSystem.FileSystemMemoryDirectoryEntryWriteFon("second", false, make([]byte, 99))
	last := limitsTestCreate(t, fileSystem, "last", 0)
	limitsTestWrite(t, last, 0, 2, 1, FileErrorCodeByteCountMaximum)
	limitsTestWrite(t, last, 0, 1, 1, 0)
	limitsTestClose(t, last)
}

// Without limits of the caller a write far past the end fails and does not end
// the process. A write of no bytes leaves the size, as the OS does.
func TestFunctionalFileSystemMemoryWriteFar(t *testing.T) {
	file := limitsTestCreate(t, FileSystemMemoryMake(), "a", 0)
	for _, position := range []int64{1 << 62, math.MaxInt64, FileSystemMemoryByteCountMaximumDefault} {
		limitsTestWrite(t, file, position, 1, 0, FileErrorCodeByteCountMaximum)
	}
	limitsTestWrite(t, file, 50, 0, 0, 0)
	if size, err := file.Seek(0, io.SeekEnd); size != 0 || err != nil {
		t.Errorf("the file has %d bytes, %v", size, err)
	}
}
