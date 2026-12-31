package ast

// CXAtomicOperatorMng is the list of all CXAtomicOperator objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXAtomicOperatorMng struct {
	CXAtomicOperatorMngObjects     []*CXAtomicOperator   // nil in a free place
	CXAtomicOperatorMngGids        []CXAtomicOperatorGid // of the object, or of the next object in a free place
	CXAtomicOperatorMngFreeIndexes []uint32
}

func (mng *CXAtomicOperatorMng) CXAtomicOperatorCreate() CXAtomicOperatorGid {
	if count := len(mng.CXAtomicOperatorMngFreeIndexes); count > 0 {
		index := mng.CXAtomicOperatorMngFreeIndexes[count-1]
		mng.CXAtomicOperatorMngFreeIndexes = mng.CXAtomicOperatorMngFreeIndexes[:count-1]
		mng.CXAtomicOperatorMngObjects[index] = &CXAtomicOperator{}
		return mng.CXAtomicOperatorMngGids[index]
	}
	gid := CXAtomicOperatorGidMake(CXAtomicOperatorGidGenerationFirst, uint32(len(mng.CXAtomicOperatorMngObjects)))
	mng.CXAtomicOperatorMngObjects = append(mng.CXAtomicOperatorMngObjects, &CXAtomicOperator{})
	mng.CXAtomicOperatorMngGids = append(mng.CXAtomicOperatorMngGids, gid)
	return gid
}

// CXAtomicOperatorFind returns nil when gid names no object.
func (mng *CXAtomicOperatorMng) CXAtomicOperatorFind(gid CXAtomicOperatorGid) *CXAtomicOperator {
	index := CXAtomicOperatorGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXAtomicOperatorMngGids)) || mng.CXAtomicOperatorMngGids[index] != gid {
		return nil
	}
	return mng.CXAtomicOperatorMngObjects[index]
}

// CXAtomicOperatorRemove returns false when gid names no object.
func (mng *CXAtomicOperatorMng) CXAtomicOperatorRemove(gid CXAtomicOperatorGid) bool {
	if mng.CXAtomicOperatorFind(gid) == nil {
		return false
	}
	index, generation := CXAtomicOperatorGidReadIndex(gid), CXAtomicOperatorGidReadGeneration(gid)+1
	mng.CXAtomicOperatorMngObjects[index] = nil
	mng.CXAtomicOperatorMngGids[index] = CXAtomicOperatorGidMake(generation, index)
	if generation < CXAtomicOperatorGidGenerationLast {
		mng.CXAtomicOperatorMngFreeIndexes = append(mng.CXAtomicOperatorMngFreeIndexes, index)
	}
	return true
}
