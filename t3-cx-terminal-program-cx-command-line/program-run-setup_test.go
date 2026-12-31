package cx

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	netopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-net-opcodes"
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"
	registry "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-all-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

func TestMain(m *testing.M) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	if os.Getenv("CX_TEST_RUN_MAIN") == "1" {
		os.Args = append([]string{"cx"}, os.Args[1:]...)
		CommandExecuteFon()
		os.Exit(0)
	}
	// The children of TestIntegrationExecutionRecords run outside the test framework,
	// as cx runs.
	if path := os.Getenv(compileDamagedEnv); path != "" {
		compileDamagedChild(compileState, path)
	}
	if args := os.Getenv(executionRecordsImageEnv); args != "" {
		executionRecordsImageChild(compileState, executionRecordsChildArguments(args))
	}
	if args := os.Getenv(executionRecordsProgramHashEnv); args != "" {
		executionRecordsProgramHashChild(compileState, executionRecordsChildArguments(args))
	}
	os.Exit(m.Run())
}

// cx with no arguments used to exit silently instead of starting the REPL.
// See #145.
func TestIntegrationNoArgsStartsRepl(t *testing.T) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	cmd.Stdin = strings.NewReader("")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Bye!") {
		t.Fatalf("cx with no arguments did not start the REPL, output %q", out)
	}
}

// initProgram gives compileState a new program, as the cx command does.
func initProgram(compileState *astbuild.CxCompileState) {
	table := astbuild.CompilerConstantTableMakeFof()
	fileopcodes.ConstantsInit(table.CompilerConstantTableI32AddFon)
	netopcodes.ConstantsInit(table.CompilerConstantTableI32AddFon)
	*compileState = *astbuild.CxCompileStateMakeFof(registry.CxAstWithoutPackagesMakeFof(), table)
	registry.PackagesRegister(compileState.CxCompileStateAst)
}
