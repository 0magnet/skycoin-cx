//go:build !nocxos

package core

import (
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	// GCREACH: t3-cx-core-ast owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OpTimeUnixTimeInMillisecondsReadFof reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeUnixTimeInMillisecondsReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds)/int64(time.Millisecond))
}

// OpTimeUnixTimeInNanosecondsReadFof reads the host clock for the clock library, discouraged as it
// breaks self-containment. Pass the time in as an argument instead.
func OpTimeUnixTimeInNanosecondsReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, prgrm.ProgramHostNumberRead(cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds))
}

// OpTimeClockMonotonicMillisecondsWaitFon waits on the host clock for the clock library, discouraged as it
// breaks self-containment. Count steps or net.SocketsSendQueuedBytesAndCollectEvents batches instead.
func OpTimeClockMonotonicMillisecondsWaitFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramTimeSleep(inputs[0].I32Get(prgrm))
}
