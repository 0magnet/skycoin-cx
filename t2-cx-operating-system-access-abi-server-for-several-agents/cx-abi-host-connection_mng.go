package cxabihostserver

// CxAbiHostConnectionMng is the list of all CxAbiHostConnection objects, with a limit. The index in a gid is the
// position in both lists. An object never moves in memory, and neither do the lists.
type CxAbiHostConnectionMng struct {
	CxAbiHostConnectionMngObjects []*CxAbiHostConnection   // nil in a free place
	CxAbiHostConnectionMngGids    []CxAbiHostConnectionGid // of the object, or of the next object in a free place, 0 before the first
}

// CxAbiHostConnectionCreate makes an object in the lowest free place, or returns CxAbiHostConnectionGidNil when
// there is none.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionCreate() CxAbiHostConnectionGid {
	for index, gid := range mng.CxAbiHostConnectionMngGids {
		if mng.CxAbiHostConnectionMngObjects[index] != nil || CxAbiHostConnectionGidReadGeneration(gid) == CxAbiHostConnectionGidGenerationLast {
			continue
		}
		if gid == CxAbiHostConnectionGidNil {
			mng.CxAbiHostConnectionMngGids[index] = CxAbiHostConnectionGidMake(CxAbiHostConnectionGidGenerationFirst, uint32(index))
		}
		mng.CxAbiHostConnectionMngObjects[index] = &CxAbiHostConnection{}
		return mng.CxAbiHostConnectionMngGids[index]
	}
	return CxAbiHostConnectionGidNil
}

// CxAbiHostConnectionFind returns nil when gid names no object.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionFind(gid CxAbiHostConnectionGid) *CxAbiHostConnection {
	index := CxAbiHostConnectionGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CxAbiHostConnectionMngGids)) || mng.CxAbiHostConnectionMngGids[index] != gid {
		return nil
	}
	return mng.CxAbiHostConnectionMngObjects[index]
}

// CxAbiHostConnectionRemove returns false when gid names no object.
func (mng *CxAbiHostConnectionMng) CxAbiHostConnectionRemove(gid CxAbiHostConnectionGid) bool {
	if mng.CxAbiHostConnectionFind(gid) == nil {
		return false
	}
	index, generation := CxAbiHostConnectionGidReadIndex(gid), CxAbiHostConnectionGidReadGeneration(gid)+1
	mng.CxAbiHostConnectionMngObjects[index] = nil
	mng.CxAbiHostConnectionMngGids[index] = CxAbiHostConnectionGidMake(generation, index)
	return true
}
