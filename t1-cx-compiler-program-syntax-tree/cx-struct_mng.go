package ast

// CXStructMng is the list of all CXStruct objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXStructMng struct {
	CXStructMngObjects     []*CXStruct   // nil in a free place
	CXStructMngGids        []CXStructGid // of the object, or of the next object in a free place
	CXStructMngFreeIndexes []uint32
}

func (mng *CXStructMng) CXStructCreate() CXStructGid {
	if count := len(mng.CXStructMngFreeIndexes); count > 0 {
		index := mng.CXStructMngFreeIndexes[count-1]
		mng.CXStructMngFreeIndexes = mng.CXStructMngFreeIndexes[:count-1]
		mng.CXStructMngObjects[index] = &CXStruct{}
		return mng.CXStructMngGids[index]
	}
	gid := CXStructGidMake(CXStructGidGenerationFirst, uint32(len(mng.CXStructMngObjects)))
	mng.CXStructMngObjects = append(mng.CXStructMngObjects, &CXStruct{})
	mng.CXStructMngGids = append(mng.CXStructMngGids, gid)
	return gid
}

// CXStructFind returns nil when gid names no object.
func (mng *CXStructMng) CXStructFind(gid CXStructGid) *CXStruct {
	index := CXStructGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXStructMngGids)) || mng.CXStructMngGids[index] != gid {
		return nil
	}
	return mng.CXStructMngObjects[index]
}

// CXStructRemove returns false when gid names no object.
func (mng *CXStructMng) CXStructRemove(gid CXStructGid) bool {
	if mng.CXStructFind(gid) == nil {
		return false
	}
	index, generation := CXStructGidReadIndex(gid), CXStructGidReadGeneration(gid)+1
	mng.CXStructMngObjects[index] = nil
	mng.CXStructMngGids[index] = CXStructGidMake(generation, index)
	if generation < CXStructGidGenerationLast {
		mng.CXStructMngFreeIndexes = append(mng.CXStructMngFreeIndexes, index)
	}
	return true
}
