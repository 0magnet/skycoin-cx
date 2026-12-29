package cxabihostanswerfile

import (
	"bytes"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostoperatingsystem"
)

func recordWaitTestRun(t *testing.T, host cxabi.CxAbiHost, waitNanoseconds int64) (reference *cxabi.CxAbiProgramRunHostReference, ran bool) {
	t.Helper()
	reference = cxabi.CxAbiProgramRunHostReferenceMakeFof(host)
	command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, 0)
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicNanosecondsWaitWaitNanosecondsOffset, waitNanoseconds)
	return reference, reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, nil)
}

// A recorded run waits as its live host does. Its replay holds the command and
// does not wait, and a wait for another time differs from the record.
func TestFunctionalReplayWaitNone(t *testing.T) {
	var record bytes.Buffer
	recordHost := CxAbiHostAnswerFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), &record)
	reference, ran := recordWaitTestRun(t, recordHost, int64(time.Hour))
	if !ran || reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof() == 0 {
		t.Fatal("the recorded run does not wait")
	}
	reference.CxAbiProgramRunHostReferenceClockWaitEndFon()
	reference.CxAbiProgramRunHostReferenceClockWaitBlockFon()
	if err := recordHost.CxAbiHostAnswerFileWriterEndWriteFon(); err != nil {
		t.Fatal(err)
	}
	replayHost, err := CxAbiHostAnswerFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), record.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if reference, ran = recordWaitTestRun(t, replayHost, int64(time.Hour)); !ran || reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof() != 0 {
		t.Errorf("the replay ran %t and has a wait of %d ns", ran, reference.CxAbiProgramRunHostReferenceClockWaitNanosecondsReadFof())
	}
	if err := replayHost.CxAbiHostAnswerFileReaderDifferenceReadFof(); err != nil {
		t.Error(err)
	}
	if replayHost, err = CxAbiHostAnswerFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), record.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, ran = recordWaitTestRun(t, replayHost, 1); ran {
		t.Error("the replay accepts a wait for another time")
	}
}
