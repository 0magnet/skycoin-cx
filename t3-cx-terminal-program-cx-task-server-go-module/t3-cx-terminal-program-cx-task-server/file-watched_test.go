package cxtaskserver

import (
	"io"
	"os"
	"testing"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

func TestFunctionalFileWatchedOffsetCounts(t *testing.T) {
	watchedFileSystem := fileSystemWatchedNew(sandbox.FileSystemMemoryMake(), childEventWriterNew(io.Discard, func() {}))
	file, err := watchedFileSystem.FileSystemFileOpen("note.bin", os.O_RDWR|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteAt([]byte("12345678"), 4); err != nil {
		t.Fatal(err)
	}
	if _, err := file.ReadAt(make([]byte, 3), 5); err != nil {
		t.Fatal(err)
	}
	record := file.(*fileWatched).fileWatchedRecord
	if record.TaskOpenFileWrittenBytes != 8 || record.TaskOpenFileReadBytes != 3 {
		t.Errorf("counts %+v, want 8 written and 3 read", record)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
