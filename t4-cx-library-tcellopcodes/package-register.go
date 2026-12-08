//go:build !notcell

package tcellopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// PackageRegister adds the tcell package to prgrm. The functions of
// sys/tcell are the opcodes of opcodetable.OpcodeGroupTcell, which
// TcellOpcodeDispatch runs.
func PackageRegister(prgrm *ast.CXProgram) {
	tcellPackage := ast.PackageMake(prgrm.CXProgramNameIntern("tcell"))
	prgrm.PackageAdd(tcellPackage)
}
