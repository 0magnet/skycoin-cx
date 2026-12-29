package cxabihostoperatingsystem

import (
	"math"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

func clockWaitTestRun(t *testing.T, state *cxabi.CxAbiProgramRunState, waitNanoseconds int64) cxabi.CxAbiCommandStructErrorCode {
	t.Helper()
	command, taken := state.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, 0)
	if !taken {
		t.Fatal("no struct")
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicNanosecondsWaitWaitNanosecondsOffset, waitNanoseconds)
	if !state.CxAbiProgramRunStateCommandStructSendFon(command, nil) {
		t.Fatal("the host ended the program")
	}
	return command.CxAbiCommandStructErrorCodeReadFof()
}

// The command returns at once and CxAbiProgramRunStateClockWaitBlockFon returns when the time is over.
func TestFunctionalClockWaitTime(t *testing.T) {
	state := cxabi.CxAbiProgramRunStateMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil), 0)
	start := time.Now()
	if commandError := clockWaitTestRun(t, state, int64(50*time.Millisecond)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("error %d", commandError)
	}
	if rest := state.CxAbiProgramRunStateClockWaitNanosecondsReadFof(); rest > int64(50*time.Millisecond) {
		t.Errorf("%d ns are left of 50 ms", rest)
	}
	state.CxAbiProgramRunStateClockWaitBlockFon()
	if passed := time.Since(start); passed < 50*time.Millisecond {
		t.Errorf("a wait of 50 ms ended after %s", passed)
	}
	if rest := state.CxAbiProgramRunStateClockWaitNanosecondsReadFof(); rest != 0 {
		t.Errorf("%d ns are left after the wait", rest)
	}
}

// 0 and a negative time do not wait, and the largest time does not overflow.
func TestFunctionalClockWaitLimits(t *testing.T) {
	state := cxabi.CxAbiProgramRunStateMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil), 0)
	for _, limit := range []struct {
		waitNanoseconds int64
		commandError    cxabi.CxAbiCommandStructErrorCode
		waits           bool
	}{{math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone, true}, {0, cxabi.CxAbiCommandStructErrorCodeNone, false}, {-1, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}, {math.MinInt64, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}} {
		commandError := clockWaitTestRun(t, state, limit.waitNanoseconds)
		if waits := state.CxAbiProgramRunStateClockWaitNanosecondsReadFof() > 0; commandError != limit.commandError || waits != limit.waits {
			t.Errorf("%d: error %d, waits %t", limit.waitNanoseconds, commandError, waits)
		}
	}
}

// Another goroutine ends this wait and the later ones, and may do it twice.
func TestFunctionalClockWaitEnd(t *testing.T) {
	state := cxabi.CxAbiProgramRunStateMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil), 0)
	clockWaitTestRun(t, state, int64(time.Hour))
	timer := time.AfterFunc(20*time.Millisecond, func() {
		state.CxAbiProgramRunStateClockWaitEndFon()
		state.CxAbiProgramRunStateClockWaitEndFon()
	})
	defer timer.Stop()
	state.CxAbiProgramRunStateClockWaitBlockFon()
	clockWaitTestRun(t, state, int64(time.Hour))
	state.CxAbiProgramRunStateClockWaitBlockFon()
}
