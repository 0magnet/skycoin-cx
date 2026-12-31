package ast

// CXExpressionMng is the list of all CXExpression objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXExpressionMng struct {
	CXExpressionMngObjects     []*CXExpression   // nil in a free place
	CXExpressionMngGids        []CXExpressionGid // of the object, or of the next object in a free place
	CXExpressionMngFreeIndexes []uint32
}

func (mng *CXExpressionMng) CXExpressionCreate() CXExpressionGid {
	if count := len(mng.CXExpressionMngFreeIndexes); count > 0 {
		index := mng.CXExpressionMngFreeIndexes[count-1]
		mng.CXExpressionMngFreeIndexes = mng.CXExpressionMngFreeIndexes[:count-1]
		mng.CXExpressionMngObjects[index] = &CXExpression{}
		return mng.CXExpressionMngGids[index]
	}
	gid := CXExpressionGidMake(CXExpressionGidGenerationFirst, uint32(len(mng.CXExpressionMngObjects)))
	mng.CXExpressionMngObjects = append(mng.CXExpressionMngObjects, &CXExpression{})
	mng.CXExpressionMngGids = append(mng.CXExpressionMngGids, gid)
	return gid
}

// CXExpressionFind returns nil when gid names no object.
func (mng *CXExpressionMng) CXExpressionFind(gid CXExpressionGid) *CXExpression {
	index := CXExpressionGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXExpressionMngGids)) || mng.CXExpressionMngGids[index] != gid {
		return nil
	}
	return mng.CXExpressionMngObjects[index]
}

// CXExpressionRemove returns false when gid names no object.
func (mng *CXExpressionMng) CXExpressionRemove(gid CXExpressionGid) bool {
	if mng.CXExpressionFind(gid) == nil {
		return false
	}
	index, generation := CXExpressionGidReadIndex(gid), CXExpressionGidReadGeneration(gid)+1
	mng.CXExpressionMngObjects[index] = nil
	mng.CXExpressionMngGids[index] = CXExpressionGidMake(generation, index)
	if generation < CXExpressionGidGenerationLast {
		mng.CXExpressionMngFreeIndexes = append(mng.CXExpressionMngFreeIndexes, index)
	}
	return true
}
