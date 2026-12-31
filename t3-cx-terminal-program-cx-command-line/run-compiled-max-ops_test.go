package cx

import (
	"io"
	"os"
	"testing"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"

	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	done := make(chan []byte)
	go func() {
		b, _ := io.ReadAll(r)
		done <- b
	}()
	defer func() { os.Stdout = stdout }()
	fn()
	w.Close()
	return string(<-done)
}

// RunCompiled with an op limit steps out of nested calls (#81), stops at
// the limit, and neither traces to stdout nor grows the program (#110).
func TestFunctionalRunCompiledMaxOps(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	src := "package main\nimport \"sys/string\"\nfunc f() {\n\tstring.PrintLine(\"in f\")\n}\nfunc main() {\n\tf()\n\tf()\n\tfor true {\n\t}\n}\n"
	if err := parsing.SourceStringsParse(compileState, []string{src}, []ast.CXSourceFilePathText{"step.cx"}); err != nil {
		t.Fatal(err)
	}
	if err := parsing.SysInitFunctionAdd(compileState); err != nil {
		t.Fatal(err)
	}
	compileState.CxCompileStateAst.CxIrState.StringPool.StringPoolFreeze()
	before := len(compileState.CxCompileStateAst.CXAtomicOps)
	out := captureStdout(t, func() {
		if err := interpreter.RunCompiled(compileState.CxCompileStateAst, 1000, nil); err != nil {
			t.Fatal(err)
		}
	})
	if out != "in f\nin f\n" {
		t.Errorf("stdout %q, want %q", out, "in f\nin f\n")
	}
	if after := len(compileState.CxCompileStateAst.CXAtomicOps); after != before {
		t.Errorf("CXAtomicOps grew from %d to %d", before, after)
	}
}
