package ast

import (
	"strings"
	"testing"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// runInvariantTestCheck runs managerCall, which must end run with a failed
// check whose text has want.
func runInvariantTestCheck(t *testing.T, run *assert.RunInvariantState, want string, managerCall func()) {
	t.Helper()
	func() {
		defer assert.RunInvariantCatch(func(failure *assert.RunInvariantFailure) {})
		managerCall()
	}()
	if failure := run.RunInvariantStateFailure.Load(); failure == nil || !strings.Contains(failure.Error(), want) {
		t.Errorf("the failure is %v, want %q", failure, want)
	}
}

func TestFunctionalCxIrStateTeardown(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	names := map[valuetypes.CXTypeName]bool{}
	for _, managerLen := range state.CxIrStateMngLens() {
		if names[managerLen.ObjectTypeName] || managerLen.LiveCount != 0 {
			t.Fatalf("the manager of %s is repeated or not empty", managerLen.ObjectTypeName)
		}
		names[managerLen.ObjectTypeName] = true
	}
	if len(names) != 14 {
		t.Fatalf("%d managers, want 14", len(names))
	}

	state.CXProgramMng.CXProgramCreate()
	argument := state.CXArgumentMng.CXArgumentCreate()
	state.CxIrStateTeardown1()
	// Teardown1 does not walk the owners yet (#300), so remove by hand.
	state.CxIrStateCXArgumentRemoveOrRunEnd(argument)
	state.CxIrStateTeardown2()
	if len(state.CXProgramMng.CXProgramMngObjects) != 0 || len(state.CXArgumentMng.CXArgumentMngObjects) != 0 {
		t.Fatal("Teardown2 left a list")
	}
}

func TestUnreachableAssertCxIrStateTeardown(t *testing.T) {
	var state CxIrState
	state.CxIrStateInit()
	state.CXLineMng.CXLineCreate()
	runInvariantTestCheck(t, &state.CxIrStateRunInvariant, "CXLineMng holds 1 objects at the teardown", state.CxIrStateTeardown2)
}

// A gid that names no object ends the run with the reason, for a find and a remove.
func TestUnreachableAssertCxIrStateGid(t *testing.T) {
	for _, testCase := range []struct {
		gid  func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid
		want string
	}{
		{func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid { return CXFunctionGidNil }, "CXFunction Gid 0x0 is nil or negative"},
		{func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid { return -1 }, "is nil or negative"},
		{func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid { return live ^ 1<<56 }, "has type tag 0x2, want 0x3"},
		{func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid { return live + 7 }, "has index 7, Cap is 2"},
		{func(live CXFunctionGid, removed CXFunctionGid) CXFunctionGid { return removed }, "is stale, slot 1 is not at generation 1"},
	} {
		for _, call := range []func(state *CxIrState, gid CXFunctionGid){
			func(state *CxIrState, gid CXFunctionGid) { state.CxIrStateCXFunctionFindOrRunEnd(gid) },
			func(state *CxIrState, gid CXFunctionGid) { state.CxIrStateCXFunctionRemoveOrRunEnd(gid) },
		} {
			var state CxIrState
			live, removed := state.CXFunctionMng.CXFunctionCreate(), state.CXFunctionMng.CXFunctionCreate()
			state.CXFunctionMng.CXFunctionRemove(removed)
			runInvariantTestCheck(t, &state.CxIrStateRunInvariant, testCase.want, func() { call(&state, testCase.gid(live, removed)) })
		}
	}
}
