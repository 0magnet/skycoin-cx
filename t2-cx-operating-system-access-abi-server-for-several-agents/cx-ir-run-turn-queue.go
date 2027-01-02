package cxabihostserver

import (
	"context"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// CxIrRunTurnMilliseconds is how long a run keeps its turn while others wait. The queue looks
// this often, so a turn may last twice as long.
const CxIrRunTurnMilliseconds = 8

// CxIrRunTurnQueue lets fewer programs run at once than Go uses processors, so the goroutines
// that serve the agents find a free one. The others wait in the order they came.
type CxIrRunTurnQueue struct {
	cxIrRunTurnQueueCountMaximum int
	// cxIrRunTurnQueueLock guards the fields below.
	cxIrRunTurnQueueLock sync.Mutex
	// cxIrRunTurnQueueRunning has the runs with a turn, cxIrRunTurnQueueWaiting those without one,
	// the oldest first. A run that does not answer an interrupt is in neither.
	cxIrRunTurnQueueRunning []*CxIrRunTurn
	cxIrRunTurnQueueWaiting []*CxIrRunTurn
	// cxIrRunTurnQueueTimer fires while runs wait.
	cxIrRunTurnQueueTimer        *time.Timer
	cxIrRunTurnQueueTimerStarted bool
}

// CxIrRunTurnQueueMake returns a queue for the processors that Go uses now.
func CxIrRunTurnQueueMake() *CxIrRunTurnQueue {
	queue := &CxIrRunTurnQueue{cxIrRunTurnQueueCountMaximum: max(1, runtime.GOMAXPROCS(0)-1)}
	queue.cxIrRunTurnQueueTimer = time.AfterFunc(time.Hour, queue.cxIrRunTurnQueueInterrupt)
	queue.cxIrRunTurnQueueTimer.Stop()
	return queue
}

// CxIrRunTurnMake returns the place of a run without a turn. The queue sets
// interruptRequested when the run shall end its turn.
func (queue *CxIrRunTurnQueue) CxIrRunTurnMake(interruptRequested *atomic.Bool) *CxIrRunTurn {
	return &CxIrRunTurn{cxIrRunTurnQueue: queue, cxIrRunTurnInterruptRequested: interruptRequested, cxIrRunTurnGranted: make(chan struct{}, 1)}
}

// CxIrRunTurnWait waits for a turn. It returns false when stop is done before that.
func (turn *CxIrRunTurn) CxIrRunTurnWait(stop context.Context) bool {
	queue := turn.cxIrRunTurnQueue
	queue.cxIrRunTurnQueueLock.Lock()
	queue.cxIrRunTurnQueueWaiting = append(queue.cxIrRunTurnQueueWaiting, turn)
	queue.cxIrRunTurnQueueGrant()
	queue.cxIrRunTurnQueueLock.Unlock()
	select {
	case <-turn.cxIrRunTurnGranted:
		return true
	case <-stop.Done():
		turn.CxIrRunTurnEnd()
		return false
	}
}

// CxIrRunTurnNextWait ends the turn and waits for the next one, behind the runs that wait already.
func (turn *CxIrRunTurn) CxIrRunTurnNextWait(stop context.Context) bool {
	turn.CxIrRunTurnEnd()
	turn.cxIrRunTurnInterruptRequested.Store(false)
	return turn.CxIrRunTurnWait(stop)
}

// CxIrRunTurnEnd gives the turn, or the place among the waiting runs, to the next one.
func (turn *CxIrRunTurn) CxIrRunTurnEnd() {
	queue := turn.cxIrRunTurnQueue
	queue.cxIrRunTurnQueueLock.Lock()
	defer queue.cxIrRunTurnQueueLock.Unlock()
	same := func(other *CxIrRunTurn) bool { return other == turn }
	queue.cxIrRunTurnQueueRunning = slices.DeleteFunc(queue.cxIrRunTurnQueueRunning, same)
	queue.cxIrRunTurnQueueWaiting = slices.DeleteFunc(queue.cxIrRunTurnQueueWaiting, same)
	select {
	case <-turn.cxIrRunTurnGranted:
	default:
	}
	queue.cxIrRunTurnQueueGrant()
}

// cxIrRunTurnQueueGrant gives the free turns to the runs that wait the longest. The caller holds the lock.
func (queue *CxIrRunTurnQueue) cxIrRunTurnQueueGrant() {
	for len(queue.cxIrRunTurnQueueWaiting) > 0 && len(queue.cxIrRunTurnQueueRunning) < queue.cxIrRunTurnQueueCountMaximum {
		turn := queue.cxIrRunTurnQueueWaiting[0]
		queue.cxIrRunTurnQueueWaiting = slices.Delete(queue.cxIrRunTurnQueueWaiting, 0, 1)
		queue.cxIrRunTurnQueueRunning = append(queue.cxIrRunTurnQueueRunning, turn)
		turn.cxIrRunTurnStart = time.Now()
		turn.cxIrRunTurnGranted <- struct{}{}
	}
	if len(queue.cxIrRunTurnQueueWaiting) > 0 && !queue.cxIrRunTurnQueueTimerStarted {
		queue.cxIrRunTurnQueueTimerStarted = true
		queue.cxIrRunTurnQueueTimer.Reset(CxIrRunTurnMilliseconds * time.Millisecond)
	}
}

// cxIrRunTurnQueueInterrupt asks the runs with an old turn to end it. A run that did not answer
// for a whole turn, as it waits or calls itself without a loop, goes on without a turn.
func (queue *CxIrRunTurnQueue) cxIrRunTurnQueueInterrupt() {
	queue.cxIrRunTurnQueueLock.Lock()
	defer queue.cxIrRunTurnQueueLock.Unlock()
	queue.cxIrRunTurnQueueTimerStarted = false
	interruptCount := len(queue.cxIrRunTurnQueueWaiting)
	queue.cxIrRunTurnQueueRunning = slices.DeleteFunc(queue.cxIrRunTurnQueueRunning, func(turn *CxIrRunTurn) bool {
		age := time.Since(turn.cxIrRunTurnStart)
		if interruptCount == 0 || age < CxIrRunTurnMilliseconds*time.Millisecond {
			return false
		}
		interruptCount--
		return turn.cxIrRunTurnInterruptRequested.Swap(true)
	})
	queue.cxIrRunTurnQueueGrant()
}
