package cx

import (
	"testing"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// terminalScreenTest is a terminal of 100 by 30 whose input is the keys of
// a text interface, which writes its control sequences to the prints.
type terminalScreenTest struct {
	terminalScreenTestInput []byte
	terminalScreenTestRaw   bool
}

func (screen *terminalScreenTest) ScreenSizeGet() (int32, int32) { return 100, 30 }
func (screen *terminalScreenTest) ScreenWrite(sequence []byte)   {}
func (screen *terminalScreenTest) ScreenRawSet(raw bool) bool {
	screen.terminalScreenTestRaw = raw
	return true
}
func (screen *terminalScreenTest) ScreenInputRead(buffer []byte) int {
	count := copy(buffer, screen.terminalScreenTestInput)
	screen.terminalScreenTestInput = screen.terminalScreenTestInput[count:]
	return count
}

// A CX program reads the size and the keys of a terminal a host supplies.
func TestFunctionalTerminalScreenHost(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	screen := &terminalScreenTest{terminalScreenTestInput: []byte("\x1b[A\x1b[Dq")}
	compileRunSources(t, compileState, []string{"keys.cx"}, []string{`package main

import "sys/os"

func main() {
	var columns i32
	var rows i32
	columns, rows = os.TerminalReadWindowSize()
	printf("%d %d %v\n", columns, rows, os.TerminalSetRawInputMode(true))
	var key i32 = os.TerminalReadPressedKeyCode()
	for key != 113 {
		if key >= 0 {
			printf("key %d\n", key)
		}
		key = os.TerminalReadPressedKeyCode()
	}
	printf("%d %v\n", os.TerminalReadPressedKeyCode(), os.TerminalSetRawInputMode(false))
}
`})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeTerminal] = true
	compileState.CxCompileStateAst.ProgramRun.CxIrRunTerminal.ScreenSet(screen)
	var code int32
	printed := captureStdout(t, func() { code = programrun.ExecutorRun(compileState.CxCompileStateAst, programrun.ExecutorOld, nil) })
	if want := "100 30 true\nkey 256\nkey 259\n-1 true\n"; code != 0 || printed != want || screen.terminalScreenTestRaw {
		t.Fatalf("code %d, printed %q, want %q, raw %v", code, printed, want, screen.terminalScreenTestRaw)
	}
}
