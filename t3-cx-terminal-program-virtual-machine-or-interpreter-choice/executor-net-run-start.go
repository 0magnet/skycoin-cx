//go:build !cxcore || cxcorelibrarynet

package programrun

import (
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Only the net library
	// of the program is set here, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// executorNetRunStart gives prgrm a net library of its own, started in
// the source of its run state.
func executorNetRunStart(prgrm *ast.CXProgram) error {
	source := &prgrm.ProgramRun.CxIrRunState.CxRunStateNetSource
	var err error
	prgrm.ProgramRun.CxIrRunNet, err = networkbatch.NetRunStart(source.NetSourceMode, source.NetSourceRecordFile)
	return err
}

// executorNetRunStop closes the sockets the run of prgrm left open.
func executorNetRunStop(prgrm *ast.CXProgram) {
	if prgrm.ProgramRun.CxIrRunNet != nil {
		prgrm.ProgramRun.CxIrRunNet.NetRunStop()
	}
}
