package ast

// CXTypeSignatureStructMng is the list of all CXTypeSignatureStruct objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXTypeSignatureStructMng struct {
	CXTypeSignatureStructMngObjects     []*CXTypeSignatureStruct   // nil in a free place
	CXTypeSignatureStructMngGids        []CXTypeSignatureStructGid // of the object, or of the next object in a free place
	CXTypeSignatureStructMngFreeIndexes []uint32
}

func (mng *CXTypeSignatureStructMng) CXTypeSignatureStructCreate() CXTypeSignatureStructGid {
	if count := len(mng.CXTypeSignatureStructMngFreeIndexes); count > 0 {
		index := mng.CXTypeSignatureStructMngFreeIndexes[count-1]
		mng.CXTypeSignatureStructMngFreeIndexes = mng.CXTypeSignatureStructMngFreeIndexes[:count-1]
		mng.CXTypeSignatureStructMngObjects[index] = &CXTypeSignatureStruct{}
		return mng.CXTypeSignatureStructMngGids[index]
	}
	gid := CXTypeSignatureStructGidMake(CXTypeSignatureStructGidGenerationFirst, uint32(len(mng.CXTypeSignatureStructMngObjects)))
	mng.CXTypeSignatureStructMngObjects = append(mng.CXTypeSignatureStructMngObjects, &CXTypeSignatureStruct{})
	mng.CXTypeSignatureStructMngGids = append(mng.CXTypeSignatureStructMngGids, gid)
	return gid
}

// CXTypeSignatureStructFind returns nil when gid names no object.
func (mng *CXTypeSignatureStructMng) CXTypeSignatureStructFind(gid CXTypeSignatureStructGid) *CXTypeSignatureStruct {
	index := CXTypeSignatureStructGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXTypeSignatureStructMngGids)) || mng.CXTypeSignatureStructMngGids[index] != gid {
		return nil
	}
	return mng.CXTypeSignatureStructMngObjects[index]
}

// CXTypeSignatureStructRemove returns false when gid names no object.
func (mng *CXTypeSignatureStructMng) CXTypeSignatureStructRemove(gid CXTypeSignatureStructGid) bool {
	if mng.CXTypeSignatureStructFind(gid) == nil {
		return false
	}
	index, generation := CXTypeSignatureStructGidReadIndex(gid), CXTypeSignatureStructGidReadGeneration(gid)+1
	mng.CXTypeSignatureStructMngObjects[index] = nil
	mng.CXTypeSignatureStructMngGids[index] = CXTypeSignatureStructGidMake(generation, index)
	if generation < CXTypeSignatureStructGidGenerationLast {
		mng.CXTypeSignatureStructMngFreeIndexes = append(mng.CXTypeSignatureStructMngFreeIndexes, index)
	}
	return true
}
