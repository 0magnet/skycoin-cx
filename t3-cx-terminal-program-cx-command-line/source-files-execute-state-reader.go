package cx

import (
	"sync/atomic"

	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
)

// SourceFilesExecuteStateReader reads what one run of SourceFilesExecuteFon does, from any
// goroutine and at any time. Its zero value is ready for one run.
type SourceFilesExecuteStateReader struct {
	// SourceFilesExecuteStateReaderCounted also counts how often the run entered each state
	// and for how long. It reads the clock at every change. Set it before the run.
	SourceFilesExecuteStateReaderCounted bool

	sourceFilesExecuteStateReaderState atomic.Pointer[runstate.CxRunState]
}

// SourceFilesExecuteStateReaderCodeReadFof returns what the run does now, see docs/RunState.md.
// It is CxRunStateCodeNotStarted until the program is compiled.
func (reader *SourceFilesExecuteStateReader) SourceFilesExecuteStateReaderCodeReadFof() runstate.CxRunStateCode {
	state := reader.sourceFilesExecuteStateReaderState.Load()
	if state == nil {
		return runstate.CxRunStateCodeNotStarted
	}
	return state.CxRunStateCodeRead()
}

// SourceFilesExecuteStateReaderCountReadFof returns how often the run entered code and how many
// nanoseconds it stayed there, 0 when SourceFilesExecuteStateReaderCounted is false.
func (reader *SourceFilesExecuteStateReader) SourceFilesExecuteStateReaderCountReadFof(code runstate.CxRunStateCode) (entryCount uint64, nanoseconds int64) {
	state := reader.sourceFilesExecuteStateReaderState.Load()
	if state == nil || state.CxRunStateProfileOf() == nil {
		return 0, 0
	}
	return state.CxRunStateProfileOf().CxRunStateProfileRead(code)
}

// programRunStateReaderStart gives the reader the state of its run.
func (reader *SourceFilesExecuteStateReader) programRunStateReaderStart(state *runstate.CxRunState) {
	if reader.SourceFilesExecuteStateReaderCounted {
		state.CxRunStateProfileStart(cxabihostoperatingsystem.CxAbiHostOperatingSystemClockMonotonicMakeFof())
	}
	state.CxRunStateShortCommandsShow()
	reader.sourceFilesExecuteStateReaderState.Store(state)
}
