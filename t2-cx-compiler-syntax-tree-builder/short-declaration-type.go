package astbuild

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// shortDeclarationType is the type of the value of x := v.
type shortDeclarationType struct {
	typeCode, pointerTargetType valuetypes.CxTypeCode
	sizeBytes                   valuetypes.CxMemoryAddress
	specs                       []int
	lengths                     []valuetypes.CxMemoryAddress
	structType                  *ast.CXStruct
	// functionInputs and functionOutputs are the signature of a function
	// type, or of the elements of a slice or array of one (skycoin-cx#895).
	functionInputs, functionOutputs []ast.CXArgumentIndex
}

// shortDeclarationTypeOf returns the type of arg.
func shortDeclarationTypeOf(arg *ast.CXArgument) shortDeclarationType {
	return shortDeclarationType{
		typeCode:          arg.Type,
		pointerTargetType: arg.PointerTargetType,
		sizeBytes:         arg.SizeBytes,
		specs:             arg.DeclarationSpecifiers,
		lengths:           arg.Lengths,
		structType:        arg.StructType,
		functionInputs:    arg.Inputs,
		functionOutputs:   arg.Outputs,
	}
}
