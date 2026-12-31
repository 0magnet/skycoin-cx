package cx

import (
	"io"
	"os"
	"strings"
	"testing"
	"time"

	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

const hello = "package main\nimport \"sys/string\"\nfunc main() {\n\tstring.PrintLine(\"hi\")\n}\n"

// compileStateMake returns the state of a session with a program of its own.
// Another test of this package may have left its source files for the session.
func compileStateMake() *astbuild.CxCompileState {
	cxSourceFilesOfReplSetFon(nil, nil)
	table := astbuild.CompilerConstantTableMakeFof()
	fileopcodes.ConstantsInit(table.CompilerConstantTableI32AddFon)
	compileState := astbuild.CxCompileStateMakeFof(registry.CxAstWithoutPackagesMakeFof(), table)
	registry.PackagesRegister(compileState.CxCompileStateAst)
	return compileState
}

func eval(t *testing.T, compileState *astbuild.CxCompileState, code string) string {
	t.Helper()
	stdout := os.Stdout
	start := time.Now()
	out := cxSourceInReplExecuteFon(compileState, code)
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("Eval took %v", d)
	}
	if os.Stdout != stdout {
		os.Stdout = stdout
		t.Fatal("Eval left os.Stdout redirected")
	}
	return out
}

// The error returns used to leave os.Stdout pointing at the pipe. See #147.
func TestFunctionalEvalErrorRestoresStdout(t *testing.T) {
	compileState := compileStateMake()
	for _, code := range []string{
		"package foo\nfunc bar() {\n}\n",
		"package main\nfunc foo() {\n}\n",
	} {
		if out := eval(t, compileState, code); out == "" {
			t.Errorf("Eval(%q) returned no error", code)
		}
		if out := eval(t, compileState, hello); out != "hi\n" {
			t.Fatalf("Eval after %q: got %q, want %q", code, out, "hi\n")
		}
	}
}

// Output larger than the pipe buffer used to block Eval until it timed out.
// See #147.
func TestFunctionalEvalLargeOutput(t *testing.T) {
	compileState := compileStateMake()
	const line = "0123456789012345678901234567890123456789\n"
	out := eval(t, compileState, `package main
import "sys/string"
func main() {
	var i i32
	for i = 0; i < 5000; i++ {
		string.PrintLine("0123456789012345678901234567890123456789")
	}
}
`)
	if want := strings.Repeat(line, 5000); out != want {
		t.Fatalf("got %d bytes of output, want %d: %.80q", len(out), len(want), out)
	}
}

// Operators used to keep the argument index of the program that first used
// them, so the next program read the wrong argument. See #174.
func TestFunctionalEvalNoStateBetweenPrograms(t *testing.T) {
	compileState := compileStateMake()
	a := "package main\nfunc main() {\n\tvar i i32 = 1\n\ti++\n\tbool.print(i < 3)\n}\n"
	b := "package main\nfunc main() {\n\tvar f f32 = 1.5\n\tf32.print(f + 2.0)\n}\n"
	if out := eval(t, compileState, a); out != "true\n" {
		t.Fatalf("Eval(a): got %q, want %q", out, "true\n")
	}
	stderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	out := eval(t, compileState, b)
	os.Stderr = stderr
	w.Close()
	var errs strings.Builder
	io.Copy(&errs, r)
	if out != "3.5\n" || errs.Len() > 0 {
		t.Fatalf("Eval(b) after Eval(a): got %q, compile output %q", out, errs.String())
	}
}

// A program that fails to compile used to run anyway. See #189.
func TestFunctionalEvalCompileErrorDoesNotRun(t *testing.T) {
	compileState := compileStateMake()
	bad := "package main\nfunc main() {\n\tvar x i32 = \"s\"\n\ti32.print(x)\n}\n"
	if out := eval(t, compileState, bad); out != "compilation error" {
		t.Fatalf("Eval(bad): got %q, want %q", out, "compilation error")
	}
	if out := eval(t, compileState, hello); out != "hi\n" {
		t.Fatalf("Eval after a compile error: got %q, want %q", out, "hi\n")
	}
}

// An initialization cycle is found by SysInitFunctionAdd, after parsing, and
// used to run anyway. See #519.
func TestFunctionalEvalInitCycleDoesNotRun(t *testing.T) {
	compileState := compileStateMake()
	cycle := "package main\nvar a i32 = b\nvar b i32 = a + 1\nfunc main() { global a\n\ti32.print(a)\n}\n"
	stderr := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	out := eval(t, compileState, cycle)
	os.Stderr = stderr
	w.Close()
	io.Copy(io.Discard, r)
	if out != "compilation error" {
		t.Fatalf("Eval(cycle): got %q, want %q", out, "compilation error")
	}
	if out := eval(t, compileState, hello); out != "hi\n" {
		t.Fatalf("Eval after an init cycle: got %q, want %q", out, "hi\n")
	}
}

// With a target function the prompt names it, and the first end of input
// leaves the function before the second ends the REPL.
func TestFunctionalReplTargetFunctionPrompt(t *testing.T) {
	compileState := compileStateMake()
	stdin, stdout := os.Stdin, os.Stdout
	inputReader, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	inputWriter.Close()
	outputReader, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Stdin, os.Stdout = stdin, stdout
		ReplTargetFunctionName = ""
	})
	os.Stdin, os.Stdout = inputReader, outputWriter
	ReplTargetFunctionName = "loop"
	StandardInputInReplExecuteFon(compileState)
	os.Stdin, os.Stdout = stdin, stdout
	outputWriter.Close()
	printed, _ := io.ReadAll(outputReader)
	const want = "\n:func loop {...\n\t* * \nBye!\n"
	if !strings.HasSuffix(string(printed), want) || ReplTargetFunctionName != "" {
		t.Errorf("printed %q, target %q, want the suffix %q and no target", printed, ReplTargetFunctionName, want)
	}
}

// replRunPiped runs the REPL on input as piped stdin with main selected and
// returns what it printed.
func replRunPiped(t *testing.T, compileState *astbuild.CxCompileState, input string) string {
	t.Helper()
	stdin, stdout := os.Stdin, os.Stdout
	inputReader, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	outputReader, outputWriter, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	printed := make(chan []byte, 1)
	go func() {
		text, _ := io.ReadAll(outputReader)
		printed <- text
	}()
	go func() {
		io.WriteString(inputWriter, input)
		inputWriter.Close()
	}()
	t.Cleanup(func() {
		os.Stdin, os.Stdout = stdin, stdout
		ReplTargetFunctionName = ""
	})
	os.Stdin, os.Stdout = inputReader, outputWriter
	ReplTargetFunctionName = "main"
	StandardInputInReplExecuteFon(compileState)
	os.Stdin, os.Stdout = stdin, stdout
	outputWriter.Close()
	return string(<-printed)
}

// Every line typed at the REPL used to fail with "unexpected COLON", because
// it was wrapped in a ":func main {" the grammar no longer has. See #804.
func TestFunctionalReplPipedStdinLines(t *testing.T) {
	compileState := compileStateMake()
	printed := replRunPiped(t, compileState, `func double(x i32) (y i32) {
	y = x * 2
}
var n i32 = 21
i32.print(double(n))
var zero i32
i32.print(n / zero)
i32.print(n)
:dp
`)
	const want = "\t* ... ... :func main {...\n" +
		"\t* :func main {...\n" +
		"\t* 42\n" +
		":func main {...\n\t* :func main {...\n" +
		"\t* error: repl:10, CX_RUNTIME_ERROR, runtime error: integer divide by zero\n"
	if !strings.Contains(printed, want) {
		t.Fatalf("printed\n%s\nwant it to hold\n%s", printed, want)
	}
	// A runtime error leaves the line out and the REPL goes on.
	if want := "\n:func main {...\n\t* 21\n:func main {...\n\t* 0.- Package: main\n"; !strings.Contains(printed, want) {
		t.Fatalf("printed\n%s\nwant it to hold\n%s", printed, want)
	}
	if !strings.Contains(printed, "Function: double (1:x i32) (2:y i32)") || !strings.HasSuffix(printed, "\t* * \nBye!\n") {
		t.Fatalf("printed\n%s\nwant the syntax tree to hold double, then the end of input", printed)
	}
}
