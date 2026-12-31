package cxabi

// CxAbiHostStateMng is the list of all CxAbiHostState objects, with a limit. The index in a gid is the
// position in both lists. An object never moves in memory, and neither do the lists.
type CxAbiHostStateMng struct {
	CxAbiHostStateMngObjects []*CxAbiHostState   // nil in a free place
	CxAbiHostStateMngGids    []CxAbiHostStateGid // of the object, or of the next object in a free place, 0 before the first
}

// CxAbiHostStateCreate makes an object in the lowest free place, or returns CxAbiHostStateGidNil when
// there is none.
func (mng *CxAbiHostStateMng) CxAbiHostStateCreate() CxAbiHostStateGid {
	for index, gid := range mng.CxAbiHostStateMngGids {
		if mng.CxAbiHostStateMngObjects[index] != nil || CxAbiHostStateGidReadGeneration(gid) == CxAbiHostStateGidGenerationLast {
			continue
		}
		if gid == CxAbiHostStateGidNil {
			mng.CxAbiHostStateMngGids[index] = CxAbiHostStateGidMake(CxAbiHostStateGidGenerationFirst, uint32(index))
		}
		mng.CxAbiHostStateMngObjects[index] = &CxAbiHostState{}
		return mng.CxAbiHostStateMngGids[index]
	}
	return CxAbiHostStateGidNil
}

// CxAbiHostStateFind returns nil when gid names no object.
func (mng *CxAbiHostStateMng) CxAbiHostStateFind(gid CxAbiHostStateGid) *CxAbiHostState {
	index := CxAbiHostStateGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CxAbiHostStateMngGids)) || mng.CxAbiHostStateMngGids[index] != gid {
		return nil
	}
	return mng.CxAbiHostStateMngObjects[index]
}

// CxAbiHostStateRemove returns false when gid names no object.
func (mng *CxAbiHostStateMng) CxAbiHostStateRemove(gid CxAbiHostStateGid) bool {
	if mng.CxAbiHostStateFind(gid) == nil {
		return false
	}
	index, generation := CxAbiHostStateGidReadIndex(gid), CxAbiHostStateGidReadGeneration(gid)+1
	mng.CxAbiHostStateMngObjects[index] = nil
	mng.CxAbiHostStateMngGids[index] = CxAbiHostStateGidMake(generation, index)
	return true
}
