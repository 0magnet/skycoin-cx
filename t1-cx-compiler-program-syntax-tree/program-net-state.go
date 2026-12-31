//go:build !cxcore || cxcorelibrarynet

// VIOLATION HOST-085: H, the program holds the sockets of the host. It moves to a host package.

package ast

import (
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"
)

// ProgramNetState is the net runtime of one program run.
type ProgramNetState = networkbatch.NetState

// programNetStop ends the wait of a net.SocketsSendQueuedBytesAndCollectEvents of prgrm.
func programNetStop(prgrm *CXProgram) {
	if prgrm.ProgramRun.CxIrRunNet != nil {
		prgrm.ProgramRun.CxIrRunNet.NetStopRequest()
	}
}
