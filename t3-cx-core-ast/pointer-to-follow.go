package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// PointerToFollow is a pointer the mark has yet to follow, and its ReferenceLayout.
type PointerToFollow struct {
	PointerToFollowAddress valuetypes.CxMemoryAddress
	PointerToFollowType    *ReferenceLayout
}
