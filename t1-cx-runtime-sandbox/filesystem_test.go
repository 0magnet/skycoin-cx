package sandbox

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

// fileSystemTranscript runs one sequence of file operations on fileSystem
// and returns what each gave, with failures as their FileErrorCode.
func fileSystemTranscript(t *testing.T, fileSystem FileSystem) string {
	t.Helper()
	var out strings.Builder
	record := func(step string, fileError *FileError) {
		code := 0
		if fileError != nil {
			code = int(fileError.FileErrorCode)
		}
		fmt.Fprintf(&out, "%s %d\n", step, code)
	}
	file, fileError := FileCreate(fileSystem, programPathMust(t, "a.txt"))
	record("create", fileError)
	if file != nil {
		if _, err := file.Write([]byte("hello")); err != nil {
			t.Fatal(err)
		}
		_, err := file.Seek(-1, io.SeekStart)
		fmt.Fprintf(&out, "seek before start fails %v\n", err != nil)
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
	content, fileError := FileRead(fileSystem, programPathMust(t, "a.txt"))
	record("read "+string(content), fileError)
	_, fileError = FileOpen(fileSystem, programPathMust(t, "missing"))
	record("open missing", fileError)
	_, fileError = FileCreate(fileSystem, programPathMust(t, "missing/a.txt"))
	record("create in missing", fileError)
	record("mkdir", DirectoryCreate(fileSystem, programPathMust(t, "d/e")))
	record("mkdir over file", DirectoryCreate(fileSystem, programPathMust(t, "a.txt")))
	_, fileError = FileCreate(fileSystem, programPathMust(t, "d"))
	record("create over directory", fileError)
	record("remove full", FileRemove(fileSystem, programPathMust(t, "d")))
	listing, fileError := DirectoryList(nil, fileSystem, programPathMust(t, "."))
	record("list\n"+string(listing), fileError)
	_, fileError = DirectoryList(nil, fileSystem, programPathMust(t, "a.txt"))
	record("list file", fileError)
	record("remove tree", DirectoryRemove(fileSystem, programPathMust(t, "d")))
	record("remove tree missing", DirectoryRemove(fileSystem, programPathMust(t, "d")))
	record("remove missing", FileRemove(fileSystem, programPathMust(t, "d")))
	return out.String()
}

// The ram disk gives the results of the OS backing (decision D170).
func TestFileSystemMemoryMatchesOs(t *testing.T) {
	osBacking, fileError := FileSystemOsOpen(t.TempDir())
	if fileError != nil {
		t.Fatal(fileError.FileErrorTextOf(nil))
	}
	t.Cleanup(func() {
		if err := FileSystemClose(osBacking); err != nil {
			t.Error(err)
		}
	})
	want := fileSystemTranscript(t, osBacking)
	if got := fileSystemTranscript(t, FileSystemMemoryMake()); got != want {
		t.Errorf("ram disk gave\n%s\nOS backing gave\n%s", got, want)
	}
}
