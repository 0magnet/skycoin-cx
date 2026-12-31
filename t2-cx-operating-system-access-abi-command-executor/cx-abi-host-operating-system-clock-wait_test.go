package cxabihostoperatingsystem

import (
	"math"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

func clockWaitTestRun(t *testing.T, reference *cxabi.CxAbiCxIrRunHostReference, waitNanoseconds int64) cxabi.CxAbiCommandStructErrorCode {
	t.Helper()
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	if !taken {
		t.Fatal("no struct")
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, waitNanoseconds)
	if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, nil) {
		t.Fatal("the host ended the program")
	}
	return command.CxAbiCommandStructErrorCodeReadFof()
}

// The command returns at once and CxAbiCxIrRunStateClockWaitBlockFon returns when the time is over.
func TestFunctionalClockWaitTime(t *testing.T) {
	reference := cxabi.CxAbiCxIrRunHostReferenceMakeFon(CxAbiHostOperatingSystemMakeFof(nil, nil, nil))
	start := time.Now()
	if commandError := clockWaitTestRun(t, reference, int64(50*time.Millisecond)); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("error %d", commandError)
	}
	if rest := reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof(); rest > int64(50*time.Millisecond) {
		t.Errorf("%d ns are left of 50 ms", rest)
	}
	reference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	if passed := time.Since(start); passed < 50*time.Millisecond {
		t.Errorf("a wait of 50 ms ended after %s", passed)
	}
	if rest := reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof(); rest != 0 {
		t.Errorf("%d ns are left after the wait", rest)
	}
}

// 0 and a negative time do not wait, and the largest time does not overflow.
func TestFunctionalClockWaitLimits(t *testing.T) {
	reference := cxabi.CxAbiCxIrRunHostReferenceMakeFon(CxAbiHostOperatingSystemMakeFof(nil, nil, nil))
	for _, limit := range []struct {
		waitNanoseconds int64
		commandError    cxabi.CxAbiCommandStructErrorCode
		waits           bool
	}{{math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone, true}, {0, cxabi.CxAbiCommandStructErrorCodeNone, false}, {-1, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}, {math.MinInt64, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange, false}} {
		commandError := clockWaitTestRun(t, reference, limit.waitNanoseconds)
		if waits := reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() > 0; commandError != limit.commandError || waits != limit.waits {
			t.Errorf("%d: error %d, waits %t", limit.waitNanoseconds, commandError, waits)
		}
	}
}

// Another goroutine ends this wait and the later ones, and may do it twice.
func TestFunctionalClockWaitEnd(t *testing.T) {
	reference := cxabi.CxAbiCxIrRunHostReferenceMakeFon(CxAbiHostOperatingSystemMakeFof(nil, nil, nil))
	clockWaitTestRun(t, reference, int64(time.Hour))
	timer := time.AfterFunc(20*time.Millisecond, func() {
		reference.CxAbiCxIrRunHostReferenceClockWaitEndFon()
		reference.CxAbiCxIrRunHostReferenceClockWaitEndFon()
	})
	defer timer.Stop()
	reference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	clockWaitTestRun(t, reference, int64(time.Hour))
	reference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
}
