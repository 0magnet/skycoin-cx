package typechecker

import (
	"regexp"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-tools-declarationextractor"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// Parse Globals
// - takes in globals from cx/cmd/declaration_extractor
// - adds globals to AST
func GlobalsParse(compileState *astbuild.CxCompileState, files []*packageloader.File, globals []declarationextractor.GlobalDeclaration) error {
	prgrm := compileState.CxCompileStateAst

	// Range over global declarations and parse
	for _, global := range globals {

		// Get Package
		pkgNameGid := compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(global.PackageName))
		pkg, err := compileState.CxCompileStateAst.PackageGet(pkgNameGid)

		// If package not in AST
		if err != nil || pkg == nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now a constructor call, site S1510.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now an arena insert, site S1511.
			pkgIdx := compileState.CxCompileStateAst.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
			// Now an arena getter, site S1512.
			newPkg, err := compileState.CxCompileStateAst.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg
		}

		compileState.CxCompileStateAst.SelectPackage(pkgNameGid)

		// Read File
		source, err := SourceBytesGet(files, global.FileName)
		if err != nil {
			return err
		}

		// Extract Declaration from file
		reGlobalDeclaration := regexp.MustCompile(`var\s+(\w*)\s+([\*\[\]\w\.]+)(?:\s*\=\s*[\s\S]+\S+){0,1}`)
		globalDeclaration := source[global.StartOffset : global.StartOffset+global.SizeBytes]
		globalTokens := reGlobalDeclaration.FindSubmatch(globalDeclaration)

		// add Global as CX Argument to CX Package
		_, globalArg := ast.ArgumentMake(prgrm, prgrm.CXProgramNameIntern(ast.CXNameText(global.GlobalVariableName)), prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(global.FileName)), global.LineSourceIndex)
		globalArg.Offset = valuetypes.InvalidPointer
		globalArg.Package = ast.CXPackageIndex(pkg.Index)
		globalArgIdx := ast.CXArgumentIndex(globalArg.Index)

		pkg.GlobalAdd(compileState.CxCompileStateAst, globalArgIdx)

		var declarationSpecifier *ast.CXArgument

		declarationSpecifier, err = DeclarationSpecifierParse(compileState, globalTokens[2], prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(global.FileName)), global.LineSourceIndex, declarationSpecifier)
		if err != nil {
			return err
		}

		// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
		// Now an arena getter, site S1515.
		astbuild.GlobalInPackageDeclare(compileState, nil, compileState.CxCompileStateAst.CXArgFromArrayGet(globalArgIdx), declarationSpecifier, nil, false)

	}
	return nil
}
