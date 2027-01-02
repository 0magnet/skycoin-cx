package lower

import (
	"sync"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// opcodeTable is indexed by language opcode number. A zero entry is outside
// the subset.
type opcodeTable [opcodeTableCount]opcodeEntry

// opcodeTableRead returns the one table of the process, built at the first lowering. It
// depends on constant tables alone, and all programs share it, so nobody writes it.
var opcodeTableRead = sync.OnceValue(opcodeTableBuild)

// opcodeTableBuild returns a table of opcodeEntries by the live names of
// constants.OpcodeLifecycleTable. A name that is not live is a class B
// violation of this file.
func opcodeTableBuild() *opcodeTable {
	table := &opcodeTable{}
	for _, entry := range opcodeEntries {
		row, found := opcodetable.OpcodeLifecycleLiveByName(entry.opcodeEntryName)
		assert.SharedInvariantTrue(found, assert.ViolationText("lower: opcode "+entry.opcodeEntryName+" is not live"))
		assert.SharedInvariantTrue(row.Code > 0 && row.Code < opcodeTableCount, assert.ViolationText("lower: opcode "+entry.opcodeEntryName+" outside the table"))
		table[row.Code] = entry
	}
	return table
}
