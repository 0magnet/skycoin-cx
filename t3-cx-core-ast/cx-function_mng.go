package ast

// CXFunctionMng is the list of all CXFunction objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXFunctionMng struct {
	CXFunctionMngObjects     []*CXFunction   // nil in a free place
	CXFunctionMngGids        []CXFunctionGid // of the object, or of the next object in a free place
	CXFunctionMngFreeIndexes []uint32
}

func (mng *CXFunctionMng) CXFunctionCreate() CXFunctionGid {
	if count := len(mng.CXFunctionMngFreeIndexes); count > 0 {
		index := mng.CXFunctionMngFreeIndexes[count-1]
		mng.CXFunctionMngFreeIndexes = mng.CXFunctionMngFreeIndexes[:count-1]
		mng.CXFunctionMngObjects[index] = &CXFunction{}
		return mng.CXFunctionMngGids[index]
	}
	gid := CXFunctionGidMake(CXFunctionGidGenerationFirst, uint32(len(mng.CXFunctionMngObjects)))
	mng.CXFunctionMngObjects = append(mng.CXFunctionMngObjects, &CXFunction{})
	mng.CXFunctionMngGids = append(mng.CXFunctionMngGids, gid)
	return gid
}

// CXFunctionFind returns nil when gid names no object.
func (mng *CXFunctionMng) CXFunctionFind(gid CXFunctionGid) *CXFunction {
	index := CXFunctionGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXFunctionMngGids)) || mng.CXFunctionMngGids[index] != gid {
		return nil
	}
	return mng.CXFunctionMngObjects[index]
}

// CXFunctionRemove returns false when gid names no object.
func (mng *CXFunctionMng) CXFunctionRemove(gid CXFunctionGid) bool {
	if mng.CXFunctionFind(gid) == nil {
		return false
	}
	index, generation := CXFunctionGidReadIndex(gid), CXFunctionGidReadGeneration(gid)+1
	mng.CXFunctionMngObjects[index] = nil
	mng.CXFunctionMngGids[index] = CXFunctionGidMake(generation, index)
	if generation < CXFunctionGidGenerationLast {
		mng.CXFunctionMngFreeIndexes = append(mng.CXFunctionMngFreeIndexes, index)
	}
	return true
}
