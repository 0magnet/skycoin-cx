//go:build !nocxos

package fileopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// OsprocOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupOsproc on its operands
// and reports false for any other opcode.
func OsprocOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 978:
		OpOsprocCommandWithSeparateOutputsExecuteFon(prgrm, inputs, outputs)
	case 979:
		OpOsprocCommandStartFon(prgrm, inputs, outputs)
	case 980:
		OpOsprocCommandRunningCheckFof(prgrm, inputs, outputs)
	case 981:
		OpOsprocCommandKillFon(prgrm, inputs, outputs)
	case 982:
		OpOsprocCommandEndWaitFon(prgrm, inputs, outputs)
	case 983:
		OpOsprocEnvironmentVariableReadFof(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
