package cx

import (
	"testing"

	cipherstate "github.com/skycoin/skycoin-cx/t0-cx-runtime-cipher-hash-states-in-use"
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-network-sockets"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
)

// The objects of one run are not in another run of the process: the first
// handle of each run is the same, and one run cannot use up the slots of
// another.
func TestFunctionalRunStateHashStatesPerRun(t *testing.T) {
	first, second := registry.CxAstWithoutPackagesMakeFof(), registry.CxAstWithoutPackagesMakeFof()
	for range cipherstate.HashStateMngObjectCountMaximum {
		if _, free := first.ProgramRun.CxIrRunState.HashStateMng.HashStateNew(); !free {
			t.Fatal("the first run has fewer hash states than HashStateMngObjectCountMaximum")
		}
	}
	if _, free := first.ProgramRun.CxIrRunState.HashStateMng.HashStateNew(); free {
		t.Error("the first run has more hash states than HashStateMngObjectCountMaximum")
	}
	if handle, free := second.ProgramRun.CxIrRunState.HashStateMng.HashStateNew(); !free || handle != 0 {
		t.Errorf("the second run got handle %d, %v, want 0", handle, free)
	}
	first.ProgramRun.CxIrRunState.CxRunStateRelease()
	if first.ProgramRun.CxIrRunState.HashStateMng.HashStateMngObjects[0] != nil || second.ProgramRun.CxIrRunState.HashStateMng.HashStateMngObjects[0] == nil {
		t.Error("the release of the first run is not its own")
	}
}

// --net-record of one run is not the source of the run after it.
func TestFunctionalRunStateNetSourcePerRun(t *testing.T) {
	recording, problem := netSourceOf(cxCmdFlags{netRecord: t.TempDir() + "/record"})
	if problem != "" || recording.NetSourceMode != networkbatch.NetModeCommandOutputFileWrite {
		t.Fatalf("source %v, problem %q", recording, problem)
	}
	first, second := registry.CxAstWithoutPackagesMakeFof(), registry.CxAstWithoutPackagesMakeFof()
	first.ProgramRun.CxIrRunState.CxRunStateNetSource = recording
	if second.ProgramRun.CxIrRunState.CxRunStateNetSource.NetSourceMode != networkbatch.NetModeLive {
		t.Error("the second run records too")
	}
	if _, problem := netSourceOf(cxCmdFlags{netRecord: "a", netReplay: "b"}); problem == "" {
		t.Error("a record and a replay in one run give no problem")
	}
}
