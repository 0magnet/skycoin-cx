package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

type StackSegmentStruct struct {
	SizeBytes valuetypes.CxMemoryAddress // This field stores the size of a CX program's stack
	StartsAt  valuetypes.CxMemoryAddress // Offset at which the stack segment starts in a CX program's memory
	Pointer   valuetypes.CxMemoryAddress // At what byte the current stack frame is
}
