package sandboxfiles

import (
	"errors"
	"io"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	hostpath "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths"
)

// A file in memory answers ReadAt and WriteAt as a file of the OS does, and both keep the
// position.
func TestFunctionalFileReadWriteAtOffset(t *testing.T) {
	root, err := hostpath.SandboxRootNew(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	onDisk, fileError := FileSystemOsOpen(root)
	if fileError != nil {
		t.Fatal(fileError.FileErrorText)
	}
	t.Cleanup(func() {
		if err := FileSystemClose(onDisk); err != nil {
			t.Error(err)
		}
	})
	for _, fileSystem := range []sandbox.FileSystem{onDisk, sandbox.FileSystemMemoryMake()} {
		programPath, fileError := sandbox.CxProgramFilePathFromBytesMakeFof([]byte("file"))
		if fileError != nil {
			t.Fatal(fileError.FileErrorText)
		}
		file, fileError := sandbox.FileCreate(fileSystem, programPath)
		if fileError != nil {
			t.Fatal(fileError.FileErrorText)
		}
		if _, err := file.Write([]byte("ab")); err != nil {
			t.Fatal(err)
		}
		if count, err := file.WriteAt([]byte("ef"), 4); count != 2 || err != nil {
			t.Errorf("write past the end: %d %v", count, err)
		}
		buffer := make([]byte, 8)
		if count, err := file.ReadAt(buffer, 1); string(buffer[:count]) != "b\x00\x00ef" || !errors.Is(err, io.EOF) {
			t.Errorf("read to the end: %q %v", buffer[:count], err)
		}
		if count, err := file.ReadAt(buffer, 6); count != 0 || !errors.Is(err, io.EOF) {
			t.Errorf("read at the end: %d %v", count, err)
		}
		if count, err := file.ReadAt(buffer[:0], 9); count != 0 || err != nil {
			t.Errorf("read of nothing: %d %v", count, err)
		}
		if _, err := file.ReadAt(buffer, -1); err == nil {
			t.Error("read at a negative offset gives no error")
		}
		if _, err := file.WriteAt(buffer, -1); err == nil {
			t.Error("write at a negative offset gives no error")
		}
		if position, err := file.Seek(0, io.SeekCurrent); position != 2 || err != nil {
			t.Errorf("position %d %v, want 2", position, err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := file.ReadAt(buffer, 0); err == nil {
			t.Error("read of a closed file gives no error")
		}
		reading, fileError := sandbox.FileOpen(fileSystem, programPath)
		if fileError != nil {
			t.Fatal(fileError.FileErrorText)
		}
		if _, err := reading.WriteAt([]byte("x"), 0); err == nil {
			t.Error("write to a file opened to read gives no error")
		}
		if err := reading.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
