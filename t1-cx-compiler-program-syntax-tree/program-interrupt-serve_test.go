package ast

import "testing"

// A run goes on after an interrupt when it gets its next turn. It ends when the host stopped
// it during the wait, also before the host calls ProgramStopRequest.
func TestFunctionalProgramInterruptServe(t *testing.T) {
	prgrm, turnNext := &CXProgram{}, true
	prgrm.ProgramRun.CxIrRunTurnNextWait = func() bool {
		prgrm.ProgramRun.CxIrRunInterruptRequested.Store(false)
		return turnNext
	}
	prgrm.ProgramRun.CxIrRunInterruptRequested.Store(true)
	if prgrm.ProgramStopCheck() || prgrm.ProgramRun.CxIrRunInterruptRequested.Load() {
		t.Error("a run with a next turn stops")
	}
	prgrm.ProgramRun.CxIrRunInterruptRequested.Store(true)
	turnNext = false
	for range 2 {
		if !prgrm.ProgramStopCheck() || !prgrm.ProgramRun.CxIrRunStopped {
			t.Error("a run that its host stopped goes on")
		}
	}
}
