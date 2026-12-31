package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// CollectionRootFrame is a live frame, its frame pointer and the roots of its
// function.
type CollectionRootFrame struct {
	CollectionRootFramePointer valuetypes.CxMemoryAddress
	CollectionRootFrameRoots   []CollectionRoot
}
