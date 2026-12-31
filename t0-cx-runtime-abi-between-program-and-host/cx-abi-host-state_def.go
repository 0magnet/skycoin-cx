package cxabi

import "math/rand/v2"

// CxAbiHostState is all that one environment changes: its strings, buffers, files,
// clock, random numbers and program run. CxAbiHostStateMng owns it.
type CxAbiHostState struct {
	cxAbiHostStateStrings           CxAbiStringMng
	cxAbiHostStateBuffers           CxAbiBufferMng
	cxAbiHostStateOsFileDescriptors CxAbiOsFileDescriptorMng
	// CxAbiHostStateFileSystem holds the files, nil for a host without any.
	CxAbiHostStateFileSystem CxAbiHostFileSystem
	// CxAbiHostStateStandardInput is the input of the program, nil for a host without one.
	CxAbiHostStateStandardInput CxAbiHostStandardInput
	// CxAbiHostStateCxIrRunState is the state of the last program that started, nil
	// before one. A program that outlives its environment keeps its own.
	CxAbiHostStateCxIrRunState *CxAbiCxIrRunState
	// CxAbiHostStateClockMonotonicNanoseconds is the monotonic clock. The wall clock is
	// always CxAbiHostStateClockWallStartNanoseconds ahead of it.
	CxAbiHostStateClockMonotonicNanoseconds int64
	CxAbiHostStateClockWallStartNanoseconds int64
	// CxAbiHostStateClockReadStepNanoseconds is how far a reading moves both clocks.
	CxAbiHostStateClockReadStepNanoseconds int64
	// CxAbiHostStateRandomNumberGenerator holds the random seed and how many
	// numbers were taken.
	CxAbiHostStateRandomNumberGenerator rand.ChaCha8
}
