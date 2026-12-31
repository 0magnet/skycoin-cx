package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// CollectionRoot is a value the collection starts from. A frame root has a frame
// offset, flagged with EscapeOffsetFlag when the local escaped, and a
// global root an address. CollectionRootInner is added after the frame address.
type CollectionRoot struct {
	CollectionRootOffset valuetypes.CxMemoryAddress
	CollectionRootInner  valuetypes.CxMemoryAddress
	CollectionRootType   *ReferenceLayout
}
