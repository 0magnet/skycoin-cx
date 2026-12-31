//go:build !nocxos

package fileopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cxabiopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cx-host-abi-opcodes"
)

// The file commands of the host ABI, docs/CxHostAbi.md. They belong to the
// library file, so what allows os.FileOpenWithReadAccess allows them.

func OpHostAbiOsFileOpenWithReadAccess(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess, inputs, outputs)
}

func OpHostAbiOsFileOpenWithWriteAccess(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithWriteAccess, inputs, outputs)
}

func OpHostAbiOsFileOpenWithAppendAccess(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithAppendAccess, inputs, outputs)
}

func OpHostAbiOsFileCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileCreate, inputs, outputs)
}

func OpHostAbiOsFileDescriptorClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorClose, inputs, outputs)
}

func OpHostAbiOsFileDescriptorReadBytesToByteBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer, inputs, outputs)
}

func OpHostAbiOsFileDescriptorWriteBytesFromByteBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromByteBuffer, inputs, outputs)
}

func OpHostAbiOsFileDescriptorReadFileByteCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount, inputs, outputs)
}

func OpHostAbiOsFileRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileRemove, inputs, outputs)
}

func OpHostAbiOsDirectoryTreeCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsDirectoryTreeCreate, inputs, outputs)
}

func OpHostAbiOsDirectoryReadEntryNamesToByteBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsDirectoryReadEntryNamesToByteBuffer, inputs, outputs)
}

func OpHostAbiOsFileDescriptorSyncWrittenBytesToDisk(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorSyncWrittenBytesToDisk, inputs, outputs)
}

func OpHostAbiOsFileOpenWithReadWriteAccess(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadWriteAccess, inputs, outputs)
}

func OpHostAbiOsDirectoryTreeRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsDirectoryTreeRemove, inputs, outputs)
}

func OpHostAbiOsWorkingDirectoryReadPathToByteBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsWorkingDirectoryReadPathToByteBuffer, inputs, outputs)
}

// OpHostAbiOsFileDescriptorWriteBytesFromCommandStruct takes (descriptor i64, start i64, count
// i64, bytes) and returns (written i64, error i64), with the bytes in a ui8 array or slice.
func OpHostAbiOsFileDescriptorWriteBytesFromCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructWithBytesSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromCommandStruct, inputs, outputs)
}

// OpHostAbiOsFileDescriptorReadBytesToCommandStruct takes (descriptor i64, start i64, count i64,
// bytes) and returns (read i64, error i64). The other bytes of the program stay as they were.
func OpHostAbiOsFileDescriptorReadBytesToCommandStruct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	cxabiopcodes.CxAbiOpcodeCommandStructWithBytesSendFon(prgrm, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToCommandStruct, inputs, outputs)
}
