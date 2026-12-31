package cx

import (
	"strings"
	"testing"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// The -ast output gives each statement the whole text of its source line,
// which the lexer collects as it reads the line.
func TestFunctionalLexerLineText(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	const source = "package main\nfunc main() {\n\tvar a i32 = 40\n\ti32.print(a + 2)\n}\n"
	if problems := compileTimeIfCompile(t, compileState, ast.CompileTarget{}, source); problems != nil {
		t.Fatal(problems)
	}
	tree := string(ast.ToString(compileState.CxCompileStateAst))
	for _, want := range []string{"Line: 3: var a i32 = 40\n", "Line: 4: i32.print(a + 2)\n"} {
		if !strings.Contains(tree, want) {
			t.Errorf("the AST holds no %q:\n%s", want, tree)
		}
	}
}
