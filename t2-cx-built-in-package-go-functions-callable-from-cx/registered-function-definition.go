package extension

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// RegisteredFunctionDefinition is one CX function of a library.
type RegisteredFunctionDefinition struct {
	// RegisteredFunctionDefinitionName is the name a CX program calls, package and function,
	// such as tcell.CellSet.
	RegisteredFunctionDefinitionName string
	// RegisteredFunctionDefinitionInputs and RegisteredFunctionDefinitionOutputs are the CX types separated by
	// spaces, as the opcode tables write them: an atomic type such as i32 or
	// str, a slice such as []ui8 or [][]ui8, or a struct as name:package.Struct.
	RegisteredFunctionDefinitionInputs  string
	RegisteredFunctionDefinitionOutputs string
	// RegisteredFunctionDefinitionRun runs the function on the old loop. It reads inputs and
	// writes outputs with the getters and setters of ast.CXValue.
	RegisteredFunctionDefinitionRun ast.OpcodeGoFunction
	// RegisteredFunctionDefinitionVmRun is the vm form of a function that takes and returns
	// only scalars, nil when it runs on the old loop only.
	RegisteredFunctionDefinitionVmRun ast.ExtensionVmFunction
}
