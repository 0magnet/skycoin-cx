//go:build !noregexp

package core

import (
	// GCREACH: t3-cx-core-ast owns the heap. The switch hands the operands to the
	// handlers and allocates nothing, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	regexp "github.com/skycoin/skycoin-cx/t4-cx-library-regexp"
)

// coreOpcodeDispatchRegexp runs the opcode code of opcodetable.OpcodeGroupRegexp on its operands
// and reports false for any other opcode.
func coreOpcodeDispatchRegexp(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 203:
		regexp.OpRegexpRegularExpressionWithErrorTextCompileFon(prgrm, inputs, outputs)
	case 204:
		regexp.OpRegexpRegularExpressionWithRunFaultCompileFon(prgrm, inputs, outputs)
	case 205:
		regexp.OpRegexpFirstMatchTextFindFof(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
