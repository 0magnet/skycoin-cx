//go:build !nocxos

package fileopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	cxabiopcodes "github.com/skycoin/skycoin-cx/t4-cx-library-cxabiopcodes"
)

// The file commands of the host ABI, docs/CxHostAbi.md. They belong to the
// library file, so what allows os.Open allows them.

func OpHostAbiFileReadAccessOpen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileReadAccessOpen, inputs, outputs)
}

func OpHostAbiFileWriteAccessOpen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileWriteAccessOpen, inputs, outputs)
}

func OpHostAbiFileAppendAccessOpen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileAppendAccessOpen, inputs, outputs)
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

func OpHostAbiFileByteCountRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileByteCountRead, inputs, outputs)
}

func OpHostAbiFileRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileRemove, inputs, outputs)
}

func OpHostAbiFileDirectoryTreeCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileDirectoryTreeCreate, inputs, outputs)
}

func OpHostAbiFileDirectoryEntriesRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileDirectoryEntriesRead, inputs, outputs)
}

func OpHostAbiFileBytesSync(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileBytesSync, inputs, outputs)
}

func OpHostAbiFileReadWriteAccessOpen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileReadWriteAccessOpen, inputs, outputs)
}

func OpHostAbiFileDirectoryTreeRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileDirectoryTreeRemove, inputs, outputs)
}

func OpHostAbiFileDirectoryWorkingPathRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeFileDirectoryWorkingPathRead, inputs, outputs)
}
