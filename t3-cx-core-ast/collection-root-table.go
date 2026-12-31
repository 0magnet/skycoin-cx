package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// CollectionRootTable is everything the collection reads besides the heap: the
// roots of the globals, the live frames and the stack size, below which a
// frame offset is relative to its frame.
type CollectionRootTable struct {
	CollectionRootTableGlobals        []CollectionRoot
	CollectionRootTableFrames         []CollectionRootFrame
	CollectionRootTableStackSizeBytes valuetypes.CxMemoryAddress
}
