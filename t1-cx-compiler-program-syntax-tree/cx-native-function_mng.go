package ast

// CXNativeFunctionMng is the list of all CXNativeFunction objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXNativeFunctionMng struct {
	CXNativeFunctionMngObjects     []*CXNativeFunction   // nil in a free place
	CXNativeFunctionMngGids        []CXNativeFunctionGid // of the object, or of the next object in a free place
	CXNativeFunctionMngFreeIndexes []uint32
}

func (mng *CXNativeFunctionMng) CXNativeFunctionCreate() CXNativeFunctionGid {
	if count := len(mng.CXNativeFunctionMngFreeIndexes); count > 0 {
		index := mng.CXNativeFunctionMngFreeIndexes[count-1]
		mng.CXNativeFunctionMngFreeIndexes = mng.CXNativeFunctionMngFreeIndexes[:count-1]
		mng.CXNativeFunctionMngObjects[index] = &CXNativeFunction{}
		return mng.CXNativeFunctionMngGids[index]
	}
	gid := CXNativeFunctionGidMake(CXNativeFunctionGidGenerationFirst, uint32(len(mng.CXNativeFunctionMngObjects)))
	mng.CXNativeFunctionMngObjects = append(mng.CXNativeFunctionMngObjects, &CXNativeFunction{})
	mng.CXNativeFunctionMngGids = append(mng.CXNativeFunctionMngGids, gid)
	return gid
}

// CXNativeFunctionFind returns nil when gid names no object.
func (mng *CXNativeFunctionMng) CXNativeFunctionFind(gid CXNativeFunctionGid) *CXNativeFunction {
	index := CXNativeFunctionGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXNativeFunctionMngGids)) || mng.CXNativeFunctionMngGids[index] != gid {
		return nil
	}
	return mng.CXNativeFunctionMngObjects[index]
}

// CXNativeFunctionRemove returns false when gid names no object.
func (mng *CXNativeFunctionMng) CXNativeFunctionRemove(gid CXNativeFunctionGid) bool {
	if mng.CXNativeFunctionFind(gid) == nil {
		return false
	}
	index, generation := CXNativeFunctionGidReadIndex(gid), CXNativeFunctionGidReadGeneration(gid)+1
	mng.CXNativeFunctionMngObjects[index] = nil
	mng.CXNativeFunctionMngGids[index] = CXNativeFunctionGidMake(generation, index)
	if generation < CXNativeFunctionGidGenerationLast {
		mng.CXNativeFunctionMngFreeIndexes = append(mng.CXNativeFunctionMngFreeIndexes, index)
	}
	return true
}
