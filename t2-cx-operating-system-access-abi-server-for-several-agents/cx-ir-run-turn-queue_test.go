package cxabihostserver

import (
	"context"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

// cxIrRunTurnQueueTestMake returns a queue with one turn at a time.
func cxIrRunTurnQueueTestMake(t *testing.T) *CxIrRunTurnQueue {
	previous := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
	return CxIrRunTurnQueueMake()
}

// cxIrRunTurnQueueTestWaitingWant waits until count runs wait.
func cxIrRunTurnQueueTestWaitingWant(t *testing.T, queue *CxIrRunTurnQueue, count int) {
	t.Helper()
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(time.Millisecond) {
		queue.cxIrRunTurnQueueLock.Lock()
		waiting := len(queue.cxIrRunTurnQueueWaiting)
		queue.cxIrRunTurnQueueLock.Unlock()
		if waiting == count {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d runs wait, want %d", waiting, count)
		}
	}
}

// Runs that answer each interrupt get their turns in the order they came, one at a time.
func TestFunctionalRunTurnsInOrder(t *testing.T) {
	const runCount, turnCount = 4, 3
	queue := cxIrRunTurnQueueTestMake(t)
	order := make(chan int, runCount*turnCount)
	first := queue.CxIrRunTurnMake(&atomic.Bool{})
	if !first.CxIrRunTurnWait(t.Context()) {
		t.Fatal("the first run gets no turn")
	}
	for index := range runCount {
		go func() {
			var interruptRequested atomic.Bool
			turn := queue.CxIrRunTurnMake(&interruptRequested)
			turn.CxIrRunTurnWait(t.Context())
			for range turnCount {
				order <- index
				turn.CxIrRunTurnNextWait(t.Context())
			}
			turn.CxIrRunTurnEnd()
		}()
		cxIrRunTurnQueueTestWaitingWant(t, queue, index+1)
	}
	first.CxIrRunTurnEnd()
	for position := range runCount * turnCount {
		if index := <-order; index != position%runCount {
			t.Fatalf("turn %d goes to run %d", position, index)
		}
	}
}

// A run that answers no interrupt holds up no other run, and a stop ends the wait for a turn.
func TestFunctionalRunTurnWithoutAnswer(t *testing.T) {
	queue := cxIrRunTurnQueueTestMake(t)
	var interruptRequested atomic.Bool
	silent := queue.CxIrRunTurnMake(&interruptRequested)
	silent.CxIrRunTurnWait(t.Context())
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if queue.CxIrRunTurnMake(&atomic.Bool{}).CxIrRunTurnWait(stopped) {
		t.Error("a stopped run gets a turn that is taken")
	}
	other := queue.CxIrRunTurnMake(&atomic.Bool{})
	if !other.CxIrRunTurnWait(t.Context()) || !interruptRequested.Load() {
		t.Error("the other run gets no turn")
	}
	other.CxIrRunTurnEnd()
	silent.CxIrRunTurnEnd()
	if len(queue.cxIrRunTurnQueueRunning)+len(queue.cxIrRunTurnQueueWaiting) != 0 {
		t.Error("the queue keeps an ended run")
	}
}
