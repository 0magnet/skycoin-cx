//go:build !nocxos

package fileopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// OsprocOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupOsproc on its operands
// and reports false for any other opcode.
func OsprocOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 978:
		OpOsprocCommandExecuteWithSeparateOutputs(prgrm, inputs, outputs)
	case 979:
		OpOsprocCommandStart(prgrm, inputs, outputs)
	case 980:
		OpOsprocCommandCheckRunning(prgrm, inputs, outputs)
	case 981:
		OpOsprocCommandKill(prgrm, inputs, outputs)
	case 982:
		OpOsprocCommandWaitUntilFinished(prgrm, inputs, outputs)
	case 983:
		OpOsprocEnvironmentVariableRead(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
