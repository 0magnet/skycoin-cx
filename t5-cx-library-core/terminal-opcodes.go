package core

// The old loop form of the terminal library, the opcodes of opcodetable.OpcodeGroupTerminal
// (decision D142). The vm and the native runtime run their own forms on the same
// t0-cx-core-terminal.

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	// GCREACH: t3-cx-core-ast owns the heap. These handlers allocate nothing on it, see
	// docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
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

func OpOsCommandLineArgumentCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ArgCount())
}

func OpOsCommandLineArgumentBytesReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if buffer, valid := terminalBufferView(prgrm, &inputs[1]); valid {
		outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ArgRead(inputs[0].I32Get(prgrm), buffer))
	}
}

func OpOsStandardInputLineReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if buffer, valid := terminalBufferView(prgrm, &inputs[0]); valid {
		outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.InputLineRead(buffer))
	}
}

func OpOsTerminalWindowSizeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	columns, rows := prgrm.ProgramRun.CxIrRunTerminal.ScreenSizeGet()
	outputs[0].I32Set(prgrm, columns)
	outputs[1].I32Set(prgrm, rows)
}

func OpOsTerminalScreenClearFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenClear()
}

func OpOsTerminalCursorMoveFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenCursorMove(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm))
}

func OpOsTerminalCursorVisibilitySetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenCursorVisibleSet(inputs[0].BoolGet(prgrm))
}

func OpOsTerminalTextStyleSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunTerminal.ScreenStyleSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm))
}

func OpOsTerminalRawInputModeSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ScreenRawSet(inputs[0].BoolGet(prgrm)))
}

func OpOsTerminalPressedKeyCodeReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, prgrm.ProgramRun.CxIrRunTerminal.ScreenKeyRead())
}
