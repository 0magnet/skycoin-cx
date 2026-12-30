package astbuild

import (
	syspackages "github.com/skycoin/skycoin-cx/t0-cx-core-syspackages" // thin: only IsDefaultPackage, SysPrefix; no depth gain
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
	ast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PostfixExpressionArray handles the postfix expression arrays.
//
// Input arguments description:
//
//		prgrm - a CXProgram that contains all the data and arrays of the program.
//		prevExprs - the previous expressions that compose the postfix expression.
//	 postExprs - the array expressions.
func PostfixExpressionArray(compileState *CxCompileState, prevExprs []ast.CXExpression, postExprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	prevExprs = MethodCallValue(compileState, prevExprs)
	if len(prevExprs) == 0 || len(postExprs) == 0 {
		CompileErrorStatementAdd(compileState, "index of an expression without a value")
		return nil
	}
	var elt *ast.CXArgument

	prevExpressionIdx := prevExprs[len(prevExprs)-1].Index
	prevExpressionOperator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(prgrm.CXAtomicOps[prevExpressionIdx].Callee)
	if prevExpressionOperator != nil && len(prevExpressionOperator.OutputsGet(prgrm)) == 0 {
		CompileErrorStatementAdd(compileState, "index of an expression without a value")
		return nil
	}
	prevExprCXLine, _ := prgrm.PreviousCXLineGet(prevExprs, len(prevExprs)-1)

	if prevExpressionOperator != nil && len(prgrm.CXAtomicOps[prevExpressionIdx].OutputsGet(prgrm)) == 0 {
		genName := temporaryVariableNameGenerate(compileState, opcodetable.LocalPrefix)

		// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
		// Now a constructor call, site S1095.
		useExprCXLine := ast.CXLineExpressionMake(prgrm, prevExprCXLine.FileName, prevExprCXLine.LineSourceIndex, prevExprCXLine.LineSourceTextGid)
		// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
		// Now a constructor call, site S1096.
		useExpr := ast.AtomicOperatorExpressionMake(prgrm, nil)
		useExpressionIdx := useExpr.Index
		prgrm.CXAtomicOps[useExpressionIdx].Package = prgrm.CXAtomicOps[prevExpressionIdx].Package

		prevExpressionOperatorOutputs := prevExpressionOperator.OutputsGet(prgrm)
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1097.
		prevExpressionOperatorOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpressionOperatorOutputs[0])
		if prevExpressionOperatorOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1098.
			prevExpressionOperatorOutputArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(prevExpressionOperatorOutputTypeSig.Meta))

			prevExpressionOperatorOutput := prevExpressionOperatorOutputArg
			_, out := ast.ArgumentMake(prgrm, genName, prevExprCXLine.FileName, prevExprCXLine.LineSourceIndex-1)
			out.TypeSet(prevExpressionOperatorOutput.Type)

			out.DeclarationSpecifiers = prevExpressionOperatorOutput.DeclarationSpecifiers
			out.StructType = prevExpressionOperatorOutput.StructType
			out.SizeBytes = prevExpressionOperatorOutput.SizeBytes
			out.Lengths = prevExpressionOperatorOutput.Lengths
			out.PreviouslyDeclared = true
			out.Package = prevExpressionOperatorOutput.Package

			typeSigIdx := ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, out)
			prgrm.CXAtomicOps[prevExpressionIdx].OutputAdd(prgrm, typeSigIdx)

			_, inp := ast.ArgumentMake(prgrm, genName, prevExprCXLine.FileName, prevExprCXLine.LineSourceIndex)
			inp.TypeSet(prevExpressionOperatorOutput.Type)

			inp.DeclarationSpecifiers = prevExpressionOperatorOutput.DeclarationSpecifiers
			inp.StructType = prevExpressionOperatorOutput.StructType
			inp.SizeBytes = prevExpressionOperatorOutput.SizeBytes
			inp.Lengths = prevExpressionOperatorOutput.Lengths
			inp.PreviouslyDeclared = true

			if ast.CXArgumentTypeArrayAtomic(inp) {
				typeSigIdx = ast.CXTypeSignatureOfCXArgDeprecateAlloc(prgrm, inp)
			} else {
				typeSigIdx = ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, inp)
			}
			prgrm.CXAtomicOps[useExpressionIdx].OutputAdd(prgrm, typeSigIdx)
		} else if prevExpressionOperatorOutputTypeSig.Type == ast.TypeSliceAtomic {
			// OBJMODEL: state.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(gid), phase 5 #317.
			// Now an arena getter, site S1103.
			sliceDetails := prgrm.CXTypeSignatureArrayFromArrayGet(prevExpressionOperatorOutputTypeSig.Meta)

			newTypeSigSliceGid := prgrm.CxIrState.CXTypeSignatureArrayMng.CXTypeSignatureArrayAllocateFon()
			newTypeSigSlice := prgrm.CxIrState.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(newTypeSigSliceGid)
			newTypeSigSlice.Meta = sliceDetails.Meta
			newTypeSigSlice.Lengths = sliceDetails.Lengths
			newTypeSigSliceIdx := int(objmodel.GidIndex(int64(newTypeSigSliceGid)))

			argDetailsGid := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugAllocateFon()
			argDetails := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugReadFof(argDetailsGid)
			argDetails.FileName = prevExprCXLine.FileName
			argDetails.FileLine = prevExprCXLine.LineSourceIndex - 1
			argDetails.FileColumn = prgrm.CXProgramCompileErrorColumn(argDetails.FileName, argDetails.FileLine)
			_, newTypeSig := prgrm.CXTypeSignatureAllocateFon()
			newTypeSig.ArgDetails = argDetailsGid
			newTypeSig.NameGid = genName
			newTypeSig.Package = prevExpressionOperatorOutputTypeSig.Package
			newTypeSig.Type = prevExpressionOperatorOutputTypeSig.Type
			newTypeSig.Meta = newTypeSigSliceIdx

			outNewTypeSigIdx := newTypeSig.Index
			prgrm.CXAtomicOps[prevExpressionIdx].OutputAdd(prgrm, outNewTypeSigIdx)

			inpNewTypeSigSliceGid := prgrm.CxIrState.CXTypeSignatureArrayMng.CXTypeSignatureArrayAllocateFon()
			inpNewTypeSigSlice := prgrm.CxIrState.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(inpNewTypeSigSliceGid)
			inpNewTypeSigSlice.Meta = sliceDetails.Meta
			inpNewTypeSigSlice.Lengths = sliceDetails.Lengths
			inpNewTypeSigSliceIdx := int(objmodel.GidIndex(int64(inpNewTypeSigSliceGid)))

			inpArgDetailsGid := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugAllocateFon()
			inpArgDetails := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugReadFof(inpArgDetailsGid)
			inpArgDetails.FileName = prevExprCXLine.FileName
			inpArgDetails.FileLine = prevExprCXLine.LineSourceIndex - 1
			inpArgDetails.FileColumn = prgrm.CXProgramCompileErrorColumn(inpArgDetails.FileName, inpArgDetails.FileLine)
			_, inpNewTypeSig := prgrm.CXTypeSignatureAllocateFon()
			inpNewTypeSig.ArgDetails = inpArgDetailsGid
			inpNewTypeSig.NameGid = genName
			inpNewTypeSig.Package = prevExpressionOperatorOutputTypeSig.Package
			inpNewTypeSig.Type = prevExpressionOperatorOutputTypeSig.Type
			inpNewTypeSig.Meta = inpNewTypeSigSliceIdx
			inpNewTypeSigIdx := inpNewTypeSig.Index
			prgrm.CXAtomicOps[useExpressionIdx].OutputAdd(prgrm, inpNewTypeSigIdx)
		} else {
			CompileErrorStatementAdd(compileState, "type is not known")
			return nil
		}

		prevExprs = append(prevExprs, *useExprCXLine, *useExpr)
	}

	prevExpression, err := prgrm.CXAtomicOpFromExpressionsGet(prevExprs, len(prevExprs)-1)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
	// Now an arena getter, site S1114.
	prevExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpression.OutputsGet(prgrm)[0])

	// nil for a slice output, which has no fields.
	var prevExpressionOutputArg *ast.CXArgument
	if prevExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
		// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
		// Now an arena getter, site S1116.
		prevExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(prevExpressionOutputTypeSig.Meta))

		if len(prevExpressionOutputArg.Fields) > 0 {
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1117.
			elt = prgrm.CXArgFromArrayGet(prevExpressionOutputArg.Fields[len(prevExpressionOutputArg.Fields)-1])
		} else {
			elt = prevExpressionOutputArg
		}

		// elt.IsArray = false
		elt.DereferenceOperations = append(elt.DereferenceOperations, opcodetable.DerefArray)
		elt.DeclarationSpecifiers = append(elt.DeclarationSpecifiers, opcodetable.DeclarationIndexing)

	} else if prevExpressionOutputTypeSig.Type == ast.TypeAtomic || prevExpressionOutputTypeSig.Type == ast.TypePointerAtomic {
		// TODO: implement correct way when it is possible
		// temporarily return back to cx arg deprecate
		_, arg := ast.ArgumentMake(prgrm, prevExpressionOutputTypeSig.NameGid, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex) // fix: line numbers in errors sometimes report +1 or -1. Issue #195
		arg.TypeSet(valuetypes.CxTypeCodeIdentifier)
		arg.NameGid = prevExpressionOutputTypeSig.NameGid
		arg.Package = prevExpressionOutputTypeSig.Package
		arg.PassBy = prevExpressionOutputTypeSig.PassBy

		argIdx := ast.CXArgumentIndex(arg.Index)
		prevExpressionOutputTypeSig.Type = ast.TypeCXArgumentDeprecate
		prevExpressionOutputTypeSig.Meta = int(argIdx)

		// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
		// Now an arena getter, site S1120.
		prevExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(prevExpressionOutputTypeSig.Meta))

		elt = prevExpressionOutputArg
		// elt.IsArray = false
		elt.DereferenceOperations = append(elt.DereferenceOperations, opcodetable.DerefArray)
		elt.DeclarationSpecifiers = append(elt.DeclarationSpecifiers, opcodetable.DeclarationIndexing)
	} else if prevExpressionOutputTypeSig.Type == ast.TypeSliceAtomic {
		prevExpressionOutputTypeSig.Deref = true
	} else {
		CompileErrorStatementAdd(compileState, "type is not known")
		return nil
	}

	postExpressionIdx := postExprs[len(postExprs)-1].Index
	postExpressionOperator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(prgrm.CXAtomicOps[postExpressionIdx].Callee)
	postExpressionOperatorOutputs := postExpressionOperator.OutputsGet(prgrm)

	if prevExpressionOutputArg != nil && len(prevExpressionOutputArg.Fields) > 0 {
		fldIdx := prevExpressionOutputArg.Fields[len(prevExpressionOutputArg.Fields)-1]

		if postExpressionOperator == nil {
			postExpressionOutputIndex := prgrm.CXAtomicOps[postExpressionIdx].OutputsGet(prgrm)[0]
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1756.
			prgrm.CXArgGet(ast.CXArgumentIndex(fldIdx)).Indexes = append(prgrm.CXArgGet(ast.CXArgumentIndex(fldIdx)).Indexes, postExpressionOutputIndex)
		} else {
			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
			// Now an arena getter, site S1124.
			postExpressionOperatorOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(postExpressionOperatorOutputs[0])
			var typeSigIdx ast.CXTypeSignatureIndex
			switch postExpressionOperatorOutputTypeSig.Type {
			case ast.TypeCXArgumentDeprecate:
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1126.
				postExpressionOperatorOutputArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(postExpressionOperatorOutputTypeSig.Meta))
				_, sym := ast.ArgumentMake(prgrm, temporaryVariableNameGenerate(compileState, opcodetable.LocalPrefix), compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
				sym.TypeSet(postExpressionOperatorOutputArg.Type)
				sym.Package = prgrm.CXAtomicOps[postExpressionIdx].Package
				sym.PreviouslyDeclared = true
				typeSigIdx = ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, sym)
			case ast.TypeAtomic, ast.TypePointerAtomic:
				typeSigIdx = postfixIndexTemporaryOfAtomic(compileState, postExpressionIdx, postExpressionOperatorOutputTypeSig)
			default:
				CompileErrorStatementAdd(compileState, "type is not known")
				return nil
			}
			prgrm.CXAtomicOps[postExpressionIdx].OutputAdd(prgrm, typeSigIdx)

			prevExprs = append(postExprs, prevExprs...)

			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1757.
			prgrm.CXArgGet(ast.CXArgumentIndex(fldIdx)).Indexes = append(prgrm.CXArgGet(ast.CXArgumentIndex(fldIdx)).Indexes, typeSigIdx)
		}
	} else {
		if len(prgrm.CXAtomicOps[postExpressionIdx].OutputsGet(prgrm)) < 1 {
			// then it's an expression (e.g. i32.add(0, 0))
			// we create a gensym for it

			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
			// Now an arena getter, site S1129.
			postExpressionOperatorOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(postExpressionOperatorOutputs[0])
			var typeSigIdx ast.CXTypeSignatureIndex
			if postExpressionOperatorOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1130.
				postExpressionOperatorOutputArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(postExpressionOperatorOutputTypeSig.Meta))
				_, idxSym := ast.ArgumentMake(prgrm, temporaryVariableNameGenerate(compileState, opcodetable.LocalPrefix), compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
				idxSym.TypeSet(postExpressionOperatorOutputArg.Type)
				idxSym.SizeBytes = postExpressionOperatorOutputArg.SizeBytes

				idxSym.Package = prgrm.CXAtomicOps[postExpressionIdx].Package
				idxSym.PreviouslyDeclared = true

				typeSigIdx = ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, idxSym)
			} else if postExpressionOperatorOutputTypeSig.Type == ast.TypeAtomic || postExpressionOperatorOutputTypeSig.Type == ast.TypePointerAtomic {
				typeSigIdx = postfixIndexTemporaryOfAtomic(compileState, postExpressionIdx, postExpressionOperatorOutputTypeSig)
			} else {
				CompileErrorStatementAdd(compileState, "type is not known")
				return nil
			}

			prgrm.CXAtomicOps[postExpressionIdx].OutputAdd(prgrm, typeSigIdx)

			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
			// Now an arena getter, site S1139.
			prevExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpression.OutputsGet(prgrm)[0])
			var prevExpressionOutputArg *ast.CXArgument
			if prevExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1141.
				prevExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(prevExpressionOutputTypeSig.Meta))
			} else {
				CompileErrorStatementAdd(compileState, "type is not cx argument deprecate")
				return nil
			}

			prevExpressionOutput := prevExpressionOutputArg
			prevExpressionOutput.Indexes = append(prevExpressionOutput.Indexes, typeSigIdx)

			// we push the index expression
			prevExprs = append(postExprs, prevExprs...)
		} else {
			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
			// Now an arena getter, site S1142.
			prevOutsTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpression.OutputsGet(prgrm)[0])
			if prevOutsTypeSig.Type == ast.TypeCXArgumentDeprecate {
				prevOutsIdx := ast.CXArgumentIndex(prevOutsTypeSig.Meta)

				postOutsIndex := prgrm.CXAtomicOps[postExpressionIdx].OutputsGet(prgrm)[0]
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1758.
				prgrm.CXArgGet(ast.CXArgumentIndex(prevOutsIdx)).Indexes = append(prgrm.CXArgGet(ast.CXArgumentIndex(prevOutsIdx)).Indexes, postOutsIndex)
			} else if prevOutsTypeSig.Type == ast.TypeAtomic || prevOutsTypeSig.Type == ast.TypePointerAtomic {
				CompileErrorStatementAdd(compileState, "type is not cx argument deprecate")
				return nil
			} else if prevOutsTypeSig.Type == ast.TypeSliceAtomic {
				// OBJMODEL: state.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(gid), phase 5 #317.
				// Now an arena getter, site S1143.
				sliceDetails := prgrm.CXTypeSignatureArrayFromArrayGet(prevOutsTypeSig.Meta)

				postOutsIndex := prgrm.CXAtomicOps[postExpressionIdx].OutputsGet(prgrm)[0]
				sliceDetails.Indexes = append(sliceDetails.Indexes, postOutsIndex)
			} else {
				CompileErrorStatementAdd(compileState, "type is not known")
				return nil
			}

		}
	}

	// An index read after a method call keeps the call.
	if postExpressionOperator == nil && len(postExprs) > 1 {
		prevExprs = append(append([]ast.CXExpression{}, postExprs[:len(postExprs)-1]...), prevExprs...)
	}

	return prevExprs
}

// BuiltinFunctionCallExpressionsMakeFon handles native postfix expression function calls.
//
// Input arguments description:
//
//		prgrm - a CXProgram that contains all the data and arrays of the program.
//		typeCode - type code of the native expression.
//	 opStrCode - name of the function to be called that belongs to the native
//					expression.
func BuiltinFunctionCallExpressionsMakeFon(compileState *CxCompileState, typeCode valuetypes.CxTypeCode, opStrCode ast.CXNameText) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	// these will always be native functions
	native, ok := prgrm.CXProgramNativeFind(&ast.NativeNames, prgrm.CXProgramNameIntern(ast.CXNameText(typeCode.TypeName())), stringpool.StringGidNil, prgrm.CXProgramNameIntern(opStrCode))
	var builtinName opcodetable.CXBuiltinName
	if !ok {
		builtinName = opcodetable.CXBuiltinName(typeCode.TypeName()) + "." + opcodetable.CXBuiltinName(opStrCode)
		if !renamedOpcodeRecord(prgrm, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, builtinName) {
			prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeFunctionMissing, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, builtinName)})
		}
	}

	// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
	// Now a constructor call, site S1144.
	exprCXLine := CXLineExpressionCurrentMake(compileState)
	// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
	// Now a constructor call, site S1145.
	var expr *ast.CXExpression
	if ok {
		expr = ast.AtomicOperatorExpressionMake(prgrm, ast.NativeFunctionOf(prgrm, native.NativeNameEntryCode))
	} else {
		// The call of a missing native is typed by a stand in, see invalidFunctionIndex.
		expr = ast.AtomicOperatorExpressionMake(prgrm, nil)
	}
	// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorReadFof(gid), phase 5 #342.
	// Now an arena getter, site S1146.
	expression, err := prgrm.CXAtomicOpGet(expr.Index)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	expression.Package = ast.CXPackageIndex(pkg.Index)
	if !ok {
		expression.Callee = invalidFunctionIndex(compileState, expression.Package, prgrm.CXProgramNameIntern(ast.CXNameText(builtinName)))
	}
	// OBJMODEL: state.CXExpressionMng (manager storage) or []CXExpressionGid, phase 4 #346.
	// Now a slice of objects, site S1147.
	return []ast.CXExpression{*exprCXLine, *expr}
}

// PostfixExpressionEmptyFunCall handles postfix expression empty function calls
// or the function calls that doesn't have any input args.
//
// Input arguments description:
//
//	prgrm - a CXProgram that contains all the data and arrays of the program.
//	prevExprs - the previous expressions that compose the postfix expression.
func PostfixExpressionEmptyFunCall(compileState *CxCompileState, prevExprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if functionCallRepeated(compileState, prevExprs) {
		return prevExprs
	}
	prevExpression, err := prgrm.CXAtomicOpFromExpressionsGet(prevExprs, len(prevExprs)-1)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	prevExpressionOperator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(prevExpression.Callee)

	var firstPrevExpressionIdx int
	for i := 0; i < len(prevExprs); i++ {
		if prevExprs[i].Type == ast.CXOperationTypeAtomicOperator {
			firstPrevExpressionIdx = prevExprs[i].Index
			break
		}
	}

	// nil when there is no output or it is not an argument.
	var prevExpressionOutputArg *ast.CXArgument
	if prevExpression.Outputs != nil {
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1150.
		prevExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpression.OutputsGet(prgrm)[0])
		if prevExpression.Outputs != nil {
			if prevExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1151.
				prevExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(prevExpressionOutputTypeSig.Meta))
			}
		}
	}

	if prevExpressionOutputArg != nil && len(prevExpressionOutputArg.Fields) > 0 {
		// then it's a method call or function in field

	} else if prevExpressionOperator == nil {
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1153.
		prevExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prevExpression.OutputsGet(prgrm)[0])
		if native, ok := prgrm.CXProgramNativeFind(&ast.NativeNames, stringpool.StringGidNil, stringpool.StringGidNil, prevExpressionOutputTypeSig.NameGid); ok && !functionDeclared(prgrm, prevExpressionOutputTypeSig) {
			if pkg, err := prgrm.CurrentPackageGet(); err == nil {
				prgrm.CXAtomicOps[firstPrevExpressionIdx].Package = ast.CXPackageIndex(pkg.Index)
			}
			prgrm.CXAtomicOps[firstPrevExpressionIdx].Outputs = nil
			opIdx := prgrm.NativeFunctionInArrayAdd(ast.NativeFunctionOf(prgrm, native.NativeNameEntryCode))
			prgrm.CXAtomicOps[firstPrevExpressionIdx].Callee = opIdx
		}

		prgrm.CXAtomicOps[firstPrevExpressionIdx].Inputs = nil
	}

	return FunctionCall(compileState, prevExprs, nil)
}

// PostfixExpressionFunCall handles postfix expression function calls.
//
// Input arguments description:
//
//		prgrm - a CXProgram that contains all the data and arrays of the program.
//		prevExprs - the previous expressions that compose the postfix expression.
//	 args - input args list for the function call.
func PostfixExpressionFunCall(compileState *CxCompileState, prevExprs []ast.CXExpression, args [][]ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	// An unresolved callee has already been reported as a compile error.
	if len(prevExprs) == 0 {
		return nil
	}
	if functionCallRepeated(compileState, prevExprs) {
		return prevExprs
	}

	lastPrevExpression, err := prgrm.CXAtomicOpFromExpressionsGet(prevExprs, len(prevExprs)-1)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	lastPrevExpressionOperator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(lastPrevExpression.Callee)

	firstPrevExpressionIdx := prevExprs[0].Index

	var lastPrevExpressionOutputTypeSig *ast.CXTypeSignature

	// nil when there is no output or it is atomic.
	var lastPrevExpressionOutputArg *ast.CXArgument
	if lastPrevExpression.Outputs != nil {
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1157.
		lastPrevExpressionOutputTypeSig = prgrm.CXTypeSignatureFromArrayGet(lastPrevExpression.OutputsGet(prgrm)[0])

		if lastPrevExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1158.
			lastPrevExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(lastPrevExpressionOutputTypeSig.Meta))
		} else if lastPrevExpressionOutputTypeSig.Type == ast.TypeAtomic || lastPrevExpressionOutputTypeSig.Type == ast.TypePointerAtomic {
			// do nothing
		} else {
			CompileErrorStatementAdd(compileState, "type is not known")
			return nil
		}
	}

	if lastPrevExpressionOutputArg != nil && len(lastPrevExpressionOutputArg.Fields) > 0 {
		// then it's a method
		// prevExprs[len(prevExprs) - 1].TypeMethodCall = true

	} else if lastPrevExpressionOperator == nil {
		if native, ok := prgrm.CXProgramNativeFind(&ast.NativeNames, stringpool.StringGidNil, stringpool.StringGidNil, lastPrevExpressionOutputTypeSig.NameGid); ok && !functionDeclared(prgrm, lastPrevExpressionOutputTypeSig) {
			if pkg, err := prgrm.CurrentPackageGet(); err == nil {
				prgrm.CXAtomicOps[firstPrevExpressionIdx].Package = ast.CXPackageIndex(pkg.Index)
			}
			prgrm.CXAtomicOps[firstPrevExpressionIdx].Outputs = nil
			opIdx := prgrm.NativeFunctionInArrayAdd(ast.NativeFunctionOf(prgrm, native.NativeNameEntryCode))
			prgrm.CXAtomicOps[firstPrevExpressionIdx].Callee = opIdx
		}

		prgrm.CXAtomicOps[firstPrevExpressionIdx].Inputs = nil
	}

	return FunctionCall(compileState, prevExprs, args)
}

// PostfixExpressionIncDec handles the incrementing or decrementing of the
// postfix expression.
//
// Input arguments description:
//
//		prgrm - a CXProgram that contains all the data and arrays of the program.
//		prevExprs - the previous expressions that compose the postfix expression.
//	 isInc - true if expression is to be incremented, false if to be decremented.
func PostfixExpressionIncDec(compileState *CxCompileState, prevExprs []ast.CXExpression, increment bool) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
	// Now a constructor call, site S1160.
	exprCXLine := CXLineExpressionCurrentMake(compileState)
	var expr *ast.CXExpression
	if increment {
		// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
		// Now a constructor call, site S1161.
		expr = ast.AtomicOperatorExpressionMake(prgrm, ast.NativeFunctionOf(prgrm, opcodetable.OpAdd))
	} else {
		// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
		// Now a constructor call, site S1162.
		expr = ast.AtomicOperatorExpressionMake(prgrm, ast.NativeFunctionOf(prgrm, opcodetable.OpSub))
	}

	lastPrevExpression, err := prgrm.CXAtomicOpFromExpressionsGet(prevExprs, len(prevExprs)-1)
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}
	if len(lastPrevExpression.OutputsGet(prgrm)) == 0 {
		CompileErrorStatementAdd(compileState, "the operand of ++ or -- is not a variable")
		return nil
	}

	expressionIdx := expr.Index
	prgrm.CXAtomicOps[expressionIdx].Package = ast.CXPackageIndex(pkg.Index)

	typeSigIdx := lastPrevExpression.OutputsGet(prgrm)[0]
	prgrm.CXAtomicOps[expressionIdx].InputAdd(prgrm, ArgumentReadCopy(prgrm, typeSigIdx))

	// incDecOperandAdd adds the 1 once the type of the operand is known.
	prgrm.CXAtomicOps[expressionIdx].OutputAdd(prgrm, typeSigIdx)

	// OBJMODEL: state.CXExpressionMng (manager storage) or []CXExpressionGid, phase 4 #346.
	// Now a slice of objects, site S1164.
	exprs := append([]ast.CXExpression{}, prevExprs[:len(prevExprs)-1]...)
	return append(exprs, *exprCXLine, *expr)
}

// PostfixExpressionField handles the dot notation that can be followed by an identifier.
// Examples are: `foo.bar`, `foo().bar`, `pkg.foo`
//
// Input arguments description:
//
//		prgrm - a CXProgram that contains all the data and arrays of the program.
//		prevExprs - the previous expressions that compose the left expression
//					i.e. 'foo' in the example above.
//	 ident - field name or the identifier after the dot notation.
func PostfixExpressionField(compileState *CxCompileState, prevExprs []ast.CXExpression, ident ast.CXNameText) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	prevExprs = MethodCallValue(compileState, prevExprs)
	if len(prevExprs) == 0 {
		CompileErrorStatementAdd(compileState, "field of an expression without a value")
		return nil
	}
	lastExpr := prevExprs[len(prevExprs)-1]

	lastExpressionIdx := lastExpr.Index
	lastExpressionOperator := prgrm.CxIrState.CxIrStateFunctionGetOrNil(prgrm.CXAtomicOps[lastExpressionIdx].Callee)

	lastExprCXLine, _ := prgrm.PreviousCXLineGet(prevExprs, len(prevExprs)-1)

	// Then it's a function call, e.g. foo().fld
	// and we need to create some auxiliary variables to hold the result from
	// the function call
	if lastExpressionOperator != nil {
		lastExpressionOperatorOutputs := lastExpressionOperator.OutputsGet(prgrm)
		if len(lastExpressionOperatorOutputs) == 0 {
			prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeFunctionResultMissing, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{int64(lastExpressionOperator.NameGid)})
			return prevExprs
		}
		// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
		// Now an arena getter, site S1166.
		lastExpressionOperatorOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(lastExpressionOperatorOutputs[0])

		symName := temporaryVariableNameGenerate(compileState, opcodetable.LocalPrefix)
		if sigType := lastExpressionOperatorOutputTypeSig.Type; sigType == ast.TypeCXArgumentDeprecate || sigType == ast.TypeStruct || sigType == ast.TypePointerStruct {
			opOut := postfixCallResultArgument(prgrm, lastExpressionOperatorOutputTypeSig)

			// we associate the result of the function call to the aux variable
			_, out := ast.ArgumentMake(prgrm, symName, lastExprCXLine.FileName, lastExprCXLine.LineSourceIndex)
			out.TypeSet(opOut.Type)
			out.DeclarationSpecifiers = opOut.DeclarationSpecifiers
			out.StructType = opOut.StructType
			out.SizeBytes = opOut.SizeBytes
			// out.IsArray = opOut.IsArray
			// out.IsReference = opOut.IsReference
			out.Lengths = opOut.Lengths
			out.Package = prgrm.CXAtomicOps[lastExpressionIdx].Package
			out.PreviouslyDeclared = true

			typeSigIdx := ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, out)
			prgrm.CXAtomicOps[lastExpressionIdx].OutputAdd(prgrm, typeSigIdx)

			// we need to create an expression to hold all the modifications
			// that will take place after this if statement
			_, inp := ast.ArgumentMake(prgrm, symName, lastExprCXLine.FileName, lastExprCXLine.LineSourceIndex)
			inp.TypeSet(opOut.Type)
			inp.DeclarationSpecifiers = opOut.DeclarationSpecifiers
			inp.StructType = opOut.StructType
			inp.SizeBytes = opOut.SizeBytes
			inp.Package = prgrm.CXAtomicOps[lastExpressionIdx].Package

			// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
			// Now a constructor call, site S1171.
			exprCXLine := ast.CXLineExpressionMake(prgrm, lastExprCXLine.FileName, lastExprCXLine.LineSourceIndex, lastExprCXLine.LineSourceTextGid)
			// OBJMODEL: state.CXExpressionMng.CXExpressionAllocateFon(), phase 4 #346.
			// Now a constructor call, site S1172.
			expr := ast.AtomicOperatorExpressionMake(prgrm, nil)

			// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorReadFof(gid), phase 5 #342.
			// Now an arena getter, site S1173.
			expression, err := prgrm.CXAtomicOpGet(expr.Index)
			if err != nil {
				CompileErrorStatementFailureAdd(compileState, err)
				return nil
			}

			expression.Package = prgrm.CXAtomicOps[lastExpressionIdx].Package
			// A named signature keeps the fields and method calls of f().x on inp.
			typeSigIdx = ast.CXTypeSignatureOfCXArgDeprecateAlloc(prgrm, inp)
			expression.OutputAdd(prgrm, typeSigIdx)
			prevExprs = append(prevExprs, *exprCXLine, *expr)

			lastExpr = prevExprs[len(prevExprs)-1]

			lastExpressionIdx = lastExpr.Index
		} else {
			CompileErrorStatementAdd(compileState, "type is not cx argument deprecate")
			return nil
		}

	}

	// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
	// Now an arena getter, site S1187.
	leftExprOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].OutputsGet(prgrm)[0])

	// then left is a first (e.g first.rest) and right is a rest
	// let's check if left is a package
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return nil
	}

	identGid := prgrm.CXProgramNameIntern(ident)
	if imp, err := pkg.ImportGet(prgrm, leftExprOutputTypeSig.NameGid); err == nil {
		// the external property will be propagated to the following arguments
		// this way we avoid considering these arguments as module names

		if syspackages.PackageDefault(syspackages.PackageName(prgrm.CXProgramNameText(leftExprOutputTypeSig.NameGid))) {
			if constantName, ok := prgrm.CXProgramNativeFind(&compileState.CxCompileStateConstants.CompilerConstantTableNames, leftExprOutputTypeSig.NameGid, stringpool.StringGidNil, identGid); ok {
				constant := compileState.CxCompileStateConstants.CompilerConstantTableByCode[constantName.NativeNameEntryCode]
				valArg := PrimaryWrite(compileState, constant.CompilerConstantTypeCode, constant.CompilerConstantBytes, false)

				// TODO: to be removed and implemented with correct process to change the index
				// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
				// Now an arena getter, site S1188.
				lastExpressionOutputFieldTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].Outputs.Fields[0])
				if lastExpressionOutputFieldTypeSig.Type == ast.TypeCXArgumentDeprecate {
					lastExpressionOutputFieldTypeSig.Meta = valArg.Index
					lastExpressionOutputFieldTypeSig.NameGid = valArg.NameGid
					lastExpressionOutputFieldTypeSig.Offset = valArg.Offset
				} else if lastExpressionOutputFieldTypeSig.Type == ast.TypeAtomic {
					// TODO: Review if this is the correct one
					typeSigIdx := ast.CXTypeSignatureOfCXArgAlloc(prgrm, valArg)
					// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
					// Now an arena getter, site S1778.
					prgrm.CXTypeSignatureFromArrayGet(typeSigIdx).Offset = valArg.Offset
					prgrm.CXArgUnlessNamedRelease(valArg, typeSigIdx)

					prgrm.CXAtomicOps[lastExpressionIdx].Outputs.Fields[0] = typeSigIdx
				} else if lastExpressionOutputFieldTypeSig.Type == ast.TypePointerAtomic {
					// TODO: Review if this is the correct one
					typeSigIdx := ast.CXTypeSignatureOfCXArgAlloc(prgrm, valArg)
					// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
					// Now an arena getter, site S1779.
					prgrm.CXTypeSignatureFromArrayGet(typeSigIdx).Offset = valArg.Offset
					prgrm.CXArgUnlessNamedRelease(valArg, typeSigIdx)

					prgrm.CXAtomicOps[lastExpressionIdx].Outputs.Fields[0] = typeSigIdx
				} else {
					CompileErrorStatementAdd(compileState, "type is not known")
					return nil
				}

				return prevExprs
			} else if native, ok := prgrm.CXProgramNativeFind(&ast.NativeNames, leftExprOutputTypeSig.NameGid, stringpool.StringGidNil, identGid); ok {
				// then it's a native
				// TODO: we'd be referring to the function itself, not a function call
				// (functions as first-class objects)
				leftExprOutputTypeSigName := prgrm.CXProgramNameIntern(ast.CXNameText(native.NativeNameEntryText))
				leftExprOutputTypeSig.NameGid = leftExprOutputTypeSigName
				if leftExprOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
					leftExprIdx := leftExprOutputTypeSig.Meta
					// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
					// Now an arena getter, site S1759.
					prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).NameGid = leftExprOutputTypeSigName
				}

				return prevExprs
			}
		}

		leftExprOutputTypeSig.Package = ast.CXPackageIndex(imp.Index)
		if leftExprOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
			leftExprIdx := leftExprOutputTypeSig.Meta
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1760.
			prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).Package = ast.CXPackageIndex(imp.Index)
		}

		if glbl, err := imp.GlobalGet(prgrm, identGid); err == nil {
			// then it's a global
			// prevExprs[len(prevExprs)-1].ProgramOutput[0] = glbl
			if glbl.Type == ast.TypeCXArgumentDeprecate {
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1191.
				glblArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(glbl.Meta))

				// then it's a global
				// prevExprs[len(prevExprs)-1].ProgramOutput[0] = glbl
				// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
				// Now an arena getter, site S1192.
				lastExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].OutputsGet(prgrm)[0])

				var lastExpressionOutputArg *ast.CXArgument
				if lastExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
					// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
					// Now an arena getter, site S1194.
					lastExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(lastExpressionOutputTypeSig.Meta))
					lastExpressionOutputArg.NameGid = glblArg.NameGid
					lastExpressionOutputTypeSig.NameGid = glblArg.NameGid

					lastExpressionOutputArg.Type = glblArg.Type
					lastExpressionOutputArg.StructType = glblArg.StructType
					lastExpressionOutputArg.SizeBytes = glblArg.SizeBytes
					lastExpressionOutputArg.PointerTargetType = glblArg.PointerTargetType
					lastExpressionOutputArg.Package = glblArg.Package
				} else if lastExpressionOutputTypeSig.Type == ast.TypeAtomic || lastExpressionOutputTypeSig.Type == ast.TypePointerAtomic {
					lastExpressionOutputTypeSig.NameGid = glbl.NameGid
					lastExpressionOutputTypeSig.Type = glbl.Type
					lastExpressionOutputTypeSig.Meta = glbl.Meta
					lastExpressionOutputTypeSig.Offset = glbl.Offset
				} else {
					CompileErrorStatementAdd(compileState, "type is not known")
					return nil
				}

			} else if glbl.Type == ast.TypeAtomic || glbl.Type == ast.TypePointerAtomic {
				// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
				// Now an arena getter, site S1195.
				lastExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].OutputsGet(prgrm)[0])
				lastExpressionOutputTypeSig.NameGid = glbl.NameGid
				lastExpressionOutputTypeSig.Type = glbl.Type
				lastExpressionOutputTypeSig.Meta = glbl.Meta
				lastExpressionOutputTypeSig.Offset = glbl.Offset
			} else if lastExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].OutputsGet(prgrm)[0]); lastExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				// An array or slice global, pkg.A[i], is found by name like a global of this package.
				lastExpressionOutputArg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(lastExpressionOutputTypeSig.Meta))
				lastExpressionOutputArg.NameGid = glbl.NameGid
				lastExpressionOutputTypeSig.NameGid = glbl.NameGid
				lastExpressionOutputArg.Package = glbl.Package
				lastExpressionOutputTypeSig.Package = glbl.Package
			} else {
				CompileErrorStatementAdd(compileState, "type is not known")
				return nil
			}
		} else if _, found := imp.Functions[identGid]; found {
			// A function of imp, not of its imports (skycoin/cx#9). Like a local
			// function name it is a call only with parentheses (skycoin-cx#48).
			leftExprOutputTypeSig.NameGid = identGid
			if leftExprOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				prgrm.CXArgGet(ast.CXArgumentIndex(leftExprOutputTypeSig.Meta)).NameGid = identGid
			}
		} else if strct, err := prgrm.StructGet(identGid, imp.NameGid); err == nil {
			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureReadFof(gid), phase 5 #332.
			// Now an arena getter, site S1196.
			lastExpressionOutputTypeSig := prgrm.CXTypeSignatureFromArrayGet(prgrm.CXAtomicOps[lastExpressionIdx].OutputsGet(prgrm)[0])
			var lastExpressionOutputArg *ast.CXArgument
			if lastExpressionOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
				// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
				// Now an arena getter, site S1198.
				lastExpressionOutputArg = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(lastExpressionOutputTypeSig.Meta))
			} else {
				CompileErrorStatementAdd(compileState, "type is not cx argument deprecate")
				return nil
			}

			lastExpressionOutputArg.StructType = strct
		} else {
			file, line, column := compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, prgrm.CXProgramCompileErrorColumn(compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
			if details := leftExprOutputTypeSig.ArgDetails; details != ast.CXArgumentDebugGidNil {
				file, line, column = ast.CXArgumentDebugPosition(prgrm, details)
			}
			memberName := prgrm.CXProgramNameText(imp.NameGid) + "." + ident
			// A package whose import failed has no members, and its import is the error.
			if !prgrm.CXProgramImportFailed(imp.NameGid) && !renamedOpcodeRecord(prgrm, file, line, opcodetable.CXBuiltinName(memberName)) {
				prgrm.CXProgramCompileErrorAddPosition(ast.CompileErrorCodePackageIdentifierMissing, file, line, column, ast.CompileErrorOperands{int64(imp.NameGid), ast.CompileErrorOperandIntern(prgrm, ident)})
			}
			return postfixFieldInvalidate(compileState, prevExprs, lastExpressionIdx, memberName)
		}
	} else {
		// then left is not a package name
		if syspackages.PackageDefault(syspackages.PackageName(prgrm.CXProgramNameText(leftExprOutputTypeSig.NameGid))) {
			prgrm.CXProgramCompileErrorAddDebug(ast.CompileErrorCodeBuiltinPackageNotImported, leftExprOutputTypeSig.ArgDetails, ast.CompileErrorOperands{int64(leftExprOutputTypeSig.NameGid), int64(leftExprOutputTypeSig.NameGid)})
			return postfixFieldInvalidate(compileState, prevExprs, lastExpressionIdx, prgrm.CXProgramNameText(leftExprOutputTypeSig.NameGid)+"."+ident)
		}

		// then it's a struct
		_, leftExprField := ast.ArgumentMake(prgrm, identGid, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
		// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
		// Now an arena getter, site S1200.
		leftPkg, err := prgrm.PackageFromArrayGet(leftExprOutputTypeSig.Package)
		if err != nil {
			CompileErrorStatementFailureAdd(compileState, err)
			return nil
		}
		leftExprField.TypeSet(valuetypes.CxTypeCodeIdentifier)
		leftExprField.PackageSet(leftPkg)
		leftExprFieldIdx := ast.CXArgumentIndex(leftExprField.Index)

		var leftExprIdx int
		if leftExprOutputTypeSig.Type == ast.TypeCXArgumentDeprecate {
			leftExprIdx = leftExprOutputTypeSig.Meta

			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1761.
			prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).Fields = append(prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).Fields, leftExprFieldIdx)
		} else if leftExprOutputTypeSig.Type == ast.TypeAtomic || leftExprOutputTypeSig.Type == ast.TypePointerAtomic {
			// TODO: implement correct way when it is possible
			// temporarily return back to cx arg deprecate
			// since the arg will become a struct
			_, arg := ast.ArgumentMake(prgrm, leftExprOutputTypeSig.NameGid, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex) // fix: line numbers in errors sometimes report +1 or -1. Issue #195
			arg.TypeSet(valuetypes.CxTypeCodeIdentifier)
			arg.NameGid = leftExprOutputTypeSig.NameGid
			arg.Package = leftExprOutputTypeSig.Package
			arg.PassBy = leftExprOutputTypeSig.PassBy

			argIdx := ast.CXArgumentIndex(arg.Index)
			leftExprOutputTypeSig.Type = ast.TypeCXArgumentDeprecate
			leftExprOutputTypeSig.Meta = int(argIdx)

			leftExprIdx = int(argIdx)
			// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
			// Now an arena getter, site S1762.
			prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).Fields = append(prgrm.CXArgGet(ast.CXArgumentIndex(leftExprIdx)).Fields, leftExprFieldIdx)
		} else if leftExprOutputTypeSig.Type == ast.TypeStruct {
			// OBJMODEL: state.CXTypeSignatureStructMng.CXTypeSignatureStructReadFof(gid), phase 5 #322.
			// Now an arena getter, site S1204.
			structDetails := prgrm.CXTypeSignatureStructFromArrayGet(leftExprOutputTypeSig.Meta)
			structDetails.Fields = append(structDetails.Fields, leftExprFieldIdx)
		} else {
			CompileErrorStatementAdd(compileState, "type is not known")
			return nil
		}
	}

	return prevExprs
}

// renamedOpcodeRecord records the compile error for name at file and line
// when it is a former name of an opcode or of a library function, see
// opcodetable.OpcodeRenameTable and opcodetable.LibraryFunctionRenameTable.
func renamedOpcodeRecord(prgrm *ast.CXProgram, file ast.SourceFileGid, line int, builtinName opcodetable.CXBuiltinName) bool {
	rename, found := opcodetable.OpcodeRenamed(builtinName)
	builtinNameNew, version := rename.BuiltinNameNew, rename.Version
	if !found {
		libraryRename, libraryFound := opcodetable.LibraryFunctionRenamedFindFof(builtinName)
		if !libraryFound {
			return false
		}
		builtinNameNew, version = libraryRename.BuiltinNameNew, libraryRename.Version
	}
	operands := ast.CompileErrorOperands{ast.CompileErrorOperandIntern(prgrm, builtinName), ast.CompileErrorOperandIntern(prgrm, builtinNameNew), version}
	oldPkg, _ := builtinNamePackage(builtinName)
	if pkg, cut := builtinNamePackage(builtinNameNew); cut && pkg != oldPkg && syspackages.PackageDefault(pkg) {
		operands[3] = ast.CompileErrorOperandIntern(prgrm, pkg)
		prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeOpcodeRenamedImport, file, line, operands)
		return true
	}
	prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeOpcodeRenamed, file, line, operands)
	return true
}

// builtinNamePackage returns the part of builtinName before its first dot,
// and true, or all of builtinName and false when it has no dot.
func builtinNamePackage(builtinName opcodetable.CXBuiltinName) (syspackages.PackageName, bool) {
	for index := 0; index < len(builtinName); index++ {
		if builtinName[index] == '.' {
			return syspackages.PackageName(builtinName[:index]), true
		}
	}
	return syspackages.PackageName(builtinName), false
}

// MethodCallValue gives the method call that ends exprs a result variable,
// which MethodCallResolve types, and appends an expression that reads it.
func MethodCallValue(compileState *CxCompileState, exprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if len(exprs) == 0 || !exprs[len(exprs)-1].TypeMethodCall() {
		return exprs
	}
	callOp := &prgrm.CXAtomicOps[exprs[len(exprs)-1].Index]
	if len(callOp.OutputsGet(prgrm)) > 0 {
		return exprs
	}
	return append(exprs, primaryIdentifierExpressions(compileState, methodCallResultAdd(compileState, callOp))...)
}

// methodCallResultAdd adds a result variable to the outputs of a method call
// and returns its name.
func methodCallResultAdd(compileState *CxCompileState, callOp *ast.CXAtomicOperator) stringpool.StringGid {
	prgrm := compileState.CxCompileStateAst
	pkg, err := prgrm.CurrentPackageGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return 0
	}

	resultName := temporaryVariableNameGenerate(compileState, opcodetable.MethodResultPrefix)
	// A local name, so the result is declared even when typed by a signature.
	fn, err := prgrm.CurrentFunctionGet()
	if err != nil {
		CompileErrorStatementFailureAdd(compileState, err)
		return 0
	}
	fn.LocalVariableNameAdd(resultName)
	_, resultArgument := ast.ArgumentMake(prgrm, resultName, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex)
	resultArgument.Type = valuetypes.CxTypeCodeUndefined
	resultArgument.Package = ast.CXPackageIndex(pkg.Index)
	resultArgument.PreviouslyDeclared = true
	callOp.OutputAdd(prgrm, ast.CXTypeSignatureOfCXArgDeprecateAlloc(prgrm, resultArgument))
	return resultName
}

// MethodCallStatement undoes MethodCallValue for a method call whose result
// is not used, so exprs end with the method call again.
func MethodCallStatement(compileState *CxCompileState, exprs []ast.CXExpression) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	if len(exprs) < 2 || !exprs[len(exprs)-2].TypeMethodCall() || exprs[len(exprs)-1].Type == ast.CXOperationTypeLine {
		return exprs
	}
	readOp := &prgrm.CXAtomicOps[exprs[len(exprs)-1].Index]
	callOp := &prgrm.CXAtomicOps[exprs[len(exprs)-2].Index]
	if prgrm.CxIrState.CxIrStateFunctionGetOrNil(readOp.Callee) != nil || len(callOp.OutputsGet(prgrm)) != 1 || len(readOp.OutputsGet(prgrm)) != 1 {
		return exprs
	}
	resultTypeSig := prgrm.CXTypeSignatureFromArrayGet(callOp.OutputsGet(prgrm)[0])
	readTypeSig := prgrm.CXTypeSignatureFromArrayGet(readOp.OutputsGet(prgrm)[0])
	if readTypeSig.NameGid != resultTypeSig.NameGid || readTypeSig.Type != ast.TypeCXArgumentDeprecate {
		return exprs
	}
	read := prgrm.CXArgGet(ast.CXArgumentIndex(readTypeSig.Meta))
	if len(read.Fields) > 0 || len(read.Indexes) > 0 || len(read.DereferenceOperations) > 0 {
		return exprs
	}
	callOp.Outputs = nil
	if fn, err := prgrm.CurrentFunctionGet(); err == nil {
		if err := fn.LocalVariableFromArrayRemove(resultTypeSig.NameGid); err != nil {
			CompileErrorStatementFailureAdd(compileState, err)
			return nil
		}
	}
	return exprs[:len(exprs)-1]
}

// functionCallRepeated records the compile error for a call of a call
// result, as in f() () (skycoin-cx#22).
func functionCallRepeated(compileState *CxCompileState, prevExprs []ast.CXExpression) bool {
	prgrm := compileState.CxCompileStateAst
	if len(prevExprs) == 0 {
		return false
	}
	last := prevExprs[len(prevExprs)-1]
	if last.ExpressionType != ast.CXExpressionTypeFunctionCall && !last.TypeMethodCall() {
		return false
	}
	prgrm.CXProgramCompileErrorAdd(ast.CompileErrorCodeCallResultCall, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{})
	return true
}

// functionDeclared reports whether the package of sig declares a function
// named sig.Name, which then shadows a built-in (skycoin-cx#294).
func functionDeclared(prgrm *ast.CXProgram, sig *ast.CXTypeSignature) bool {
	if sig.Package < 0 {
		return false
	}
	pkg, err := prgrm.PackageFromArrayGet(sig.Package)
	if err != nil {
		return false
	}
	_, found := pkg.Functions[sig.NameGid]
	return found
}

// ArgumentReadCopy returns a copy of a field, index or dereference read with
// its own arguments, so one expression can read and write it as in p.x++.
func ArgumentReadCopy(prgrm *ast.CXProgram, sigIdx ast.CXTypeSignatureIndex) ast.CXTypeSignatureIndex {
	sig := prgrm.CXTypeSignatureFromArrayGet(sigIdx)
	if sig.Type != ast.TypeCXArgumentDeprecate {
		return sigIdx
	}
	arg := prgrm.CXArgGet(ast.CXArgumentIndex(sig.Meta))
	if len(arg.Fields) == 0 && len(arg.Indexes) == 0 && len(arg.DereferenceOperations) == 0 {
		return sigIdx
	}
	return ast.CXTypeSignatureOfCXArgDeprecateAlloc(prgrm, argumentCopy(prgrm, arg))
}

// argumentCopy copies arg with its fields and indexes into new arguments.
func argumentCopy(prgrm *ast.CXProgram, arg *ast.CXArgument) *ast.CXArgument {
	details := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugReadFof(arg.ArgDetails)
	_, argCopy := ast.ArgumentMake(prgrm, arg.NameGid, details.FileName, details.FileLine)
	index, argDetails := argCopy.Index, argCopy.ArgDetails
	*argCopy = *arg
	argCopy.Index, argCopy.ArgDetails = index, argDetails
	argCopy.Lengths = append([]valuetypes.CxMemoryAddress(nil), arg.Lengths...)
	argCopy.DereferenceOperations = append([]int(nil), arg.DereferenceOperations...)
	argCopy.DeclarationSpecifiers = append([]int(nil), arg.DeclarationSpecifiers...)
	argCopy.Indexes = make([]ast.CXTypeSignatureIndex, len(arg.Indexes))
	for i, indexSigIdx := range arg.Indexes {
		indexSig := prgrm.CXTypeSignatureFromArrayGet(indexSigIdx)
		argCopy.Indexes[i] = indexSigIdx
		if indexSig.Type == ast.TypeCXArgumentDeprecate {
			argCopy.Indexes[i] = ast.CXTypeSignatureOfCXArgDeprecateAlloc(prgrm, argumentCopy(prgrm, prgrm.CXArgGet(ast.CXArgumentIndex(indexSig.Meta))))
		}
	}
	argCopy.Fields = make([]ast.CXArgumentIndex, len(arg.Fields))
	for i, fieldIdx := range arg.Fields {
		argCopy.Fields[i] = ast.CXArgumentIndex(argumentCopy(prgrm, prgrm.CXArgGet(fieldIdx)).Index)
	}
	return argCopy
}

// postfixCallResultArgument returns the argument of the result sig of a call
// that f().x reads, made for a struct or *T result that has none.
func postfixCallResultArgument(prgrm *ast.CXProgram, sig *ast.CXTypeSignature) *ast.CXArgument {
	if sig.Type == ast.TypeCXArgumentDeprecate {
		return prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(sig.Meta))
	}
	strct := prgrm.CXTypeSignatureStructFromArrayGet(sig.Meta).StructType
	arg := &ast.CXArgument{Type: valuetypes.CxTypeCodeStruct, StructType: strct, SizeBytes: strct.StructSizeGet(prgrm), DeclarationSpecifiers: []int{opcodetable.DeclarationStruct}}
	if sig.Type == ast.TypePointerStruct {
		arg.Type, arg.PointerTargetType, arg.SizeBytes = valuetypes.CxTypeCodePointer, valuetypes.CxTypeCodeStruct, valuetypes.PointerSizeBytes
		arg.DeclarationSpecifiers = append(arg.DeclarationSpecifiers, opcodetable.DeclarationPointer)
	}
	return arg
}

// postfixFieldInvalidate makes the expression at lastExpressionIdx, a
// pkg.name that does not exist, a call of a stand in for name, see
// invalidFunctionIndex, so its uses report nothing more.
func postfixFieldInvalidate(compileState *CxCompileState, prevExprs []ast.CXExpression, lastExpressionIdx int, memberName ast.CXNameText) []ast.CXExpression {
	prgrm := compileState.CxCompileStateAst
	expression := &prgrm.CXAtomicOps[lastExpressionIdx]
	expression.Outputs = nil
	expression.Inputs = nil
	expression.Callee = invalidFunctionIndex(compileState, expression.Package, prgrm.CXProgramNameIntern(memberName))
	return prevExprs
}

// postfixIndexTemporaryOfAtomic returns a new temporary that holds the atomic
// output of the index expression postExpressionIdx.
func postfixIndexTemporaryOfAtomic(compileState *CxCompileState, postExpressionIdx int, outputTypeSig *ast.CXTypeSignature) ast.CXTypeSignatureIndex {
	prgrm := compileState.CxCompileStateAst
	argDetailsGid := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugAllocateFon()
	argDetails := prgrm.CxIrState.CXArgumentDebugMng.CXArgumentDebugReadFof(argDetailsGid)
	argDetails.FileName = compileState.CxCompileStateFile
	argDetails.FileLine = compileState.CxCompileStateLineSourceIndex
	argDetails.FileColumn = prgrm.CXProgramCompileErrorColumn(argDetails.FileName, argDetails.FileLine)
	_, newTypeSig := prgrm.CXTypeSignatureAllocateFon()
	newTypeSig.ArgDetails = argDetailsGid
	newTypeSig.NameGid = temporaryVariableNameGenerate(compileState, opcodetable.LocalPrefix)
	newTypeSig.Package = prgrm.CXAtomicOps[postExpressionIdx].Package
	newTypeSig.Type = outputTypeSig.Type
	newTypeSig.Meta = outputTypeSig.Meta
	newTypeSig.Offset = outputTypeSig.Offset
	return newTypeSig.Index
}
