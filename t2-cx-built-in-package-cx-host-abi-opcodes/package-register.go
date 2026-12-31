package cxabiopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// PackageRegister adds the packages of the host ABIs to prgrm. Their functions are
// the opcodes of opcodetable.OpcodeGroupHostAbi, which CxAbiOpcodeDispatchFon
// runs on the old loop and the vm runs itself.
func PackageRegister(prgrm *ast.CXProgram) {
	for _, packageNameText := range [...]ast.CXNameText{cxabi.CxAbiPackageCxHostAbiNameText, cxabi.CxAbiPackageLlmContextNameText, cxabi.CxAbiPackageLlmAsynchronousNameText} {
		prgrm.PackageAdd(ast.PackageMake(prgrm.CXProgramNameIntern(packageNameText)))
	}
}
