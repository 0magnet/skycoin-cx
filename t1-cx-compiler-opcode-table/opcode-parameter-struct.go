package opcodetable

import (
	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
)

// OpcodeParameterStruct is a struct type an opcode takes or returns, with the
// name the parameter has.
type OpcodeParameterStruct struct {
	OpcodeParameterStructPackage syspackages.PackageName
	OpcodeParameterStructType    CXStructName
	OpcodeParameterStructName    CXParameterName
}
