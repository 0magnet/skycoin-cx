package ast

// CXPackageMng is the list of all CXPackage objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXPackageMng struct {
	CXPackageMngObjects     []*CXPackage   // nil in a free place
	CXPackageMngGids        []CXPackageGid // of the object, or of the next object in a free place
	CXPackageMngFreeIndexes []uint32
}

func (mng *CXPackageMng) CXPackageCreate() CXPackageGid {
	if count := len(mng.CXPackageMngFreeIndexes); count > 0 {
		index := mng.CXPackageMngFreeIndexes[count-1]
		mng.CXPackageMngFreeIndexes = mng.CXPackageMngFreeIndexes[:count-1]
		mng.CXPackageMngObjects[index] = &CXPackage{}
		return mng.CXPackageMngGids[index]
	}
	gid := CXPackageGidMake(CXPackageGidGenerationFirst, uint32(len(mng.CXPackageMngObjects)))
	mng.CXPackageMngObjects = append(mng.CXPackageMngObjects, &CXPackage{})
	mng.CXPackageMngGids = append(mng.CXPackageMngGids, gid)
	return gid
}

// CXPackageFind returns nil when gid names no object.
func (mng *CXPackageMng) CXPackageFind(gid CXPackageGid) *CXPackage {
	index := CXPackageGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXPackageMngGids)) || mng.CXPackageMngGids[index] != gid {
		return nil
	}
	return mng.CXPackageMngObjects[index]
}

// CXPackageRemove returns false when gid names no object.
func (mng *CXPackageMng) CXPackageRemove(gid CXPackageGid) bool {
	if mng.CXPackageFind(gid) == nil {
		return false
	}
	index, generation := CXPackageGidReadIndex(gid), CXPackageGidReadGeneration(gid)+1
	mng.CXPackageMngObjects[index] = nil
	mng.CXPackageMngGids[index] = CXPackageGidMake(generation, index)
	if generation < CXPackageGidGenerationLast {
		mng.CXPackageMngFreeIndexes = append(mng.CXPackageMngFreeIndexes, index)
	}
	return true
}
