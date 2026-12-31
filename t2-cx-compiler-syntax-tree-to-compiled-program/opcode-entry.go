package lower

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// opcodeEntry maps a language opcode to the image opcode with the same
// operands, inputs then outputs as A, B and C.
type opcodeEntry struct {
	opcodeEntryName    opcodetable.CXBuiltinName
	opcodeEntryOpcode  ir.CxIrOpcode
	opcodeEntryInputs  int
	opcodeEntryOutputs int
}
