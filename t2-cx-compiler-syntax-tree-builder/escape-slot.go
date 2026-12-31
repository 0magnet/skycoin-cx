package astbuild

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// escapeSlot is the frame slot of an escaped local, a root for the GC.
type escapeSlot struct {
	escapeSlotName   stringpool.StringGid
	escapeSlotOffset valuetypes.CxMemoryAddress
}
