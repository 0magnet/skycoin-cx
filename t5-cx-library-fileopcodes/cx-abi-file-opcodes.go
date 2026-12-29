//go:build !nocxos

package fileopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	cxabiopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-cxabiopcodes"
)

// The file commands of the host ABI, docs/CxHostAbi.md. They belong to the
// library file, so what allows os.Open allows them.

func OpHostAbiFileOpenRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileOpenRead, inputs, outputs)
}

func OpHostAbiFileOpenWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileOpenWrite, inputs, outputs)
}

func OpHostAbiFileOpenAppend(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileOpenAppend, inputs, outputs)
}

func OpHostAbiFileCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileCreate, inputs, outputs)
}

func OpHostAbiFileClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileClose, inputs, outputs)
}

func OpHostAbiFileBytesRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileBytesRead, inputs, outputs)
}

func OpHostAbiFileBytesWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileBytesWrite, inputs, outputs)
}

func OpHostAbiFileSizeRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileSizeRead, inputs, outputs)
}

func OpHostAbiFileRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileRemove, inputs, outputs)
}
