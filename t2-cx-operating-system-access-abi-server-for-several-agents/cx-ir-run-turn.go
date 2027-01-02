package cxabihostserver

import (
	"sync/atomic"
	"time"
)

// CxIrRunTurn is the place of one run in a CxIrRunTurnQueue. All fields but the last two are
// guarded by the lock of the queue.
type CxIrRunTurn struct {
	cxIrRunTurnQueue *CxIrRunTurnQueue
	// cxIrRunTurnStart is the time the turn started.
	cxIrRunTurnStart time.Time
	// cxIrRunTurnInterruptRequested asks the run to end its turn at its next backward jump.
	cxIrRunTurnInterruptRequested *atomic.Bool
	// cxIrRunTurnGranted receives one value when a waiting run gets its turn.
	cxIrRunTurnGranted chan struct{}
}
