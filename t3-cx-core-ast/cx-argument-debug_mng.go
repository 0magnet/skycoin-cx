package ast

// CXArgumentDebugMng is the list of all CXArgumentDebug objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXArgumentDebugMng struct {
	CXArgumentDebugMngObjects     []*CXArgumentDebug   // nil in a free place
	CXArgumentDebugMngGids        []CXArgumentDebugGid // of the object, or of the next object in a free place
	CXArgumentDebugMngFreeIndexes []uint32
}

func (mng *CXArgumentDebugMng) CXArgumentDebugCreate() CXArgumentDebugGid {
	if count := len(mng.CXArgumentDebugMngFreeIndexes); count > 0 {
		index := mng.CXArgumentDebugMngFreeIndexes[count-1]
		mng.CXArgumentDebugMngFreeIndexes = mng.CXArgumentDebugMngFreeIndexes[:count-1]
		mng.CXArgumentDebugMngObjects[index] = &CXArgumentDebug{}
		return mng.CXArgumentDebugMngGids[index]
	}
	gid := CXArgumentDebugGidMake(CXArgumentDebugGidGenerationFirst, uint32(len(mng.CXArgumentDebugMngObjects)))
	mng.CXArgumentDebugMngObjects = append(mng.CXArgumentDebugMngObjects, &CXArgumentDebug{})
	mng.CXArgumentDebugMngGids = append(mng.CXArgumentDebugMngGids, gid)
	return gid
}

// CXArgumentDebugFind returns nil when gid names no object.
func (mng *CXArgumentDebugMng) CXArgumentDebugFind(gid CXArgumentDebugGid) *CXArgumentDebug {
	index := CXArgumentDebugGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXArgumentDebugMngGids)) || mng.CXArgumentDebugMngGids[index] != gid {
		return nil
	}
	return mng.CXArgumentDebugMngObjects[index]
}

// CXArgumentDebugRemove returns false when gid names no object.
func (mng *CXArgumentDebugMng) CXArgumentDebugRemove(gid CXArgumentDebugGid) bool {
	if mng.CXArgumentDebugFind(gid) == nil {
		return false
	}
	index, generation := CXArgumentDebugGidReadIndex(gid), CXArgumentDebugGidReadGeneration(gid)+1
	mng.CXArgumentDebugMngObjects[index] = nil
	mng.CXArgumentDebugMngGids[index] = CXArgumentDebugGidMake(generation, index)
	if generation < CXArgumentDebugGidGenerationLast {
		mng.CXArgumentDebugMngFreeIndexes = append(mng.CXArgumentDebugMngFreeIndexes, index)
	}
	return true
}
