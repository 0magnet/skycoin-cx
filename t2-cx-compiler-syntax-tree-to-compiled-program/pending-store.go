package lower

import (
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// pendingStore is the copy from scratch to a computed output place, made
// after the instruction that writes the output.
type pendingStore struct {
	pendingStoreActive bool
	pendingStoreInstr  ir.CxIrInstruction
}
