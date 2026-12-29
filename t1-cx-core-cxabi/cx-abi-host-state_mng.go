package cxabi

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiHostStateMng is the only place a CxAbiHostState is made and released. Its
// array never moves, so programs may run in their states at the same time.
type CxAbiHostStateMng struct {
	cxAbiHostStateMngStates      []CxAbiHostState
	cxAbiHostStateMngGenerations []uint32            // generation of each slot, 0 while never used
	cxAbiHostStateMngGids        []CxAbiHostStateGid // gid of the live state in each slot, else CxAbiHostStateGidNil
	cxAbiHostStateMngStateCount  int                 // live states
}

// CxAbiHostStateMngMakeFof returns a manager with room for capacity states. Only
// one goroutine at a time may create, remove or tear down.
func CxAbiHostStateMngMakeFof(capacity int) *CxAbiHostStateMng {
	return &CxAbiHostStateMng{
		cxAbiHostStateMngStates:      make([]CxAbiHostState, capacity),
		cxAbiHostStateMngGenerations: make([]uint32, capacity),
		cxAbiHostStateMngGids:        make([]CxAbiHostStateGid, capacity),
	}
}

// CxAbiHostStateCreateFon returns the gid of an empty state in the lowest free
// slot, CxAbiHostStateGidNil when there is none.
func (mng *CxAbiHostStateMng) CxAbiHostStateCreateFon() CxAbiHostStateGid {
	for index := range mng.cxAbiHostStateMngStates {
		if mng.cxAbiHostStateMngGids[index] != CxAbiHostStateGidNil || mng.cxAbiHostStateMngGenerations[index] == gidtag.GidGenerationLast {
			continue
		}
		if mng.cxAbiHostStateMngGenerations[index] == 0 {
			mng.cxAbiHostStateMngGenerations[index] = gidtag.GidGenerationFirst
		}
		gid := CxAbiHostStateGid(gidtag.GidOfSlot(CxAbiHostStateGidTypeTag, mng.cxAbiHostStateMngGenerations[index], uint32(index)))
		mng.cxAbiHostStateMngGids[index] = gid
		mng.cxAbiHostStateMngStateCount++
		return gid
	}
	return CxAbiHostStateGidNil
}

// CxAbiHostStateFindFof returns a borrowed pointer to the state, nil when gid names
// no live one. Do not keep it after a command.
func (mng *CxAbiHostStateMng) CxAbiHostStateFindFof(gid CxAbiHostStateGid) *CxAbiHostState {
	index := gidtag.GidSlotIndex(int64(gid))
	if gid == CxAbiHostStateGidNil || uint64(index) >= uint64(len(mng.cxAbiHostStateMngGids)) || mng.cxAbiHostStateMngGids[index] != gid {
		return nil
	}
	return &mng.cxAbiHostStateMngStates[index]
}

// CxAbiHostStateRemoveFon clears the state and raises the generation of its slot, so
// gid names nothing. It returns false when gid names no live state.
func (mng *CxAbiHostStateMng) CxAbiHostStateRemoveFon(gid CxAbiHostStateGid) bool {
	state := mng.CxAbiHostStateFindFof(gid)
	if state == nil {
		return false
	}
	mng.cxAbiHostStateMngSlotRelease(gidtag.GidSlotIndex(int64(gid)))
	return true
}

func (mng *CxAbiHostStateMng) cxAbiHostStateMngSlotRelease(index uint32) {
	mng.cxAbiHostStateMngStates[index] = CxAbiHostState{}
	mng.cxAbiHostStateMngGids[index] = CxAbiHostStateGidNil
	mng.cxAbiHostStateMngGenerations[index]++
	mng.cxAbiHostStateMngStateCount--
}

// CxAbiHostStateCountReadFof is the number of live states.
func (mng *CxAbiHostStateMng) CxAbiHostStateCountReadFof() int {
	return mng.cxAbiHostStateMngStateCount
}

// CxAbiHostStateSlotCountReadFof is the number of slots.
func (mng *CxAbiHostStateMng) CxAbiHostStateSlotCountReadFof() int {
	return len(mng.cxAbiHostStateMngStates)
}

// CxAbiHostStateMngTeardownFon removes every state. The slots keep their generations,
// so no gid from before names a state made later.
func (mng *CxAbiHostStateMng) CxAbiHostStateMngTeardownFon() {
	for index, gid := range mng.cxAbiHostStateMngGids {
		if gid != CxAbiHostStateGidNil {
			mng.cxAbiHostStateMngSlotRelease(uint32(index))
		}
	}
}
