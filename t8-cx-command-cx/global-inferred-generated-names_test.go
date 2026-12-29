package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// A global without a type is typed by compiling its value in a function and
// a local whose names the compiler makes up. A value that already uses those
// names gets the next free ones, so the globals keep their values.
func TestFunctionalGlobalInferredGeneratedNames(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	const source = `package main
var cxGlobalValue i32 = 1
var cxGlobalValue0 i32 = 2
var cxGlobalValue1 i32 = 4
var cxGlobalInitializer i32 = 8
var inferred = cxGlobalValue + cxGlobalValue0 + cxGlobalValue1 + cxGlobalInitializer
func main() {
	global inferred
	i32.print(inferred)
}
`
	printed, problems := sourceCompileRunOutput(t, compileState, ast.CompileTarget{}, source)
	if problems != nil || printed != "15\n" {
		t.Errorf("printed %q, errors %q, want 15", printed, problems)
	}
}
