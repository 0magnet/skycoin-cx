package cxabihostserver

import (
	"context"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// cxAbiHostServerCxIrRun is the last run in one environment. Only the goroutine of the
// server reads and writes it, but for the printed bytes.
type cxAbiHostServerCxIrRun struct {
	cxAbiHostServerCxIrRunHost       *CxAbiHostFilesInMemory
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
