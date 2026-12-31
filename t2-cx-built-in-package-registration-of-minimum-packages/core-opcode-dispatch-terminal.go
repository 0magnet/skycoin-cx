package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// coreOpcodeDispatchTerminal runs the opcode code of opcodetable.OpcodeGroupTerminal on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchTerminal(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 876:
		OpOsCommandLineReadArgumentCount(prgrm, inputs, outputs)
	case 877:
		OpOsCommandLineReadArgumentBytes(prgrm, inputs, outputs)
	case 878:
		OpOsStandardInputReadLine(prgrm, inputs, outputs)
	case 1007:
		OpOsTerminalReadWindowSize(prgrm, inputs, outputs)
	case 1008:
		OpOsTerminalClearScreen(prgrm, inputs, outputs)
	case 1009:
		OpOsTerminalMoveCursor(prgrm, inputs, outputs)
	case 1010:
		OpOsTerminalSetCursorVisible(prgrm, inputs, outputs)
	case 1011:
		OpOsTerminalSetTextStyle(prgrm, inputs, outputs)
	case 1012:
		OpOsTerminalSetRawInputMode(prgrm, inputs, outputs)
	case 1013:
		OpOsTerminalReadPressedKeyCode(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
