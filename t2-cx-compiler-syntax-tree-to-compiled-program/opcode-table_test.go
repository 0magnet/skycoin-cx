package lower

import (
	"testing"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// Every lowering reads the table that the first one built, and no lowering changes it.
func TestFunctionalOpcodeTableBuiltOnce(t *testing.T) {
	table := opcodeTableRead()
	for range 2 {
		CxAstToCxIrImageConvertFof(&ast.CXProgram{CxIrState: &ast.CxIrState{}})
		if opcodeTableRead() != table {
			t.Fatal("a lowering built the table again")
		}
	}
	if *table != *opcodeTableBuild() {
		t.Error("a lowering changed the table")
	}
}
