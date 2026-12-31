package ast

// CXLineMng is the list of all CXLine objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXLineMng struct {
	CXLineMngObjects     []*CXLine   // nil in a free place
	CXLineMngGids        []CXLineGid // of the object, or of the next object in a free place
	CXLineMngFreeIndexes []uint32
}

func (mng *CXLineMng) CXLineCreate() CXLineGid {
	if count := len(mng.CXLineMngFreeIndexes); count > 0 {
		index := mng.CXLineMngFreeIndexes[count-1]
		mng.CXLineMngFreeIndexes = mng.CXLineMngFreeIndexes[:count-1]
		mng.CXLineMngObjects[index] = &CXLine{}
		return mng.CXLineMngGids[index]
	}
	gid := CXLineGidMake(CXLineGidGenerationFirst, uint32(len(mng.CXLineMngObjects)))
	mng.CXLineMngObjects = append(mng.CXLineMngObjects, &CXLine{})
	mng.CXLineMngGids = append(mng.CXLineMngGids, gid)
	return gid
}

// CXLineFind returns nil when gid names no object.
func (mng *CXLineMng) CXLineFind(gid CXLineGid) *CXLine {
	index := CXLineGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXLineMngGids)) || mng.CXLineMngGids[index] != gid {
		return nil
	}
	return mng.CXLineMngObjects[index]
}

// CXLineRemove returns false when gid names no object.
func (mng *CXLineMng) CXLineRemove(gid CXLineGid) bool {
	if mng.CXLineFind(gid) == nil {
		return false
	}
	index, generation := CXLineGidReadIndex(gid), CXLineGidReadGeneration(gid)+1
	mng.CXLineMngObjects[index] = nil
	mng.CXLineMngGids[index] = CXLineGidMake(generation, index)
	if generation < CXLineGidGenerationLast {
		mng.CXLineMngFreeIndexes = append(mng.CXLineMngFreeIndexes, index)
	}
	return true
}
