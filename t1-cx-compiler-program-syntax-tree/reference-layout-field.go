package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// ReferenceLayoutField is a field of a struct that holds references.
type ReferenceLayoutField struct {
	ReferenceLayoutFieldOffset valuetypes.CxMemoryAddress
	ReferenceLayoutFieldType   *ReferenceLayout
}
