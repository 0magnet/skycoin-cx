package typechecker

import (
	"bytes"
	"regexp"

	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-tools-declarationextractor"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// Parse Function Headers
// - takes in funcs from cx/cmd/declaration_extractor
// - adds func headers to AST
func FuncHeadersParse(compileState *astbuild.CxCompileState, files []*packageloader.File, funcs []declarationextractor.FuncDeclaration) error {
	prgrm := compileState.CxCompileStateAst

	for _, fun := range funcs {

		// Get Package
		pkgNameGid := compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(fun.PackageName))
		pkg, err := compileState.CxCompileStateAst.PackageGet(pkgNameGid)

		// If package not in AST
		if err != nil || pkg == nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now a constructor call, site S1505.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now an arena insert, site S1506.
			pkgIdx := compileState.CxCompileStateAst.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
			// Now an arena getter, site S1507.
			newPkg, err := compileState.CxCompileStateAst.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg
		}

		compileState.CxCompileStateAst.SelectPackage(pkgNameGid)

		source, err := SourceBytesGet(files, fun.FileName)
		if err != nil {
			return err
		}

		funcDeclarationLine := source[fun.StartOffset : fun.StartOffset+fun.SizeBytes]

		reFuncMethod := regexp.MustCompile(`func\s*\(\s*(.+)\s*\)\s*\S+\s*\(([\s\w,]*)\)(?:\s*\(([\s\w,]*)\))*`)
		funcMethod := reFuncMethod.FindSubmatch(funcDeclarationLine)

		if funcMethod != nil {
			receiverArg, err := ParameterDeclarationParse(compileState, funcMethod[1], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
			if err != nil {
				return err
			}

			// OBJMODEL: state.CXArgumentMng (manager storage) or []CXArgumentGid, phase 4 #326.
			// Now a slice of objects, site S1508.
			fnIdx := astbuild.FunctionHeader(compileState, ast.CXNameText(fun.FuncName), []*ast.CXArgument{receiverArg}, true, 0, 0)

			var inputs []*ast.CXArgument
			var outputs []*ast.CXArgument

			if funcMethod[2] != nil && len(funcMethod[2]) != 0 {
				inputs, err = FuncParametersParse(compileState, funcMethod[2], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			if funcMethod[3] != nil && len(funcMethod[3]) != 0 {
				outputs, err = FuncParametersParse(compileState, funcMethod[3], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			PreFunctionDeclaration(compileState, fnIdx, inputs, outputs)

		} else {

			reFuncRegular := regexp.MustCompile(`func\s*\S+\s*\(([\s\w,]*)\)(?:\s*\(([\s\w,]*)\))*`)
			funcRegular := reFuncRegular.FindSubmatch(funcDeclarationLine)

			fnIdx := astbuild.FunctionHeader(compileState, ast.CXNameText(fun.FuncName), nil, false, 0, 0)

			var inputs []*ast.CXArgument
			var outputs []*ast.CXArgument

			if funcRegular[1] != nil && len(funcRegular[1]) != 0 {
				inputs, err = FuncParametersParse(compileState, funcRegular[1], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			if funcRegular[2] != nil && len(funcRegular[2]) != 0 {
				outputs, err = FuncParametersParse(compileState, funcRegular[2], pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(fun.FileName)), fun.LineSourceIndex)
				if err != nil {
					return err
				}
			}

			PreFunctionDeclaration(compileState, fnIdx, inputs, outputs)
		}

	}
	return nil
}

func FuncParametersParse(compileState *astbuild.CxCompileState, paramBytes []byte, pkg *ast.CXPackage, fileName ast.SourceFileGid, lineno int) ([]*ast.CXArgument, error) {
	var parameterList []*ast.CXArgument

	tokens := bytes.Split(paramBytes, []byte(","))
	for _, token := range tokens {
		parameter, err := ParameterDeclarationParse(compileState, token, pkg, fileName, lineno)
		if err != nil {
			return nil, err
		}
		parameterList = append(parameterList, parameter)
	}

	return parameterList, nil
}

func PreFunctionDeclaration(compileState *astbuild.CxCompileState, fnIdx ast.CXFunctionGid, inputs []*ast.CXArgument, outputs []*ast.CXArgument) {
	fn := compileState.CxCompileStateAst.CxIrState.CXFunctionMng.CXFunctionReadFof(fnIdx)
	// adding inputs, outputs
	for _, inp := range inputs {
		fn.InputAdd(compileState.CxCompileStateAst, inp)
	}
	for _, out := range outputs {
		fn.OutputAdd(compileState.CxCompileStateAst, out)
	}
}
