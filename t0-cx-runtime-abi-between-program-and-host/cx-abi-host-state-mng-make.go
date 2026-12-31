package cxabi

// CxAbiHostStateMngMake returns a manager with room for objectCountMaximum states. Only
// one goroutine at a time may create or remove, and programs may find at the same time.
func CxAbiHostStateMngMake(objectCountMaximum int) *CxAbiHostStateMng {
	return &CxAbiHostStateMng{
		CxAbiHostStateMngObjects: make([]*CxAbiHostState, objectCountMaximum),
		CxAbiHostStateMngGids:    make([]CxAbiHostStateGid, objectCountMaximum),
	}
}

// CxAbiHostStateReadCount returns how many states there are.
func (mng *CxAbiHostStateMng) CxAbiHostStateReadCount() int {
	count := 0
	for _, state := range mng.CxAbiHostStateMngObjects {
		if state != nil {
			count++
		}
	}
	return count
}

// CxAbiHostStateRemoveAll removes every state. No gid from before names a state that is
// made later.
func (mng *CxAbiHostStateMng) CxAbiHostStateRemoveAll() {
	for _, gid := range mng.CxAbiHostStateMngGids {
		mng.CxAbiHostStateRemove(gid)
	}
}
