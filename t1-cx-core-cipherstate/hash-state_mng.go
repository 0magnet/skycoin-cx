package cipherstate

// HashStateMngObjectCountMaximum is the most HashState objects at a time.
const HashStateMngObjectCountMaximum = 64

// HashStateMng is the list of all HashState objects of a run, with a limit. The index in a gid is
// the position in both lists. An object never moves in memory.
type HashStateMng struct {
	HashStateMngObjects [HashStateMngObjectCountMaximum]*HashState   // nil in a free place
	HashStateMngGids    [HashStateMngObjectCountMaximum]HashStateGid // of the object, or of the next object in a free place, 0 before the first
}

// HashStateCreate makes an object in the lowest free place, or returns HashStateGidNil when
// there is none.
func (mng *HashStateMng) HashStateCreate() HashStateGid {
	for index, gid := range mng.HashStateMngGids {
		if mng.HashStateMngObjects[index] != nil || HashStateGidReadGeneration(gid) == HashStateGidGenerationLast {
			continue
		}
		if gid == HashStateGidNil {
			mng.HashStateMngGids[index] = HashStateGidMake(HashStateGidGenerationFirst, uint32(index))
		}
		mng.HashStateMngObjects[index] = &HashState{}
		return mng.HashStateMngGids[index]
	}
	return HashStateGidNil
}

// HashStateFind returns nil when gid names no object.
func (mng *HashStateMng) HashStateFind(gid HashStateGid) *HashState {
	index := HashStateGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.HashStateMngGids)) || mng.HashStateMngGids[index] != gid {
		return nil
	}
	return mng.HashStateMngObjects[index]
}

// HashStateRemove returns false when gid names no object.
func (mng *HashStateMng) HashStateRemove(gid HashStateGid) bool {
	if mng.HashStateFind(gid) == nil {
		return false
	}
	index, generation := HashStateGidReadIndex(gid), HashStateGidReadGeneration(gid)+1
	mng.HashStateMngObjects[index] = nil
	mng.HashStateMngGids[index] = HashStateGidMake(generation, index)
	return true
}
