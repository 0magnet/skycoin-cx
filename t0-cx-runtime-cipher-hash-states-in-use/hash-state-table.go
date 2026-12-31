// Package cipherstate holds which incremental hash states of the cipher
// library are taken, the handles that the old loop and the vm both give
// out, see docs/CipherLibrary.md. It uses only the standard library, so the
// vm reaches it in every build and every core. The hashes themselves are
// in t2-cx-built-in-package-cipher-opcodes, by the same handle.
package cipherstate

// HashStateNew takes a free state and returns its index, the handle of a CX
// program, or false when every state is taken.
func (hashStates *HashStateMng) HashStateNew() (int32, bool) {
	gid := hashStates.HashStateCreate()
	if gid == HashStateGidNil {
		return -1, false
	}
	return int32(HashStateGidReadIndex(gid)), true
}

// HashStateIndexFindGid returns the gid of the state that hashStateIndex names, or
// HashStateGidNil when it names no taken state.
func (hashStates *HashStateMng) HashStateIndexFindGid(hashStateIndex int32) HashStateGid {
	if uint32(hashStateIndex) >= HashStateMngObjectCountMaximum || hashStates.HashStateMngObjects[hashStateIndex] == nil {
		return HashStateGidNil
	}
	return hashStates.HashStateMngGids[hashStateIndex]
}

// HashStateIndexRelease frees the state hashStateIndex names, and reports
// false when it names no taken state.
func (hashStates *HashStateMng) HashStateIndexRelease(hashStateIndex int32) bool {
	return hashStates.HashStateRemove(hashStates.HashStateIndexFindGid(hashStateIndex))
}
