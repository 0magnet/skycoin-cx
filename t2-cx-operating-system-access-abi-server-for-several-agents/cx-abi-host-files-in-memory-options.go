package cxabihostserver

import (
	"io"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// The options that a 0 stands for.
const (
	CxAbiHostFilesInMemoryFileCountMaximumDefault               = 1024
	CxAbiHostFilesInMemoryFileByteCountMaximumDefault           = 1 << 26
	CxAbiHostFilesInMemoryClockReadStepNanosecondsDefault int64 = 1000
)

// CxAbiHostFilesInMemoryOptions is all that a run on a CxAbiHostFilesInMemory depends on
// besides the program and its input. Two runs with equal options are equal.
type CxAbiHostFilesInMemoryOptions struct {
	// CxAbiHostFilesInMemoryOptionsFileSystem holds the files the run starts with and
	// those it leaves. Nil starts with none. Two hosts must not share one.
	CxAbiHostFilesInMemoryOptionsFileSystem *sandbox.FileSystemMemory
	// CxAbiHostFilesInMemoryOptionsFileCountMaximum is the most files and directories,
	// CxAbiHostFilesInMemoryOptionsFileByteCountMaximum the most bytes in all files.
	CxAbiHostFilesInMemoryOptionsFileCountMaximum     int
	CxAbiHostFilesInMemoryOptionsFileByteCountMaximum int64
	// CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds is the time since 1970
	// UTC at the start of the run.
	CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds int64
	// CxAbiHostFilesInMemoryOptionsClockReadStepNanoseconds is how far each reading of
	// a clock moves both clocks, so that a loop that waits for a time ends.
	CxAbiHostFilesInMemoryOptionsClockReadStepNanoseconds int64
	// CxAbiHostFilesInMemoryOptionsRandomSeed is the seed of the random numbers.
	CxAbiHostFilesInMemoryOptionsRandomSeed [32]byte
	// CxAbiHostFilesInMemoryOptionsStandardInputReader is the input of the commands, nil for an
	// empty one. sys/os reads SourceFilesExecuteOptionsStdinReader and not this one.
	CxAbiHostFilesInMemoryOptionsStandardInputReader io.Reader
}
