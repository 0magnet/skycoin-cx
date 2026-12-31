package ast

// CXTypeSignatureMng is the list of all CXTypeSignature objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXTypeSignatureMng struct {
	CXTypeSignatureMngObjects     []*CXTypeSignature   // nil in a free place
	CXTypeSignatureMngGids        []CXTypeSignatureGid // of the object, or of the next object in a free place
	CXTypeSignatureMngFreeIndexes []uint32
}

func (mng *CXTypeSignatureMng) CXTypeSignatureCreate() CXTypeSignatureGid {
	if count := len(mng.CXTypeSignatureMngFreeIndexes); count > 0 {
		index := mng.CXTypeSignatureMngFreeIndexes[count-1]
		mng.CXTypeSignatureMngFreeIndexes = mng.CXTypeSignatureMngFreeIndexes[:count-1]
		mng.CXTypeSignatureMngObjects[index] = &CXTypeSignature{}
		return mng.CXTypeSignatureMngGids[index]
	}
	gid := CXTypeSignatureGidMake(CXTypeSignatureGidGenerationFirst, uint32(len(mng.CXTypeSignatureMngObjects)))
	mng.CXTypeSignatureMngObjects = append(mng.CXTypeSignatureMngObjects, &CXTypeSignature{})
	mng.CXTypeSignatureMngGids = append(mng.CXTypeSignatureMngGids, gid)
	return gid
}

// CXTypeSignatureFind returns nil when gid names no object.
func (mng *CXTypeSignatureMng) CXTypeSignatureFind(gid CXTypeSignatureGid) *CXTypeSignature {
	index := CXTypeSignatureGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXTypeSignatureMngGids)) || mng.CXTypeSignatureMngGids[index] != gid {
		return nil
	}
	return mng.CXTypeSignatureMngObjects[index]
}

// CXTypeSignatureRemove returns false when gid names no object.
func (mng *CXTypeSignatureMng) CXTypeSignatureRemove(gid CXTypeSignatureGid) bool {
	if mng.CXTypeSignatureFind(gid) == nil {
		return false
	}
	index, generation := CXTypeSignatureGidReadIndex(gid), CXTypeSignatureGidReadGeneration(gid)+1
	mng.CXTypeSignatureMngObjects[index] = nil
	mng.CXTypeSignatureMngGids[index] = CXTypeSignatureGidMake(generation, index)
	if generation < CXTypeSignatureGidGenerationLast {
		mng.CXTypeSignatureMngFreeIndexes = append(mng.CXTypeSignatureMngFreeIndexes, index)
	}
	return true
}
