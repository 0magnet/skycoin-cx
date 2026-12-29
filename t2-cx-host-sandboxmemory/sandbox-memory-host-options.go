package sandboxmemory

import (
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// The options that a 0 stands for.
const (
	SandboxMemoryFileCountMaximumDefault               = 1024
	SandboxMemoryFileByteCountMaximumDefault           = 1 << 26
	SandboxMemoryClockReadStepNanosecondsDefault int64 = 1000
)

// SandboxMemoryHostOptions is all that a run on a SandboxMemoryHost depends on
// besides the program and its input. Two runs with equal options are equal.
type SandboxMemoryHostOptions struct {
	// SandboxMemoryHostOptionsFileSystem holds the files the run starts with and
	// those it leaves. Nil starts with none. Two hosts must not share one.
	SandboxMemoryHostOptionsFileSystem *sandbox.FileSystemMemory
	// SandboxMemoryHostOptionsFileCountMaximum is the most files and directories,
	// SandboxMemoryHostOptionsFileByteCountMaximum the most bytes in all files.
	SandboxMemoryHostOptionsFileCountMaximum     int
	SandboxMemoryHostOptionsFileByteCountMaximum int64
	// SandboxMemoryHostOptionsClockWallStartNanoseconds is the time since 1970
	// UTC at the start of the run.
	SandboxMemoryHostOptionsClockWallStartNanoseconds int64
	// SandboxMemoryHostOptionsClockReadStepNanoseconds is how far each reading of
	// a clock moves both clocks, so that a loop that waits for a time ends.
	SandboxMemoryHostOptionsClockReadStepNanoseconds int64
	// SandboxMemoryHostOptionsRandomSeed is the seed of the random numbers.
	SandboxMemoryHostOptionsRandomSeed [32]byte
}
