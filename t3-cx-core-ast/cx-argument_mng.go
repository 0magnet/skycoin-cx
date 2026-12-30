package ast

// CXArgumentMng is the list of all CXArgument objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXArgumentMng struct {
	CXArgumentMngObjects     []*CXArgument   // nil in a free place
	CXArgumentMngGids        []CXArgumentGid // of the object, or of the next object in a free place
	CXArgumentMngFreeIndexes []uint32
}

func (mng *CXArgumentMng) CXArgumentCreate() CXArgumentGid {
	if count := len(mng.CXArgumentMngFreeIndexes); count > 0 {
		index := mng.CXArgumentMngFreeIndexes[count-1]
		mng.CXArgumentMngFreeIndexes = mng.CXArgumentMngFreeIndexes[:count-1]
		mng.CXArgumentMngObjects[index] = &CXArgument{}
		return mng.CXArgumentMngGids[index]
	}
	gid := CXArgumentGidMake(CXArgumentGidGenerationFirst, uint32(len(mng.CXArgumentMngObjects)))
	mng.CXArgumentMngObjects = append(mng.CXArgumentMngObjects, &CXArgument{})
	mng.CXArgumentMngGids = append(mng.CXArgumentMngGids, gid)
	return gid
}

// CXArgumentFind returns nil when gid names no object.
func (mng *CXArgumentMng) CXArgumentFind(gid CXArgumentGid) *CXArgument {
	index := CXArgumentGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXArgumentMngGids)) || mng.CXArgumentMngGids[index] != gid {
		return nil
	}
	return mng.CXArgumentMngObjects[index]
}

// CXArgumentRemove returns false when gid names no object.
func (mng *CXArgumentMng) CXArgumentRemove(gid CXArgumentGid) bool {
	if mng.CXArgumentFind(gid) == nil {
		return false
	}
	index, generation := CXArgumentGidReadIndex(gid), CXArgumentGidReadGeneration(gid)+1
	mng.CXArgumentMngObjects[index] = nil
	mng.CXArgumentMngGids[index] = CXArgumentGidMake(generation, index)
	if generation < CXArgumentGidGenerationLast {
		mng.CXArgumentMngFreeIndexes = append(mng.CXArgumentMngFreeIndexes, index)
	}
	return true
}
