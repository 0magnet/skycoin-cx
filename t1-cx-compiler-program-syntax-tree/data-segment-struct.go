package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

type DataSegmentStruct struct {
	SizeBytes valuetypes.CxMemoryAddress // This field stores the size of a CX program's data segment size
	StartsAt  valuetypes.CxMemoryAddress // Offset at which the data segment starts in a CX program's memory
}
