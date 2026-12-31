package astbuild

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// functionReferenceInputsResolve replaces each argument passed where a native
// takes a function reference (ast.ConstCXArgFunc) with an i64 literal holding
// the CXFunctionGid of the function it names, so the opcode reads the
// function without a name lookup at run time (#432). An argument that is not
// a function name is a compile error.
func functionReferenceInputsResolve(compileState *CxCompileState, expression *ast.CXAtomicOperator) {
	prgrm := compileState.CxCompileStateAst
	operator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(expression.Callee)
	if operator == nil || !operator.BuiltIn() || expression.Inputs == nil {
		return
	}
	expected := operator.InputsGet(prgrm)
	received := expression.Inputs.Fields
	for i := 0; i < len(expected) && i < len(received); i++ {
		if !functionReferenceParameter(prgrm, expected[i]) {
			continue
		}
		receivedTypeSig := prgrm.CXTypeSignatureFromArrayGet(received[i])
		function, found := functionReferenceTarget(prgrm, receivedTypeSig)
		if !found && !functionReferenceUnresolved(prgrm, receivedTypeSig) {
			prgrm.CXProgramCompileErrorAddDebug(ast.CompileErrorCodeFunctionReferenceInput, receivedTypeSig.ArgDetails, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, expressionOperatorName(prgrm, operator)), int64(i + 1), ast.CompileErrorOperandIntern(prgrm, valueFormattedType(prgrm, receivedTypeSig))})
			continue
		}
		if !found {
			continue
		}
		var literal [8]byte
		valuetypes.I64Write(literal[:], 0, int64(function))
		received[i] = ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, PrimaryWrite(compileState, valuetypes.CxTypeCodeI64, literal[:], false))
	}
}

// functionReferenceParameter reports a native input declared as a function
// reference.
func functionReferenceParameter(prgrm *ast.CXProgram, typeSigIdx ast.CXTypeSignatureIndex) bool {
	typeSig := prgrm.CXTypeSignatureFromArrayGet(typeSigIdx)
	if typeSig.Type != ast.TypeCXArgumentDeprecate {
		return false
	}
	arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(typeSig.Meta))
	// A function type, as the first input of OpFunctionValueCall, takes a value.
	return arg.Type == valuetypes.CxTypeCodeFunction && !functionTypeDeclared(arg)
}

// functionReferenceUnresolved reports a name that is neither a variable nor a
// function, which lookupSymbol has reported already.
func functionReferenceUnresolved(prgrm *ast.CXProgram, typeSig *ast.CXTypeSignature) bool {
	if typeSig.Type != ast.TypeCXArgumentDeprecate {
		return false
	}
	return prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(typeSig.Meta)).Type == valuetypes.CxTypeCodeIdentifier
}

// functionReferenceTarget returns the function an argument names, the
// argument lookupSymbol typed as a function when it found no variable.
func functionReferenceTarget(prgrm *ast.CXProgram, typeSig *ast.CXTypeSignature) (ast.CXFunctionGid, bool) {
	if typeSig.Type != ast.TypeCXArgumentDeprecate {
		return ast.CXFunctionGidNil, false
	}
	arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(typeSig.Meta))
	if arg.Type != valuetypes.CxTypeCodeFunction || len(arg.Fields) != 0 || len(arg.Indexes) != 0 {
		return ast.CXFunctionGidNil, false
	}
	pkg, err := prgrm.PackageFromArrayGet(arg.Package)
	if err != nil {
		return ast.CXFunctionGidNil, false
	}
	fn, err := pkg.FunctionGet(prgrm, StripNameNumber(prgrm, arg.NameGid))
	if err != nil {
		return ast.CXFunctionGidNil, false
	}
	return prgrm.CXProgramFunctionGid(fn), true
}

// functionValueInputsResolve replaces each input of expression that names a
// function, such as isVowel in f = isVowel, with an i64 literal holding its
// CXFunctionGid, the value of a function type (skycoin-cx#895). It runs
// after TypesCheck, which compares the signature of the function with the
// function type the input goes to.
func functionValueInputsResolve(compileState *CxCompileState, expression *ast.CXAtomicOperator) {
	prgrm := compileState.CxCompileStateAst
	if expression.Inputs == nil {
		return
	}
	received := expression.Inputs.Fields
	for i := range received {
		receivedTypeSig := prgrm.CXTypeSignatureFromArrayGet(received[i])
		if receivedTypeSig.Type != ast.TypeCXArgumentDeprecate || functionTypeDeclared(prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(receivedTypeSig.Meta))) {
			continue
		}
		function, found := functionReferenceTarget(prgrm, receivedTypeSig)
		if !found {
			continue
		}
		var literal [8]byte
		valuetypes.I64Write(literal[:], 0, int64(function))
		// A function value literal, so append and the type checks see the element type.
		functionLiteral := PrimaryWrite(compileState, valuetypes.CxTypeCodeI64, literal[:], false)
		functionLiteral.Type = valuetypes.CxTypeCodeFunction
		functionLiteral.DeclarationSpecifiers = []int{opcodetable.DeclarationFunc}
		received[i] = ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, functionLiteral)
	}
}

// functionTypeDeclared reports a variable, parameter or field declared with
// a function type, as opposed to the name of a function.
func functionTypeDeclared(arg *ast.CXArgument) bool {
	for _, spec := range arg.DeclarationSpecifiers {
		if spec == opcodetable.DeclarationFunc {
			return true
		}
	}
	return false
}
