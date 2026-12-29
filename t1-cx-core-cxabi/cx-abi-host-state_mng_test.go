package cxabi

import (
	"testing"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// A gid that is nil, stale, of another type or outside the array names nothing, and a
// slot at the last generation is never used again.
func TestFunctionalCxAbiHostStateMng(t *testing.T) {
	mng := CxAbiHostStateMngMakeFof(1)
	first := mng.CxAbiHostStateCreateFon()
	if mng.CxAbiHostStateFindFof(first) == nil || mng.CxAbiHostStateCreateFon() != CxAbiHostStateGidNil || mng.CxAbiHostStateCountReadFof() != 1 || mng.CxAbiHostStateSlotCountReadFof() != 1 {
		t.Fatalf("gid %#x, length %d", int64(first), mng.CxAbiHostStateCountReadFof())
	}
	mng.CxAbiHostStateFindFof(first).CxAbiHostStateClockMonotonicNanoseconds = 5
	mng.CxAbiHostStateRemoveFon(first)
	second := mng.CxAbiHostStateCreateFon()
	if state := mng.CxAbiHostStateFindFof(second); state == nil || state.CxAbiHostStateClockMonotonicNanoseconds != 0 {
		t.Error("the slot is not empty after its state was removed")
	}
	for name, gid := range map[string]CxAbiHostStateGid{
		"nil":      CxAbiHostStateGidNil,
		"stale":    first,
		"tag":      CxAbiHostStateGid(gidtag.GidOfSlot(gidtag.HostAbiOsFileDescriptor, 2, 0)),
		"outside":  CxAbiHostStateGid(gidtag.GidOfSlot(CxAbiHostStateGidTypeTag, 2, 1)),
		"negative": -1,
	} {
		if mng.CxAbiHostStateFindFof(gid) != nil || mng.CxAbiHostStateRemoveFon(gid) {
			t.Errorf("the %s gid %#x names a state", name, int64(gid))
		}
	}
	mng.cxAbiHostStateMngGenerations[0] = gidtag.GidGenerationLast - 1
	mng.CxAbiHostStateMngTeardownFon()
	if mng.CxAbiHostStateCountReadFof() != 0 || mng.CxAbiHostStateCreateFon() != CxAbiHostStateGidNil {
		t.Error("a slot at the last generation is used again")
	}
}
