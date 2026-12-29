package cxabihostserver

import (
	"context"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	cxabihostfilesinmemory "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostfilesinmemory"
)

// cxAbiHostServerCxIrRun is the last run in one environment. Only the goroutine of the
// server reads and writes it, but for the printed bytes.
type cxAbiHostServerCxIrRun struct {
	cxAbiHostServerCxIrRunHost       *cxabihostfilesinmemory.CxAbiHostFilesInMemory
	cxAbiHostServerCxIrRunFileSystem *sandbox.FileSystemMemory
	cxAbiHostServerCxIrRunPrinted    *cxAbiHostServerPrintedBytes
	// cxAbiHostServerCxIrRunStop is nil before the first run.
	cxAbiHostServerCxIrRunStop     context.CancelFunc
	cxAbiHostServerCxIrRunEnded    bool
	cxAbiHostServerCxIrRunExitCode int
	// cxAbiHostServerCxIrRunExitCodeRead waits for the end of the run, nil when no agent waits.
	cxAbiHostServerCxIrRunExitCodeRead           cxabi.CxAbiCommandStructBytes
	cxAbiHostServerCxIrRunExitCodeReadConnection CxAbiHostConnectionGid
	// cxAbiHostServerCxIrRunHostStateRemoved releases the environment when the run has ended.
	cxAbiHostServerCxIrRunHostStateRemoved bool
}

// cxAbiHostServerCxIrRunRunningCheckFof reports whether the run has started and not ended.
func (run *cxAbiHostServerCxIrRun) cxAbiHostServerCxIrRunRunningCheckFof() bool {
	return run.cxAbiHostServerCxIrRunStop != nil && !run.cxAbiHostServerCxIrRunEnded
}
