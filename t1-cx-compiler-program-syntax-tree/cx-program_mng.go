package ast

// CXProgramMng is the list of all CXProgram objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXProgramMng struct {
	CXProgramMngObjects     []*CXProgram   // nil in a free place
	CXProgramMngGids        []CXProgramGid // of the object, or of the next object in a free place
	CXProgramMngFreeIndexes []uint32
}

func (mng *CXProgramMng) CXProgramCreate() CXProgramGid {
	if count := len(mng.CXProgramMngFreeIndexes); count > 0 {
		index := mng.CXProgramMngFreeIndexes[count-1]
		mng.CXProgramMngFreeIndexes = mng.CXProgramMngFreeIndexes[:count-1]
		mng.CXProgramMngObjects[index] = &CXProgram{}
		return mng.CXProgramMngGids[index]
	}
	gid := CXProgramGidMake(CXProgramGidGenerationFirst, uint32(len(mng.CXProgramMngObjects)))
	mng.CXProgramMngObjects = append(mng.CXProgramMngObjects, &CXProgram{})
	mng.CXProgramMngGids = append(mng.CXProgramMngGids, gid)
	return gid
}

// CXProgramFind returns nil when gid names no object.
func (mng *CXProgramMng) CXProgramFind(gid CXProgramGid) *CXProgram {
	index := CXProgramGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXProgramMngGids)) || mng.CXProgramMngGids[index] != gid {
		return nil
	}
	return mng.CXProgramMngObjects[index]
}

// CXProgramRemove returns false when gid names no object.
func (mng *CXProgramMng) CXProgramRemove(gid CXProgramGid) bool {
	if mng.CXProgramFind(gid) == nil {
		return false
	}
	index, generation := CXProgramGidReadIndex(gid), CXProgramGidReadGeneration(gid)+1
	mng.CXProgramMngObjects[index] = nil
	mng.CXProgramMngGids[index] = CXProgramGidMake(generation, index)
	if generation < CXProgramGidGenerationLast {
		mng.CXProgramMngFreeIndexes = append(mng.CXProgramMngFreeIndexes, index)
	}
	return true
}
