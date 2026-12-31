package minimumpackages

// The old loop form of the terminal library, the opcodes of opcodetable.OpcodeGroupTerminal
// (decision D142). The vm and the native runtime run their own forms on the same
// t0-cx-runtime-program-terminal.

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// terminalBufferTypeInvalid is the runtime error of a buffer that is not a
// ui8 array.
type terminalBufferTypeInvalid struct{}

func (terminalBufferTypeInvalid) Error() string {
	return "a terminal buffer must be a ui8 array, such as var buffer [256]ui8"
}

// terminalBufferView returns the bytes of the ui8 array value, in place in
// program memory, or false after it raised the runtime error of a buffer
// that is not a ui8 array.
func terminalBufferView(prgrm *ast.CXProgram, cxValue *ast.CXValue) ([]byte, bool) {
	signature := cxValue.TypeSignature
	if signature.Type != ast.TypeArrayAtomic || signature.TypeGet(prgrm) != valuetypes.CxTypeCodeUi8 {
		ast.RuntimeFaultRaise(prgrm, terminalBufferTypeInvalid{})
		return nil, false
	}
	return prgrm.Memory[cxValue.Offset : cxValue.Offset+signature.ArraySizeGet(prgrm)], true
}

func OpOsCommandLineReadArgumentCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ArgCount())
}

func OpOsCommandLineReadArgumentBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if buffer, valid := terminalBufferView(prgrm, &inputs[1]); valid {
		outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ArgRead(inputs[0].I32Get(prgrm), buffer))
	}
}

func OpOsStandardInputReadLine(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if buffer, valid := terminalBufferView(prgrm, &inputs[0]); valid {
		outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.InputLineRead(buffer))
	}
}

func OpOsTerminalReadWindowSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	columns, rows := prgrm.ProgramRun.CxIrRunTerminal.ScreenSizeGet()
	outputs[0].I32Set(prgrm, columns)
	outputs[1].I32Set(prgrm, rows)
}

func OpOsTerminalClearScreen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenClear()
}

func OpOsTerminalMoveCursor(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenCursorMove(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm))
}

func OpOsTerminalSetCursorVisible(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenCursorVisibleSet(inputs[0].BoolGet(prgrm))
}

func OpOsTerminalSetTextStyle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenStyleSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm))
}

func OpOsTerminalSetRawInputMode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(inputs[0].BoolGet(prgrm)))
}

func OpOsTerminalReadPressedKeyCode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ScreenKeyRead())
}
