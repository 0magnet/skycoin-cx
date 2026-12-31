//go:build !noregexp

package regexp

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory" // thin: only StrRead, STR, Write_str; no depth gain
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// PackageRegister adds the regexp package and its Regexp struct to prgrm. The
// regexp opcodes are rows of constants.OpcodeDefinitionTable.
func PackageRegister(prgrm *ast.CXProgram) {
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now a constructor call, site S1410.
	regexpPkg := ast.PackageMake(prgrm.CXProgramNameIntern("regexp"))
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now an arena insert, site S1411.
	pkgIdx := prgrm.PackageAdd(regexpPkg)
	// OBJMODEL: state.CXPackageMng.CXPackageFind(gid), phase 5 #362.
	// Now an arena getter, site S1412.
	regexpPkg, _ = prgrm.PackageFromArrayGet(pkgIdx)

	// OBJMODEL: state.CXStructMng.CXStructCreate(), phase 4 #336.
	// Now a constructor call, site S1413.
	regexpStrct := ast.StructMake(prgrm.CXProgramNameIntern("Regexp"))
	_, regexpArg := ast.ArgumentMake(prgrm, prgrm.CXProgramNameIntern("exp"), ast.SourceFileGidNil, 0)
	regexpArg.TypeSet(valuetypes.CxTypeCodeText).PackageSet(regexpPkg)
	regexpStrct.FieldAdd(prgrm, regexpArg)
	regexpPkg.StructAdd(prgrm, regexpStrct)
}
