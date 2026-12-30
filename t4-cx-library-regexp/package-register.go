//go:build !noregexp

package regexp

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes" // thin: only StrRead, STR, Write_str; no depth gain
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PackageRegister adds the regexp package and its Regexp struct to prgrm. The
// regexp opcodes are rows of constants.OpcodeDefinitionTable.
func PackageRegister(prgrm *ast.CXProgram) {
	// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
	// Now a constructor call, site S1410.
	regexpPkg := ast.PackageMake(prgrm.CXProgramNameIntern("regexp"))
	// OBJMODEL: state.CXPackageMng.CXPackageAllocateFon(), phase 4 #361.
	// Now an arena insert, site S1411.
	pkgIdx := prgrm.PackageAdd(regexpPkg)
	// OBJMODEL: state.CXPackageMng.CXPackageReadFof(gid), phase 5 #362.
	// Now an arena getter, site S1412.
	regexpPkg, _ = prgrm.PackageFromArrayGet(pkgIdx)

	// OBJMODEL: state.CXStructMng.CXStructAllocateFon(), phase 4 #336.
	// Now a constructor call, site S1413.
	regexpStrct := ast.StructMake(prgrm.CXProgramNameIntern("Regexp"))
	_, regexpArg := ast.ArgumentMake(prgrm, prgrm.CXProgramNameIntern("exp"), ast.SourceFileGidNil, 0)
	regexpArg.TypeSet(valuetypes.CxTypeCodeText).PackageSet(regexpPkg)
	regexpStrct.FieldAdd(prgrm, regexpArg)
	regexpPkg.StructAdd(prgrm, regexpStrct)
}
