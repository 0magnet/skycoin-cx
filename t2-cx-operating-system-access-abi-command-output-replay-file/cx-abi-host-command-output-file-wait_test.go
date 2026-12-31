package cxabihostcommandoutputfile

import (
	"bytes"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
)

func outputFileWaitTestRun(t *testing.T, host cxabi.CxAbiHost, waitNanoseconds int64) (reference *cxabi.CxAbiCxIrRunHostReference, ran bool) {
	t.Helper()
	reference = cxabi.CxAbiCxIrRunHostReferenceMakeFon(host)
	command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, 0)
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructClockMonotonicWaitNanosecondsInputClockMonotonicNanosecondsToWaitOffset, waitNanoseconds)
	return reference, reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, nil)
}

// A run with an output file waits as its live host does. Its replay holds the command and
// does not wait, and a wait for another time differs from the output file.
func TestFunctionalReplayWaitNone(t *testing.T) {
	var outputFile bytes.Buffer
	writerHost := CxAbiHostCommandOutputFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), &outputFile)
	reference, ran := outputFileWaitTestRun(t, writerHost, int64(time.Hour))
	if !ran || reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() == 0 {
		t.Fatal("the run that wrote the file does not wait")
	}
	reference.CxAbiCxIrRunHostReferenceClockWaitEndFon()
	reference.CxAbiCxIrRunHostReferenceClockWaitBlockFon()
	if err := writerHost.CxAbiHostCommandOutputFileWriterEndWriteFon(); err != nil {
		t.Fatal(err)
	}
	replayHost, err := CxAbiHostCommandOutputFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), outputFile.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if reference, ran = outputFileWaitTestRun(t, replayHost, int64(time.Hour)); !ran || reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof() != 0 {
		t.Errorf("the replay ran %t and has a wait of %d ns", ran, reference.CxAbiCxIrRunHostReferenceClockWaitNanosecondsReadFof())
	}
	if err := replayHost.CxAbiHostCommandOutputFileReaderDifferenceReadFof(); err != nil {
		t.Error(err)
	}
	if replayHost, err = CxAbiHostCommandOutputFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), outputFile.Bytes()); err != nil {
		t.Fatal(err)
	}
	if _, ran = outputFileWaitTestRun(t, replayHost, 1); ran {
		t.Error("the replay accepts a wait for another time")
	}
}
