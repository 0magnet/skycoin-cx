//go:build !nocipher

package cipher

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// PackageRegister adds the cipher package to prgrm. The functions of
// sys/cipher are the opcodes of
// constants.OpcodeGroupCipher, which CipherOpcodeDispatch runs, see
// docs/CipherLibrary.md.
func PackageRegister(prgrm *ast.CXProgram) {
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now a constructor call, site S1359.
	cipherPkg := ast.PackageMake(prgrm.CXProgramNameIntern("cipher"))
	// OBJMODEL: state.CXPackageMng.CXPackageCreate(), phase 4 #361.
	// Now an arena insert, site S1362.
	prgrm.PackageAdd(cipherPkg)
}
