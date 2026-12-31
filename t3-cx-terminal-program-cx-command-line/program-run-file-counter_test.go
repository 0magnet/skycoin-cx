package cx

import (
	"sync/atomic"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// programRunFileCounter is a file system that counts its open files.
type programRunFileCounter struct {
	*sandbox.FileSystemMemory
	programRunFileCounterOpen atomic.Int32
}

func (counter *programRunFileCounter) FileSystemFileOpen(programPath sandbox.FileSystemPathText, flag int) (sandbox.HostOpenFile, error) {
	file, err := counter.FileSystemMemory.FileSystemFileOpen(programPath, flag)
	if err != nil {
		return nil, err
	}
	counter.programRunFileCounterOpen.Add(1)
	return &programRunFileCounted{file, counter}, nil
}
