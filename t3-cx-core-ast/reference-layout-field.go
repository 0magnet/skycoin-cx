package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// ReferenceLayoutField is a field of a struct that holds references.
type ReferenceLayoutField struct {
	ReferenceLayoutFieldOffset valuetypes.CxMemoryAddress
	ReferenceLayoutFieldType   *ReferenceLayout
}
