//go:build !nocxos

package core

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	// GCREACH: t3-cx-core-ast owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpTimeClockWallReadMillisecondsSince1970 reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeClockWallReadMillisecondsSince1970(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds)/int64(time.Millisecond))
}

// OpTimeClockWallReadNanosecondsSince1970 reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeClockWallReadNanosecondsSince1970(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds))
}

// OpTimeClockMonotonicWaitMilliseconds waits on the host clock for the clock library, discouraged as it
// breaks self-containment. Count steps or net.SocketsSendQueuedBytesAndCollectEvents batches instead.
func OpTimeClockMonotonicWaitMilliseconds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramTimeSleep(inputs[0].I32Get(prgrm))
}
