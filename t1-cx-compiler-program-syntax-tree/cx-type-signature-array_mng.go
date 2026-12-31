package ast

// CXTypeSignatureArrayMng is the list of all CXTypeSignatureArray objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXTypeSignatureArrayMng struct {
	CXTypeSignatureArrayMngObjects     []*CXTypeSignatureArray   // nil in a free place
	CXTypeSignatureArrayMngGids        []CXTypeSignatureArrayGid // of the object, or of the next object in a free place
	CXTypeSignatureArrayMngFreeIndexes []uint32
}

func (mng *CXTypeSignatureArrayMng) CXTypeSignatureArrayCreate() CXTypeSignatureArrayGid {
	if count := len(mng.CXTypeSignatureArrayMngFreeIndexes); count > 0 {
		index := mng.CXTypeSignatureArrayMngFreeIndexes[count-1]
		mng.CXTypeSignatureArrayMngFreeIndexes = mng.CXTypeSignatureArrayMngFreeIndexes[:count-1]
		mng.CXTypeSignatureArrayMngObjects[index] = &CXTypeSignatureArray{}
		return mng.CXTypeSignatureArrayMngGids[index]
	}
	gid := CXTypeSignatureArrayGidMake(CXTypeSignatureArrayGidGenerationFirst, uint32(len(mng.CXTypeSignatureArrayMngObjects)))
	mng.CXTypeSignatureArrayMngObjects = append(mng.CXTypeSignatureArrayMngObjects, &CXTypeSignatureArray{})
	mng.CXTypeSignatureArrayMngGids = append(mng.CXTypeSignatureArrayMngGids, gid)
	return gid
}

// CXTypeSignatureArrayFind returns nil when gid names no object.
func (mng *CXTypeSignatureArrayMng) CXTypeSignatureArrayFind(gid CXTypeSignatureArrayGid) *CXTypeSignatureArray {
	index := CXTypeSignatureArrayGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXTypeSignatureArrayMngGids)) || mng.CXTypeSignatureArrayMngGids[index] != gid {
		return nil
	}
	return mng.CXTypeSignatureArrayMngObjects[index]
}

// CXTypeSignatureArrayRemove returns false when gid names no object.
func (mng *CXTypeSignatureArrayMng) CXTypeSignatureArrayRemove(gid CXTypeSignatureArrayGid) bool {
	if mng.CXTypeSignatureArrayFind(gid) == nil {
		return false
	}
	index, generation := CXTypeSignatureArrayGidReadIndex(gid), CXTypeSignatureArrayGidReadGeneration(gid)+1
	mng.CXTypeSignatureArrayMngObjects[index] = nil
	mng.CXTypeSignatureArrayMngGids[index] = CXTypeSignatureArrayGidMake(generation, index)
	if generation < CXTypeSignatureArrayGidGenerationLast {
		mng.CXTypeSignatureArrayMngFreeIndexes = append(mng.CXTypeSignatureArrayMngFreeIndexes, index)
	}
	return true
}
