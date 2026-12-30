package typechecker

import (
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-tools-declarationextractor"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
)

// Parse Structs
// - takes in structs from cx/cmd/declaration_extractor
// - adds structs to AST
func StructsParse(compileState *astbuild.CxCompileState, files []*packageloader.File, structs []declarationextractor.StructDeclaration) error {
	prgrm := compileState.CxCompileStateAst

	// Get Package
	for _, strct := range structs {

		pkgNameGid := compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(strct.PackageName))
		pkg, err := compileState.CxCompileStateAst.PackageGet(pkgNameGid)

		// If package is not found
		if err != nil {

			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now a constructor call, site S1522.
			newPkg := ast.PackageMake(pkgNameGid)
			// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
			// Now an arena insert, site S1523.
			pkgIdx := compileState.CxCompileStateAst.PackageAdd(newPkg)
			// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
			// Now an arena getter, site S1524.
			newPkg, err = compileState.CxCompileStateAst.PackageFromArrayGet(pkgIdx)

			if err != nil {
				return err
			}

			pkg = newPkg

		}

		// Select Package to Add to AST
		compileState.CxCompileStateAst.SelectPackage(pkgNameGid)

		// OBJMODEL: state.CXStructMng.CXStructAllocateFon(), phase 4 #336.
		// Now a constructor call, site S1525.
		structCX := ast.StructMake(compileState.CxCompileStateAst.CXProgramNameIntern(ast.CXNameText(strct.StructName)))
		structCX.Package = ast.CXPackageIndex(pkg.Index)

		pkg = pkg.StructAdd(compileState.CxCompileStateAst, structCX)

		src, err := SourceBytesGet(files, strct.FileName)
		if err != nil {
			return err
		}

		var structFields []*ast.CXArgument

		for _, strctFieldDec := range strct.StructFields {

			structFieldLine := src[strctFieldDec.StartOffset : strctFieldDec.StartOffset+strctFieldDec.SizeBytes]

			structFieldSpecifier, err := ParameterDeclarationParse(compileState, structFieldLine, pkg, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(strct.FileName)), strctFieldDec.LineSourceIndex)
			if err != nil {
				return err
			}

			structFields = append(structFields, structFieldSpecifier)
		}

		astbuild.StructDeclare(compileState, ast.CXNameText(strct.StructName), structFields, prgrm.CXProgramSourceFileIntern(ast.CXSourceFilePathText(strct.FileName)), strct.LineSourceIndex, 0)

	}
	return nil
}
