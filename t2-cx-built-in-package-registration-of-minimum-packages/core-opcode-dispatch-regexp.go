//go:build !noregexp

package minimumpackages

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	regexp "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-regexp-opcodes"
)

// coreOpcodeDispatchRegexp runs the opcode code of opcodetable.OpcodeGroupRegexp on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchRegexp(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 203:
		regexp.OpRegexpRegularExpressionCompileOrReturnErrorText(prgrm, inputs, outputs)
	case 204:
		regexp.OpRegexpRegularExpressionCompileOrExitProgram(prgrm, inputs, outputs)
	case 205:
		regexp.OpRegexpFindFirstMatchText(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
