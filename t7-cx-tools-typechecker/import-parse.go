package typechecker

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-syspackages" // thin: only IsBuiltinImport; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-tools-declarationextractor"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

func ImportsParse(compileState *astbuild.CxCompileState, imports []declarationextractor.ImportDeclaration) error {

	// Make and add import packages to AST
	for _, imprt := range imports {
		// ImportDeclare adds the built-in packages under their own name.
		if syspackages.ImportBuiltin(syspackages.PackageImportPathText(imprt.ImportName)) {
			continue
		}

		// Get Package
		pkgNameGid := compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(imprt.ImportName))
		pkg, err := compileState.CxCompileStateAst.PackageGet(pkgNameGid)

		// If package not in AST
		if err != nil || pkg == nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now a constructor call, site S1516.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now an arena insert, site S1517.
			pkgIdx := compileState.CxCompileStateAst.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
			// Now an arena getter, site S1518.
			newPkg, err := compileState.CxCompileStateAst.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg
		}
	}

	// Declare import in the correct packages
	for _, imprt := range imports {

		// Get Package
		pkgNameGid := compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(imprt.PackageName))
		pkg, err := compileState.CxCompileStateAst.PackageGet(pkgNameGid)

		// If package not in AST
		if err != nil || pkg == nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now a constructor call, site S1519.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now an arena insert, site S1520.
			pkgIdx := compileState.CxCompileStateAst.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
			// Now an arena getter, site S1521.
			newPkg, err := compileState.CxCompileStateAst.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg
		}

		compileState.CxCompileStateAst.SelectPackage(pkgNameGid)

		astbuild.ImportDeclare(compileState, syspackages.PackageImportPathText(imprt.ImportName), compileState.CxCompileStateAst.CXProgramSourceFileIntern(ast.CXSourceFilePathText(imprt.FileName)), imprt.LineSourceIndex)

	}

	return nil

}
