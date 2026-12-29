package hostabiopcodes

import (
	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PackageRegister adds the packages of the host ABIs to prgrm. Their functions are
// the opcodes of opcodetable.OpcodeGroupHostAbi, which HostAbiOpcodeDispatch
// runs on the old loop and the vm runs itself.
func PackageRegister(prgrm *ast.CXProgram) {
	for _, packageNameText := range [...]ast.CXNameText{hostabi.PackageNameText, hostabi.PackageLlmContextNameText, hostabi.PackageLlmAsynchronousNameText} {
		prgrm.PackageAdd(ast.PackageMake(prgrm.CXProgramNameIntern(packageNameText)))
	}
}
