package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// CollectionRootFrame is a live frame, its frame pointer and the roots of its
// function.
type CollectionRootFrame struct {
	CollectionRootFramePointer valuetypes.CxMemoryAddress
	CollectionRootFrameRoots   []CollectionRoot
}
