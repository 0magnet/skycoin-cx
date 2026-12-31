package ast

// CXCallMng is the list of all CXCall objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXCallMng struct {
	CXCallMngObjects     []*CXCall   // nil in a free place
	CXCallMngGids        []CXCallGid // of the object, or of the next object in a free place
	CXCallMngFreeIndexes []uint32
}

func (mng *CXCallMng) CXCallCreate() CXCallGid {
	if count := len(mng.CXCallMngFreeIndexes); count > 0 {
		index := mng.CXCallMngFreeIndexes[count-1]
		mng.CXCallMngFreeIndexes = mng.CXCallMngFreeIndexes[:count-1]
		mng.CXCallMngObjects[index] = &CXCall{}
		return mng.CXCallMngGids[index]
	}
	gid := CXCallGidMake(CXCallGidGenerationFirst, uint32(len(mng.CXCallMngObjects)))
	mng.CXCallMngObjects = append(mng.CXCallMngObjects, &CXCall{})
	mng.CXCallMngGids = append(mng.CXCallMngGids, gid)
	return gid
}

// CXCallFind returns nil when gid names no object.
func (mng *CXCallMng) CXCallFind(gid CXCallGid) *CXCall {
	index := CXCallGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXCallMngGids)) || mng.CXCallMngGids[index] != gid {
		return nil
	}
	return mng.CXCallMngObjects[index]
}

// CXCallRemove returns false when gid names no object.
func (mng *CXCallMng) CXCallRemove(gid CXCallGid) bool {
	if mng.CXCallFind(gid) == nil {
		return false
	}
	index, generation := CXCallGidReadIndex(gid), CXCallGidReadGeneration(gid)+1
	mng.CXCallMngObjects[index] = nil
	mng.CXCallMngGids[index] = CXCallGidMake(generation, index)
	if generation < CXCallGidGenerationLast {
		mng.CXCallMngFreeIndexes = append(mng.CXCallMngFreeIndexes, index)
	}
	return true
}
