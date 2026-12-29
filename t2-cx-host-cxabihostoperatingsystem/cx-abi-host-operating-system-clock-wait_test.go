package cxabihostoperatingsystem

import (
	"math"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

func clockWaitTestRun(t *testing.T, reference *cxabi.CxAbiProgramRunHostReference, waitNanoseconds int64) cxabi.CxAbiCommandStructErrorCode {
	t.Helper()
	command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	if !taken {
		t.Fatal("no struct")
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, waitNanoseconds)
	if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, nil) {
		t.Fatal("the host ended the program")
	}
	return command.CxAbiCommandStructErrorCodeReadFof()
}

// The command returns at once and CxAbiProgramRunStateClockWaitBlockFon returns when the time is over.
func TestFunctionalClockWaitTime(t *testing.T) {
	reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil))
	start := time.Now()
	if commandError := clockWaitTestRun(t, reference, int64(50*time.Millisecond)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("error %d", commandError)
	}
	if rest := reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof(); rest > int64(50*time.Millisecond) {
		t.Errorf("%d ns are left of 50 ms", rest)
	}
	reference.CxAbiProgramRunHostReferenceClockWaitBlockFon()
	if passed := time.Since(start); passed < 50*time.Millisecond {
		t.Errorf("a wait of 50 ms ended after %s", passed)
	}
	if rest := reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof(); rest != 0 {
		t.Errorf("%d ns are left after the wait", rest)
	}
}

// 0 and a negative time do not wait, and the largest time does not overflow.
func TestFunctionalClockWaitLimits(t *testing.T) {
	reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil))
	for _, limit := range []struct {
		waitNanoseconds int64
		commandError    cxabi.CxAbiCommandStructErrorCode
		waits           bool
	}{{math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone, true}, {0, cxabi.CxAbiCommandStructErrorCodeNone, false}, {-1, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}, {math.MinInt64, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}} {
		commandError := clockWaitTestRun(t, reference, limit.waitNanoseconds)
		if waits := reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof() > 0; commandError != limit.commandError || waits != limit.waits {
			t.Errorf("%d: error %d, waits %t", limit.waitNanoseconds, commandError, waits)
		}
	}
}

// Another goroutine ends this wait and the later ones, and may do it twice.
func TestFunctionalClockWaitEnd(t *testing.T) {
	reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(CxAbiHostOperatingSystemMakeFof(nil, nil))
	clockWaitTestRun(t, reference, int64(time.Hour))
	timer := time.AfterFunc(20*time.Millisecond, func() {
		reference.CxAbiProgramRunHostReferenceClockWaitEndFon()
		reference.CxAbiProgramRunHostReferenceClockWaitEndFon()
	})
	defer timer.Stop()
	reference.CxAbiProgramRunHostReferenceClockWaitBlockFon()
	clockWaitTestRun(t, reference, int64(time.Hour))
	reference.CxAbiProgramRunHostReferenceClockWaitBlockFon()
}
