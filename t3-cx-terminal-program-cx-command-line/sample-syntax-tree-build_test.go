package cx

import (
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// samplePackageAdd adds a package without functions to the syntax tree.
func samplePackageAdd(t *testing.T, prgrm *ast.CXProgram, packageName ast.CXNameText) *ast.CXPackage {
	t.Helper()
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now a constructor call and an arena insert, site S1611 S1612.
	pkg := ast.PackageMake(prgrm.CXProgramNameIntern(packageName))
	prgrm.PackageAdd(pkg)
	added, err := prgrm.PackageGet(pkg.NameGid)
	if err != nil {
		t.Fatal(err)
	}
	return added
}

// sampleFunctionAdd adds a function without inputs, outputs and expressions to pkg.
func sampleFunctionAdd(prgrm *ast.CXProgram, pkg *ast.CXPackage, functionName ast.CXNameText) {
	_, fn := ast.FunctionMake(prgrm, prgrm.CXProgramNameIntern(functionName), ast.SourceFileGidNil, -1)
	pkg.FunctionAdd(prgrm, fn)
}

// sampleMainPackageAdd adds the package main with the function TestFunction, which has
// the i32 input inputOne and the i32 output outputOne.
func sampleMainPackageAdd(t *testing.T, prgrm *ast.CXProgram) {
	t.Helper()
	pkg := samplePackageAdd(t, prgrm, "main")
	sampleFunctionAdd(prgrm, pkg, "TestFunction")
	fn := prgrm.CxIrState.CxIrStateCXFunctionFindOrRunEnd(pkg.Functions[prgrm.CXProgramNameIntern("TestFunction")])
	fn.InputAdd(prgrm, sampleI32ArgumentMake(prgrm, pkg, "inputOne"))
	fn.OutputAdd(prgrm, sampleI32ArgumentMake(prgrm, pkg, "outputOne"))
}

func sampleI32ArgumentMake(prgrm *ast.CXProgram, pkg *ast.CXPackage, argumentName ast.CXNameText) *ast.CXArgument {
	_, arg := ast.FieldMake(prgrm, prgrm.CXProgramNameIntern(argumentName), valuetypes.CxTypeCodeI32, ast.SourceFileGidNil, -1)
	arg.TypeSet(valuetypes.CxTypeCodeI32)
	arg.Package = ast.CXPackageIndex(pkg.Index)
	return arg
}

// sampleLiteralInputAdd adds the i32 literal in literalBytes as an input of the
// expression at expressionIndex of fn.
func sampleLiteralInputAdd(t *testing.T, prgrm *ast.CXProgram, pkg *ast.CXPackage, fn *ast.CXFunction, literalBytes []byte, expressionIndex int) {
	t.Helper()
	compileState := astbuild.CxCompileStateMakeFof(prgrm, nil)
	prgrm.CurrentPackage = ast.CXPackageIndex(pkg.Index)
	expr, err := fn.ExpressionByLineGet(prgrm, expressionIndex)
	if err != nil {
		t.Fatal(err)
	}
	literal := astbuild.PrimaryWrite(compileState, valuetypes.CxTypeCodeI32, literalBytes, false)
	operation, _, err := prgrm.OperationGet(expr)
	if err != nil {
		t.Fatal(err)
	}
	literal.Package = ast.CXPackageIndex(pkg.Index)
	// OBJMODEL: state.CXArgumentMng.CXArgumentFind(gid), phase 5 #327.
	// Now an arena getter, site S1583.
	operation.InputAdd(prgrm, ast.CXTypeSignatureOfCXArgBuilderAlloc(prgrm, prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(literal.Index))))
}
