package fullparsing

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// ParserActionAssignmentExpression is the action of an assignment, shared by
// assignment_expression and the for clauses.
func ParserActionAssignmentExpression(compileState *astbuild.CxCompileState, left []ast.CXExpression, operator astbuild.CXOperatorSymbolText, right []ast.CXExpression) []ast.CXExpression {
	if operator == ":=" {
		left = astbuild.ImportScopedShortDeclaration(compileState, left)
	}
	assignmentExpressions := left

	if right == nil {
		assignmentExpressions = nil
	}
	if right != nil {
		for i := 0; i < len(right); i++ {
			if right[i].Type != ast.CXOperationTypeLine {
				if right[i].TypeArrayLiteral() {
					if operator != "=" && operator != ":=" {
						astbuild.CompileErrorStatementAdd(compileState, "only = and := assign an array or struct literal")
						return nil
					}
					if operator == ":=" {
						for _, from := range right {
							if from.Type == ast.CXOperationTypeLine {
								continue
							}

							// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorFind(gid), phase 5 #342.
							// Now an arena getter, site S1493.
							fromExpression, err := compileState.CxCompileStateAst.CXAtomicOpGet(from.Index)
							if err != nil {
								astbuild.CompileErrorStatementFailureAdd(compileState, err)
								return nil
							}

							// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureFind(gid), phase 5 #332.
							// Now an arena getter, site S1494.
							fromExpressionOutputTypeSig := compileState.CxCompileStateAst.CXTypeSignatureFromArrayGet(fromExpression.OutputsGet(compileState.CxCompileStateAst)[0])
							fromExpressionOutputIdx := fromExpressionOutputTypeSig.Meta
							// OBJMODEL: state.CXArgumentMng.CXArgumentFind(gid), phase 5 #327.
							// Now an arena getter, site S1773.
							compileState.CxCompileStateAst.CXArgGet(ast.CXArgumentIndex(fromExpressionOutputIdx)).PreviouslyDeclared = true
						}
					}
					assignmentExpressions = astbuild.ArrayLiteralAssignment(compileState, left, right)
				} else if right[len(right)-1].TypeStructLiteral() {
					if operator != "=" && operator != ":=" {
						astbuild.CompileErrorStatementAdd(compileState, "only = and := assign an array or struct literal")
						return nil
					}
					if operator == ":=" {
						for _, from := range right {
							if from.Type == ast.CXOperationTypeLine {
								continue
							}

							// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorFind(gid), phase 5 #342.
							// Now an arena getter, site S1495.
							fromExpression, err := compileState.CxCompileStateAst.CXAtomicOpGet(from.Index)
							if err != nil {
								astbuild.CompileErrorStatementFailureAdd(compileState, err)
								return nil
							}

							// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureFind(gid), phase 5 #332.
							// Now an arena getter, site S1496.
							fromExpressionOutputTypeSig := compileState.CxCompileStateAst.CXTypeSignatureFromArrayGet(fromExpression.OutputsGet(compileState.CxCompileStateAst)[0])
							fromExpressionOutputIdx := fromExpressionOutputTypeSig.Meta
							// OBJMODEL: state.CXArgumentMng.CXArgumentFind(gid), phase 5 #327.
							// Now an arena getter, site S1774.
							compileState.CxCompileStateAst.CXArgGet(ast.CXArgumentIndex(fromExpressionOutputIdx)).PreviouslyDeclared = true
						}
					}
					assignmentExpressions = astbuild.StructLiteralAssignment(compileState, left, right)
				} else {
					assignmentExpressions = astbuild.AssignmentStatement(compileState, left, operator, right)
				}

				break
			}
		}
	}
	return assignmentExpressions
}

// ParserActionExpressionStatement is the action of an expression statement,
// shared by expression_statement and the for clauses.
func ParserActionExpressionStatement(compileState *astbuild.CxCompileState, exprs []ast.CXExpression) []ast.CXExpression {
	exprs = astbuild.MethodCallStatement(compileState, exprs)
	var statementExpressions []ast.CXExpression
	// OBJMODEL: state.CXAtomicOperatorMng.CXAtomicOperatorCreate(), phase 4 #341.
	// Now a heap literal, site S1497.
	var lastFirstAtomicOp *ast.CXAtomicOperator = &ast.CXAtomicOperator{}
	var err error

	if len(exprs) > 0 {
		lastFirstAtomicOp, err = compileState.CxCompileStateAst.CXAtomicOpFromExpressionsGet(exprs, len(exprs)-1)
		if err != nil {
			astbuild.CompileErrorStatementFailureAdd(compileState, err)
			return nil
		}
	}
	lastFirstAtomicOpOperator := compileState.CxCompileStateAst.CxIrState.CxIrStateFunctionGetOrNil(lastFirstAtomicOp.Callee)

	if len(exprs) > 0 && lastFirstAtomicOpOperator == nil && !exprs[len(exprs)-1].TypeMethodCall() && !astbuild.ExpressionsDeclareInvalid(compileState.CxCompileStateAst, exprs) {
		outs := lastFirstAtomicOp.OutputsGet(compileState.CxCompileStateAst)

		if len(outs) > 0 {
			// OBJMODEL: state.CXTypeSignatureMng.CXTypeSignatureFind(gid), phase 5 #332.
			// Now an arena getter, site S1499.
			outTypeSig := compileState.CxCompileStateAst.CXTypeSignatureFromArrayGet(outs[0])
			compileState.CxCompileStateAst.CXProgramCompileErrorAddDebug(ast.CompileErrorCodeInvalidExpression, outTypeSig.ArgDetails, ast.CompileErrorOperands{})
		} else {
			compileState.CxCompileStateAst.CXProgramCompileErrorAdd(ast.CompileErrorCodeInvalidExpression, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{})
		}
		statementExpressions = nil
	} else if len(exprs) > 0 && exprs[0].Type != ast.CXOperationTypeLine {
		// test() and assert report the CXOperationTypeLine before them (skycoin-cx#254)
		// OBJMODEL: state.CXExpressionMng.CXExpressionCreate(), phase 4 #346.
		// Also state.CXExpressionMng (manager storage) or []CXExpressionGid, phase 4 #346. Site S1500 S1501.
		statementExpressions = append([]ast.CXExpression{*astbuild.CXLineExpressionCurrentMake(compileState)}, exprs...)
	} else {
		statementExpressions = exprs
	}
	return statementExpressions
}

// ParserActionLoopCondition keeps a literal or variable loop condition as
// it is, which IterationExpressions reads in place (skycoin-cx#21).
func ParserActionLoopCondition(compileState *astbuild.CxCompileState, exprs []ast.CXExpression) []ast.CXExpression {
	if len(exprs) > 0 && exprs[len(exprs)-1].Type != ast.CXOperationTypeLine && !exprs[len(exprs)-1].TypeMethodCall() {
		cxAtomicOp, err := compileState.CxCompileStateAst.CXAtomicOpFromExpressionsGet(exprs, len(exprs)-1)
		if err != nil {
			astbuild.CompileErrorStatementFailureAdd(compileState, err)
			return nil
		}
		if compileState.CxCompileStateAst.CxIrState.CxIrStateFunctionGetOrNil(cxAtomicOp.Callee) == nil {
			return exprs
		}
	}
	return ParserActionExpressionStatement(compileState, exprs)
}

// ParserActionLabeledStatement labels every expression of a statement that
// has no label yet, so a nested goto keeps its target and a nested label stays.
func ParserActionLabeledStatement(compileState *astbuild.CxCompileState, label ast.CXNameText, exprs []ast.CXExpression) []ast.CXExpression {
	labelGid := compileState.CxCompileStateAst.CXProgramNameIntern(label)
	first := -1
	labeled := false
	for i, expr := range exprs {
		if expr.Type == ast.CXOperationTypeLine {
			continue
		}
		if first < 0 {
			first = i
		}
		if compileState.CxCompileStateAst.CXAtomicOps[expr.Index].Label == stringpool.StringGidNil {
			compileState.CxCompileStateAst.CXAtomicOps[expr.Index].Label = labelGid
			labeled = true
		}
	}
	if !labeled && first >= 0 {
		compileState.CxCompileStateAst.CXAtomicOps[exprs[first].Index].Label = labelGid
	}
	return exprs
}

// ParserActionMultipleAssignment is the action of a, b = x, y and a, b := x, y.
// Every value is held in a variable before any target is assigned, as in Go.
func ParserActionMultipleAssignment(compileState *astbuild.CxCompileState, targets [][]ast.CXExpression, operator astbuild.CXOperatorSymbolText, values [][]ast.CXExpression) []ast.CXExpression {
	if operator == ":=" {
		for index := range targets {
			targets[index] = astbuild.ImportScopedShortDeclaration(compileState, targets[index])
		}
	}
	for _, exprs := range append(append([][]ast.CXExpression(nil), targets...), values...) {
		if len(exprs) == 0 {
			return nil
		}
	}
	if len(values) == 1 {
		assignmentExpressions := astbuild.MultipleAssignmentCall(compileState, targets, operator, values[0])
		if operator == ":=" {
			astbuild.ShortDeclarationShare(compileState.CxCompileStateAst, targets, assignmentExpressions)
		}
		return assignmentExpressions
	}
	if len(values) != len(targets) {
		compileState.CxCompileStateAst.CXProgramCompileErrorAdd(ast.CompileErrorCodeAssignmentCount, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{int64(len(targets)), int64(len(values))})
		if operator == ":=" {
			return astbuild.ShortDeclarationTargetsInvalid(compileState, targets)
		}
		return nil
	}

	var assignmentExpressions []ast.CXExpression
	names := make([]stringpool.StringGid, len(values))
	for i, valueExpressions := range values {
		names[i] = astbuild.MultipleValueName(compileState)
		astbuild.SingleValueCheck(compileState, valueExpressions)
		assignmentExpressions = append(assignmentExpressions, ParserActionAssignmentExpression(compileState, astbuild.MultipleValueRead(compileState, names[i]), ":=", valueExpressions)...)
	}
	start := len(assignmentExpressions)
	for i, target := range targets {
		assignmentExpressions = append(assignmentExpressions, ParserActionAssignmentExpression(compileState, target, operator, astbuild.MultipleValueRead(compileState, names[i]))...)
	}
	if operator == ":=" {
		astbuild.ShortDeclarationShare(compileState.CxCompileStateAst, targets, assignmentExpressions[start:])
	}
	return assignmentExpressions
}

// ParserActionDeclareLocals declares the locals of var a, b T and var a, b T =
// x, y, which evaluates every value before it assigns any, as in Go. A spec
// without a type, var a, b = x, y, is a, b := x, y.
func ParserActionDeclareLocals(compileState *astbuild.CxCompileState, names []*ast.CXArgument, spec *ast.CXArgument, values [][]ast.CXExpression, initialized bool) []ast.CXExpression {
	astbuild.ImportScopedLocalsDeclare(compileState, names)
	if spec != nil && (!initialized || len(names) == 1 && len(values) == 1) {
		var declarationExpressions []ast.CXExpression
		for i, localArgument := range names {
			nameSpec := spec
			if i < len(names)-1 {
				nameSpec = astbuild.DeclarationSpecifiersCopy(compileState.CxCompileStateAst, spec)
			}
			var initializer []ast.CXExpression
			if initialized {
				initializer = values[0]
			}
			declarationExpressions = append(declarationExpressions, astbuild.LocalDeclare(compileState, localArgument, nameSpec, initializer, initialized)...)
		}
		return declarationExpressions
	}

	_, line, column := ast.CXArgumentDebugPosition(compileState.CxCompileStateAst, names[0].ArgDetails)
	position := astbuild.TokenPositionPush(compileState, line, column)
	defer astbuild.TokenPositionPop(compileState, position)
	var declarationExpressions []ast.CXExpression
	targets := make([][]ast.CXExpression, len(names))
	for i, localArgument := range names {
		targets[i] = astbuild.PrimaryIdentifier(compileState, compileState.CxCompileStateAst.CXProgramNameText(localArgument.NameGid))
		if spec == nil {
			continue
		}
		nameSpec := spec
		if i < len(names)-1 {
			nameSpec = astbuild.DeclarationSpecifiersCopy(compileState.CxCompileStateAst, spec)
		}
		declarationExpressions = append(declarationExpressions, astbuild.LocalDeclare(compileState, localArgument, nameSpec, nil, false)...)
	}
	if spec != nil {
		if len(targets) == 1 && len(values) == 1 {
			return append(declarationExpressions, ParserActionAssignmentExpression(compileState, targets[0], "=", values[0])...)
		}
		return append(declarationExpressions, ParserActionMultipleAssignment(compileState, targets, "=", values)...)
	}
	if len(targets) == 1 && len(values) == 1 {
		compileState.CxCompileStateAst.CXArgBuilderRelease(names[0])
		return ParserActionAssignmentExpression(compileState, targets[0], ":=", values[0])
	}
	if declarationExpressions = ParserActionMultipleAssignment(compileState, targets, ":=", values); declarationExpressions != nil {
		for _, localArgument := range names {
			compileState.CxCompileStateAst.CXArgBuilderRelease(localArgument)
		}
		return declarationExpressions
	}
	// The names of var a, b = 1 are invalid, so their uses report nothing more
	// than the count, as the global form does.
	for _, localArgument := range names {
		declarationExpressions = append(declarationExpressions, astbuild.LocalDeclare(compileState, localArgument, astbuild.DeclarationSpecifiersBasic(compileState, valuetypes.CxTypeCodeInvalid), nil, false)...)
	}
	return declarationExpressions
}

// ParserActionStructLiteralComma reports T{,}, a struct literal with no
// fields that ends in a comma, which Go does not allow.
func ParserActionStructLiteralComma(compileState *astbuild.CxCompileState, fields []ast.CXExpression, comma bool) {
	if comma && len(fields) == 0 {
		compileState.CxCompileStateAst.CXProgramCompileErrorAddLine(ast.CompileErrorCodeSyntax, compileState.CxCompileStateFile, compileState.CxCompileStateLineSourceIndex, ast.CompileErrorOperands{ast.CompileErrorOperandIntern(compileState.CxCompileStateAst, "unexpected comma, expected name")})
	}
}
