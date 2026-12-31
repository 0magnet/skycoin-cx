package core

import (
	// GCREACH: t3-cx-core-ast owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// coreOpcodeDispatchTerminal runs the opcode code of opcodetable.OpcodeGroupTerminal on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchTerminal(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 876:
		OpOsCommandLineArgumentCountReadFof(prgrm, inputs, outputs)
	case 877:
		OpOsCommandLineArgumentBytesReadFon(prgrm, inputs, outputs)
	case 878:
		OpOsStandardInputLineReadFon(prgrm, inputs, outputs)
	case 1007:
		OpOsTerminalWindowSizeReadFof(prgrm, inputs, outputs)
	case 1008:
		OpOsTerminalScreenClearFon(prgrm, inputs, outputs)
	case 1009:
		OpOsTerminalCursorMoveFon(prgrm, inputs, outputs)
	case 1010:
		OpOsTerminalCursorVisibilitySetFon(prgrm, inputs, outputs)
	case 1011:
		OpOsTerminalTextStyleSetFon(prgrm, inputs, outputs)
	case 1012:
		OpOsTerminalRawInputModeSetFon(prgrm, inputs, outputs)
	case 1013:
		OpOsTerminalPressedKeyCodeReadFon(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
