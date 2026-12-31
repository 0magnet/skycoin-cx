package astbuild

import (
	"strconv"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// LiteralElementsFlatten flattens elems of a literal of type typ into the
// expressions the literal actions take, building every elided element.
func LiteralElementsFlatten(compileState *CxCompileState, typ LiteralType, elems []LiteralElement) []ast.CXExpression {
	var literalExpressions []ast.CXExpression
	for _, elem := range elems {
		exprs := elem.Expressions
		if elem.Elided {
			exprs = literalElementElidedBuild(compileState, LiteralType{Lengths: typ.Lengths[1:], Slice: typ.Slice, TypeCode: typ.TypeCode, StructName: typ.StructName, StructPackage: typ.StructPackage}, elem)
			if exprs == nil {
				// The element is a compile error, already recorded.
				continue
			}
		}
		// Only a slice or struct array literal reads the position, from the
		// line it adds.
		sliceColumn := 0
		if typ.Slice || typ.StructName != "" {
			sliceColumn = elem.Column
		}
		literalExpressions = append(literalExpressions, SliceLiteralElement(compileState, exprs, elem.Line, sliceColumn)...)
	}
	return literalExpressions
}

// literalElementElidedBuild builds the elided element elem as a literal of type typ,
// so `[][]i32{{1}}` is `[][]i32{[]i32{1}}` and `[]P{{x: 1}}` is `[]P{P{x: 1}}`.
func literalElementElidedBuild(compileState *CxCompileState, typ LiteralType, elem LiteralElement) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if len(typ.Lengths) == 0 {
		if typ.StructName == "" {
			prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeLiteralElementType, compileState.CxCompileStateFile, elem.Line, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, typ.TypeCode.TypeName())})
			return nil
		}
		if !elem.Keyed {
			prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeStructLiteralFieldNames, compileState.CxCompileStateFile, elem.Line, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, typ.StructName)})
			return nil
		}
		if typ.StructPackage != "" {
			return PrimaryStructLiteralExternal(compileState, typ.StructPackage, typ.StructName, elem.Line, 0, elem.Fields)
		}
		return PrimaryStructLiteral(compileState, typ.StructName, elem.Line, 0, elem.Fields)
	}
	if elem.Keyed && len(elem.Fields) > 0 {
		prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeLiteralElementType, compileState.CxCompileStateFile, elem.Line, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, literalTypeName(typ))})
		return nil
	}
	inner := LiteralElementsFlatten(compileState, typ, elem.Elements)
	if typ.Slice {
		return LiteralSlice(compileState, typ, inner)
	}
	if typ.StructName != "" {
		return ArrayLiteralStructExpression(compileState, typ.Lengths, typ.StructName, elem.Line, 0, inner)
	}
	return ArrayLiteralExpression(compileState, typ.Lengths, typ.TypeCode, elem.Line, 0, inner)
}

// LiteralSlice builds a slice literal of type typ from flattened elements,
// adding one slice dimension for each length past the first.
func LiteralSlice(compileState *CxCompileState, typ LiteralType, exprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	var sliceExpressions []ast.CXExpression
	if typ.StructName != "" {
		sliceExpressions = SliceLiteralStructExpression(compileState, typ.StructPackage, typ.StructName, typ.Line, typ.Column, exprs)
		if literalValueInvalid(prgrm, sliceExpressions) {
			// The struct does not exist, and its error is recorded.
			return sliceExpressions
		}
	} else {
		sliceExpressions = SliceLiteralExpression(compileState, typ.TypeCode, exprs)
	}
	if len(sliceExpressions) == 0 {
		return nil
	}
	for range typ.Lengths[1:] {
		sliceExpressions = LiteralSliceNest(compileState, sliceExpressions)
	}
	return sliceExpressions
}

// literalTypeName is the name of typ as written in CX, such as [2][]i32.
func literalTypeName(typ LiteralType) valuetypes.CXTypeName {
	typeName := valuetypes.CXTypeName(typ.StructName)
	if typ.StructPackage != "" {
		typeName = valuetypes.CXTypeName(typ.StructPackage) + "." + typeName
	}
	if typeName == "" {
		typeName = typ.TypeCode.TypeName()
	}
	var prefix valuetypes.CXTypeName
	for _, elementCount := range typ.Lengths {
		if typ.Slice {
			prefix += "[]"
		} else {
			prefix += "[" + valuetypes.CXTypeName(strconv.FormatUint(uint64(elementCount), 10)) + "]"
		}
	}
	return prefix + typeName
}

// LiteralSliceNest makes the slice literal exprs one dimension deeper, so
// `[]` before `[]i32{[]i32{1}}` gives a [][]i32.
func LiteralSliceNest(compileState *CxCompileState, exprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	lastExpression, err := prgrm.CXAtomicOpFromExpressionsGet(exprs, len(exprs)-1)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	for _, expr := range exprs {
		if expr.Type == ast.CXOperationTypeLine {
			continue
		}
		// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorFind(gid), phase 5 #342.
		// Now an arena getter, site S1486.
		expression, err := prgrm.CXAtomicOpGet(expr.Index)
		if err != nil {
			CompileErrorStatementFailureAdd(compileState, err)
			return nil
		}
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureFind(gid), phase 5 #332.
		// Now arena getters, sites S1487 S1488.
		expressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(expression.OutputsGet(prgrm)[0])
		lastExpressionInputTypeSig := prgrm.CXTypeSignatureFromArrayGet(lastExpression.InputsGet(prgrm)[0])
		switch expressionOutputTypeSig.Type {
		case ast.TypeCXArgumentDeprecate:
			// OBJMODEL: state.CXArgumentMng.CXArgumentFind(gid), phase 5 #327.
			// Now an arena getter, site S1489.
			expressionOutputArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(expressionOutputTypeSig.Meta))
			if expressionOutputArg.NameGid == lastExpressionInputTypeSig.NameGid {
				expressionOutputArg.Lengths = append(expressionOutputArg.Lengths, 0)
				expressionOutputArg.DeclarationSpecifiers = append(expressionOutputArg.DeclarationSpecifiers, opcodetable.DeclarationSlice)
			}
		case ast.TypeSliceAtomic, ast.TypePointerSliceAtomic:
			if expressionOutputTypeSig.NameGid == lastExpressionInputTypeSig.NameGid {
				// OBJMODEL: state.CXTypeSignatureArrayMng.CXTypeSignatureArrayFind(gid), phase 5 #317.
				// Now an arena getter, sites S1490 S1491.
				sliceDetails := prgrm.CXTypeSignatureArrayFromArrayGet(expressionOutputTypeSig.Meta)
				sliceDetails.Lengths = append(sliceDetails.Lengths, 0)
			}
		}
	}
	// The value the literal gives, read by := and calls, gets the dimension too.
	if outputs := lastExpression.OutputsGet(prgrm); len(outputs) > 0 {
		if sig := prgrm.CXTypeSignatureFromArrayGet(outputs[0]); sig.Type == ast.TypeCXArgumentDeprecate {
			out := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(sig.Meta))
			out.Lengths = append(out.Lengths, 0)
			out.DeclarationSpecifiers = append(out.DeclarationSpecifiers, opcodetable.DeclarationSlice)
		} else if sig.Type == ast.TypeSliceAtomic || sig.Type == ast.TypePointerSliceAtomic {
			details := prgrm.CXTypeSignatureArrayFromArrayGet(sig.Meta)
			details.Lengths = append(details.Lengths, 0)
		}
	}
	exprs[len(exprs)-1].ExpressionType = ast.CXExpressionTypeArrayLiteral
	return exprs
}

// literalValueInvalid reports whether the value exprs is the invalid value
// of structLiteralInvalid.
func literalValueInvalid(prgrm *ast.CXProgram, exprs []ast.CXExpression) bool {
	if len(exprs) == 0 || exprs[len(exprs)-1].Type == ast.CXOperationTypeLine {
		return false
	}
	outputs := prgrm.CXAtomicOps[exprs[len(exprs)-1].Index].OutputsGet(prgrm)
	return len(outputs) == 1 && typeSignatureInvalid(prgrm, prgrm.CXTypeSignatureFromArrayGet(outputs[0]))
}

// LiteralCompound builds a literal of the array or slice type typ, whose
// elements are pointers or have array and slice dimensions mixed, as
// []*T{&t} and [2][]i32{{1}, {2, 3}} do. line and column are where it starts.
func LiteralCompound(compileState *CxCompileState, typ *ast.CXArgument, line int, column int, elems []LiteralElement) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	specs := typ.DeclarationSpecifiers
	slice := specs[len(specs)-1] == opcodetable.DeclarationSlice
	elem := literalTemplateElement(prgrm, typ)
	var exprs []ast.CXExpression
	for _, element := range elems {
		element := element
		elementExpressions := element.Expressions
		if element.Elided {
			if elementExpressions = literalCompoundElided(compileState, elem, element); elementExpressions == nil {
				// The element is a compile error, already recorded.
				continue
			}
		}
		elementColumn := 0
		if slice {
			elementColumn = element.Column
		}
		exprs = append(exprs, SliceLiteralElement(compileState, elementExpressions, element.Line, elementColumn)...)
	}
	if slice {
		return sliceLiteralExpressionOf(compileState, elem.Type, elem.StructType, elem, exprs)
	}
	return arrayLiteralExpressionOf(compileState, typ.Lengths[:1], elem.Type, elem.StructType, elem, line, column, exprs)
}

// literalTemplateLengths returns the lengths of an array literal of
// arraySizes whose elements have the type template, nil for a basic or
// struct element.
func literalTemplateLengths(arraySizes []valuetypes.CxMemoryAddress, template *ast.CXArgument) []valuetypes.CxMemoryAddress {
	if template == nil {
		return arraySizes
	}
	return append(append([]valuetypes.CxMemoryAddress(nil), arraySizes...), template.Lengths...)
}

// literalTemplateElement returns a new argument of the element type of the
// array or slice type typ.
func literalTemplateElement(prgrm *ast.CXProgram, typ *ast.CXArgument) *ast.CXArgument {
	elem := argumentCopy(prgrm, typ)
	elem.DeclarationSpecifiers = elem.DeclarationSpecifiers[:len(elem.DeclarationSpecifiers)-1]
	elem.Lengths = elem.Lengths[1:]
	return elem
}

// literalCompoundElided builds the elided element elem of a literal whose
// elements have the type typ. As Go, {x: 1} for a *T is &T{x: 1}.
func literalCompoundElided(compileState *CxCompileState, typ *ast.CXArgument, elem LiteralElement) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if simple, ok := literalTypeSimple(prgrm, typ); ok {
		return literalElementElidedBuild(compileState, simple, elem)
	}
	specs := typ.DeclarationSpecifiers
	switch last := specs[len(specs)-1]; {
	case last == opcodetable.DeclarationArray || last == opcodetable.DeclarationSlice:
		if !elem.Keyed || len(elem.Fields) == 0 {
			return LiteralCompound(compileState, typ, elem.Line, 0, elem.Elements)
		}
	case last == opcodetable.DeclarationPointer && len(specs) == 2 && specs[0] == opcodetable.DeclarationStruct && literalStructLocal(prgrm, typ.StructType):
		if !elem.Keyed {
			prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeStructLiteralFieldNames, compileState.CxCompileStateFile, elem.Line, ast.CompileErrorOperands{int64(typ.StructType.NameGid)})
			return nil
		}
		return UnaryExpression(compileState, "&", PrimaryStructLiteral(compileState, prgrm.CXProgramNameText(typ.StructType.NameGid), elem.Line, 0, elem.Fields))
	}
	prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeLiteralElementType, compileState.CxCompileStateFile, elem.Line, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, ast.FormattedTypeGet(prgrm, prgrm.CXTypeSignatureFromArrayGet(ast.CXTypeSignatureOfCXArgAlloc(prgrm, typ))))})
	return nil
}

// literalTypeSimple returns typ as a LiteralType when it is a basic or
// struct type of the current package with only array or only slice
// dimensions, the types the literal actions build without a template.
func literalTypeSimple(prgrm *ast.CXProgram, typ *ast.CXArgument) (LiteralType, bool) {
	specs := typ.DeclarationSpecifiers
	if len(specs) == 0 || typ.Type == valuetypes.CxTypeCodePointer {
		return LiteralType{}, false
	}
	simpleType := LiteralType{Lengths: append([]valuetypes.CxMemoryAddress(nil), typ.Lengths...), TypeCode: typ.Type}
	switch specs[0] {
	case opcodetable.DeclarationBasic:
	case opcodetable.DeclarationStruct:
		if !literalStructLocal(prgrm, typ.StructType) {
			return LiteralType{}, false
		}
		simpleType.TypeCode = 0
		simpleType.StructName = prgrm.CXProgramNameText(typ.StructType.NameGid)
	default:
		return LiteralType{}, false
	}
	for i, spec := range specs[1:] {
		if spec != opcodetable.DeclarationArray && spec != opcodetable.DeclarationSlice || i > 0 && spec != specs[1] {
			return LiteralType{}, false
		}
		simpleType.Slice = spec == opcodetable.DeclarationSlice
	}
	return simpleType, true
}

// literalStructLocal reports whether strct is a struct of the current package.
func literalStructLocal(prgrm *ast.CXProgram, strct *ast.CXStruct) bool {
	pkg, err := prgrm.CurrentPackageGet()
	return err == nil && strct != nil && strct.Package == ast.CXPackageIndex(pkg.Index)
}

// literalTypeCompound reports whether typ is a type only LiteralCompound
// builds, one with a pointer or with array and slice dimensions mixed.
func literalTypeCompound(typ *ast.CXArgument) bool {
	for _, spec := range typ.DeclarationSpecifiers {
		if spec == opcodetable.DeclarationPointer {
			return true
		}
	}
	return typ.ArraySliceMixed()
}
