package astbuild

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// declarationSpecifierFound determines if an argument has certain declaration specifier.
func declarationSpecifierFound(arg *ast.CXArgument, spec int) bool {
	found := false
	for _, s := range arg.DeclarationSpecifiers {
		if s == spec {
			found = true
		}
	}
	return found
}

// derefOpFound determines if an argument has certain dereference operation
func derefOpFound(arg *ast.CXArgument, spec int) bool {
	found := false
	for _, s := range arg.DereferenceOperations {
		if s == spec {
			found = true
		}
	}
	return found
}

// PrimaryWrite writes those bytes to prgrm.Data and returns a new argument
// for them. The caller takes the argument or releases it. A str
// literal points to itself, storage being the zero value of a variable,
// whose pointer stays nil.
func PrimaryWrite(compileState *CxCompileState, typeCode valuetypes.CxTypeCode, byts []byte, storage bool) *ast.CXArgument {
	prgrm := compileState.CxCompileStateAst
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	_, arg := ast.ArgumentMake(prgrm, stringpool.StringGidNil, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
	arg.TypeSet(typeCode)
	arg.Package = ast.CXPackageIndex(pkg.Index)

	sizeBytes := valuetypes.IntToPtrCast(len(byts))

	arg.SizeBytes = typeCode.CxTypeCodeSizeInBytesReadFof()
	arg.Offset = prgrm.Data.SizeBytes + prgrm.Data.StartsAt

	if arg.Type == valuetypes.CxTypeCodeText {
		arg.SizeBytes = valuetypes.PointerSizeBytes
		if !storage {
			valuetypes.PtrWrite(byts, 0, arg.Offset)
		}
	}

	// A CX program allocates min(HeapSizeInit, HeapSizeMaxBytes) bytes
	// after the stack segment. These bytes are used to allocate the data segment
	// at compile time. If the data segment is bigger than min(HeapSizeInit, HeapSizeMaxBytes),
	// we'll start appending the bytes to prgrm.Memory.
	// After compilation, we calculate how many bytes we need to add to have a heap segment
	// equal to `minHeapSize()` that is allocated after the data segment.
	memorySizeBytes := valuetypes.IntToPtrCast(len(prgrm.Memory))
	if (sizeBytes + prgrm.Data.SizeBytes + prgrm.Data.StartsAt) > memorySizeBytes {
		var i valuetypes.CxMemoryAddress
		// First we need to fill the remaining free bytes in
		// the current `prgrm.Memory` slice.
		for i = valuetypes.CxMemoryAddress(0); i < memorySizeBytes-(prgrm.Data.SizeBytes+prgrm.Data.StartsAt); i++ {
			prgrm.Memory[prgrm.Data.SizeBytes+prgrm.Data.StartsAt+i] = byts[i]
		}
		// Then we append the bytes that didn't fit.
		prgrm.Memory = append(prgrm.Memory, byts[i:]...)
	} else {
		for i, byt := range byts {
			prgrm.Memory[prgrm.Data.SizeBytes+prgrm.Data.StartsAt+valuetypes.IntToPtrCast(i)] = byt
		}
	}
	prgrm.Data.SizeBytes += sizeBytes
	prgrm.Heap.StartsAt = prgrm.Data.SizeBytes + prgrm.Data.StartsAt

	return arg
}

// PrimaryWrite writes those bytes to prgrm.Data and returns a []CXExpression.
func PrimaryExpressionsWrite(compileState *CxCompileState, typeCode valuetypes.CxTypeCode, byts []byte, sliceTyped bool) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	arg := PrimaryWrite(compileState, typeCode, byts, sliceTyped)

	// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
	// Now a constructor call, site S1055.
	expr := ast.AtomicOperatorExpressionMake(prgrm, nil)
	prgrm.CXAtomicOps[expr.Index].Package = ast.CXPackageIndex(pkg.Index)

	typeSigIdx := ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, arg)
	prgrm.CXAtomicOps[expr.Index].OutputAdd(prgrm, typeSigIdx)

	// OBJMODEL: state.CXExpressionMng (manager storage) or []CXExpressionGid, phase 4 #346.
	// Now a slice of objects, site S1057.
	return []ast.CXExpression{*expr}
}

// PrimaryIdentifier creates an identifier expression with an output name of 'ident'.
func PrimaryIdentifier(compileState *CxCompileState, ident ast.CXNameText) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	identGid := prgrm.CXProgramNameIntern(ident)
	if exprs := importScopedIdentifier(compileState, identGid); exprs != nil {
		return exprs
	}
	return primaryIdentifierExpressions(compileState, identGid)
}

// primaryIdentifierExpressions is PrimaryIdentifier for an interned name.
func primaryIdentifierExpressions(compileState *CxCompileState, identGid stringpool.StringGid) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	_, arg := ast.ArgumentMake(prgrm, identGid, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex) // fix: line numbers in errors sometimes report +1 or -1. Issue #195
	arg.TypeSet(valuetypes.CxTypeCodeIdentifier)
	arg.Package = ast.CXPackageIndex(pkg.Index)

	// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
	// Now a constructor call, site S1080.
	expr := ast.AtomicOperatorExpressionMake(prgrm, nil)
	// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorReadFof(gid), phase 5 #342.
	// Now an arena getter, site S1081.
	expression, err := prgrm.CXAtomicOpGet(expr.Index)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	typeSigIdx := ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, arg)
	expression.OutputAdd(prgrm, typeSigIdx)
	expression.Package = ast.CXPackageIndex(pkg.Index)
	// OBJMODEL: state.CXExpressionMng (manager storage) or []CXExpressionGid, phase 4 #346.
	// Now a slice of objects, site S1083.
	return []ast.CXExpression{*expr}
}

// ArgsAllBasicTypes checks if all the input arguments in an expressions are of basic type.
func ArgsAllBasicTypes(compileState *CxCompileState, expr *ast.CXExpression) bool {
	prgrm := compileState.CxCompileStateAst
	// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorReadFof(gid), phase 5 #342.
	// Now an arena getter, site S1084.
	expression, err := prgrm.CXAtomicOpGet(expr.Index)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return false
	}

	for _, inputIdx := range expression.InputsGet(prgrm) {
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1085.
		input := prgrm.CXTypeSignatureFromArrayGet(inputIdx)

		var inpType valuetypes.CxTypeCode

		var inp *ast.CXArgument
		if input.Type == ast.TypeCXArgumentDeprecate {
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1087.
			inp = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(input.Meta))

			inpType = inp.Type
			if inp.Type == valuetypes.CxTypeCodePointer {
				inpType = inp.PointerTargetType
			}
		} else {
			inpType = input.TypeGet(prgrm)
		}

		// TODO: Check why STR is considered as basic type.
		if !inpType.CxTypeCodePrimitiveCheckFof() && inpType != valuetypes.CxTypeCodeText {
			return false
		}
	}
	return true
}

// TokenPosition is a position of the parser, see TokenPositionPush.
type TokenPosition struct {
	TokenPositionLine   int
	TokenPositionColumn int
}

// TokenPositionPush makes line and column, where the rule being reduced
// starts, the column of the records made until TokenPositionPop, as the
// parser may have read the token after the rule already.
func TokenPositionPush(compileState *CxCompileState, line int, column int) TokenPosition {
	list := &compileState.CxCompileStateAst.CxIrState.CompileErrorList
	position := TokenPosition{list.CompileErrorListTokenLine, list.CompileErrorListTokenColumn}
	compileState.CxCompileStateAst.CXProgramCompileErrorTokenSet(compileState.CxCompileStateFile, line, column)
	return position
}

// TokenPositionPop restores the position TokenPositionPush returned.
func TokenPositionPop(compileState *CxCompileState, position TokenPosition) {
	compileState.CxCompileStateAst.CXProgramCompileErrorTokenSet(compileState.CxCompileStateFile, position.TokenPositionLine, position.TokenPositionColumn)
}
