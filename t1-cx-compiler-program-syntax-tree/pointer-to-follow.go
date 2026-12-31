package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// PointerToFollow is a pointer the mark has yet to follow, and its ReferenceLayout.
type PointerToFollow struct {
	PointerToFollowAddress valuetypes.CxMemoryAddress
	PointerToFollowType    *ReferenceLayout
}
