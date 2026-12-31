//go:build !nocxos

package fileopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// FileOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupFile on its operands
// and reports false for any other opcode.
func FileOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 820:
		OpOsWorkingDirectoryReadPath(prgrm, inputs, outputs)
	case 821:
		OpOsFileAccessLogSetEnabled(prgrm, inputs, outputs)
	case 822:
		OpOsFileOpenWithReadAccess(prgrm, inputs, outputs)
	case 823:
		OpOsFileCreate(prgrm, inputs, outputs)
	case 824:
		OpOsFileDescriptorClose(prgrm, inputs, outputs)
	case 825:
		OpOsFileDescriptorSetOffset(prgrm, inputs, outputs)
	case 826:
		OpOsFileDescriptorReadByteCountAndString(prgrm, inputs, outputs)
	case 827:
		OpOsFileDescriptorReadF64(prgrm, inputs, outputs)
	case 828:
		OpOsFileDescriptorReadF32(prgrm, inputs, outputs)
	case 829:
		OpOsFileDescriptorReadUi64(prgrm, inputs, outputs)
	case 830:
		OpOsFileDescriptorReadUi32(prgrm, inputs, outputs)
	case 831:
		OpOsFileDescriptorReadUi16(prgrm, inputs, outputs)
	case 832:
		OpOsFileDescriptorReadUi8(prgrm, inputs, outputs)
	case 833:
		OpOsFileDescriptorReadI64(prgrm, inputs, outputs)
	case 834:
		OpOsFileDescriptorReadI32(prgrm, inputs, outputs)
	case 835:
		OpOsFileDescriptorReadI16(prgrm, inputs, outputs)
	case 836:
		OpOsFileDescriptorReadI8(prgrm, inputs, outputs)
	case 837:
		OpOsFileDescriptorReadBool(prgrm, inputs, outputs)
	case 838:
		OpOsFileDescriptorReadF64Slice(prgrm, inputs, outputs)
	case 839:
		OpOsFileDescriptorReadF32Slice(prgrm, inputs, outputs)
	case 840:
		OpOsFileDescriptorReadUi64Slice(prgrm, inputs, outputs)
	case 841:
		OpOsFileDescriptorReadUi32Slice(prgrm, inputs, outputs)
	case 842:
		OpOsFileDescriptorReadUi16Slice(prgrm, inputs, outputs)
	case 843:
		OpOsFileDescriptorReadUi8Slice(prgrm, inputs, outputs)
	case 844:
		OpOsFileDescriptorReadI64Slice(prgrm, inputs, outputs)
	case 845:
		OpOsFileDescriptorReadI32Slice(prgrm, inputs, outputs)
	case 846:
		OpOsFileDescriptorReadI16Slice(prgrm, inputs, outputs)
	case 847:
		OpOsFileDescriptorReadI8Slice(prgrm, inputs, outputs)
	case 848:
		OpOsFileReadAllText(prgrm, inputs, outputs)
	case 849:
		OpOsFileDescriptorWriteByteCountAndString(prgrm, inputs, outputs)
	case 850:
		OpOsFileDescriptorWriteF64(prgrm, inputs, outputs)
	case 851:
		OpOsFileDescriptorWriteF32(prgrm, inputs, outputs)
	case 852:
		OpOsFileDescriptorWriteUi64(prgrm, inputs, outputs)
	case 853:
		OpOsFileDescriptorWriteUi32(prgrm, inputs, outputs)
	case 854:
		OpOsFileDescriptorWriteUi16(prgrm, inputs, outputs)
	case 855:
		OpOsFileDescriptorWriteUi8(prgrm, inputs, outputs)
	case 856:
		OpOsFileDescriptorWriteI64(prgrm, inputs, outputs)
	case 857:
		OpOsFileDescriptorWriteI32(prgrm, inputs, outputs)
	case 858:
		OpOsFileDescriptorWriteI16(prgrm, inputs, outputs)
	case 859:
		OpOsFileDescriptorWriteI8(prgrm, inputs, outputs)
	case 860:
		OpOsFileDescriptorWriteBool(prgrm, inputs, outputs)
	case 861:
		OpOsFileDescriptorWriteF64Slice(prgrm, inputs, outputs)
	case 862:
		OpOsFileDescriptorWriteF32Slice(prgrm, inputs, outputs)
	case 863:
		OpOsFileDescriptorWriteUi64Slice(prgrm, inputs, outputs)
	case 864:
		OpOsFileDescriptorWriteUi32Slice(prgrm, inputs, outputs)
	case 865:
		OpOsFileDescriptorWriteUi16Slice(prgrm, inputs, outputs)
	case 866:
		OpOsFileDescriptorWriteUi8Slice(prgrm, inputs, outputs)
	case 867:
		OpOsFileDescriptorWriteI64Slice(prgrm, inputs, outputs)
	case 868:
		OpOsFileDescriptorWriteI32Slice(prgrm, inputs, outputs)
	case 869:
		OpOsFileDescriptorWriteI16Slice(prgrm, inputs, outputs)
	case 870:
		OpOsFileDescriptorWriteI8Slice(prgrm, inputs, outputs)
	case 871:
		OpStartProfile(prgrm, inputs, outputs)
	case 872:
		OpStopProfile(prgrm, inputs, outputs)
	case 873:
		OpOsFileOpenWithReadWriteAccess(prgrm, inputs, outputs)
	case 874:
		OpOsFileDescriptorSyncWrittenBytesToDisk(prgrm, inputs, outputs)
	case 875:
		OpOsFileRemove(prgrm, inputs, outputs)
	case 975:
		OpOsDirectoryCreateWithParents(prgrm, inputs, outputs)
	case 976:
		OpOsDirectoryRemoveWithContents(prgrm, inputs, outputs)
	case 977:
		OpOsDirectoryReadEntryNames(prgrm, inputs, outputs)
	case 1053:
		OpHostAbiOsFileOpenWithReadAccess(prgrm, inputs, outputs)
	case 1054:
		OpHostAbiOsFileOpenWithWriteAccess(prgrm, inputs, outputs)
	case 1055:
		OpHostAbiOsFileOpenWithAppendAccess(prgrm, inputs, outputs)
	case 1056:
		OpHostAbiOsFileCreate(prgrm, inputs, outputs)
	case 1057:
		OpHostAbiOsFileDescriptorClose(prgrm, inputs, outputs)
	case 1058:
		OpHostAbiOsFileDescriptorReadBytesToByteBuffer(prgrm, inputs, outputs)
	case 1059:
		OpHostAbiOsFileDescriptorWriteBytesFromByteBuffer(prgrm, inputs, outputs)
	case 1060:
		OpHostAbiOsFileDescriptorReadFileByteCount(prgrm, inputs, outputs)
	case 1061:
		OpHostAbiOsFileRemove(prgrm, inputs, outputs)
	case 1071:
		OpHostAbiOsDirectoryTreeCreate(prgrm, inputs, outputs)
	case 1072:
		OpHostAbiOsDirectoryReadEntryNamesToByteBuffer(prgrm, inputs, outputs)
	case 1073:
		OpHostAbiOsFileDescriptorSyncWrittenBytesToDisk(prgrm, inputs, outputs)
	case 1074:
		OpHostAbiOsFileOpenWithReadWriteAccess(prgrm, inputs, outputs)
	case 1075:
		OpHostAbiOsDirectoryTreeRemove(prgrm, inputs, outputs)
	case 1076:
		OpHostAbiOsWorkingDirectoryReadPathToByteBuffer(prgrm, inputs, outputs)
	case 1077:
		OpHostAbiOsFileDescriptorWriteBytesFromCommandStruct(prgrm, inputs, outputs)
	case 1078:
		OpHostAbiOsFileDescriptorReadBytesToCommandStruct(prgrm, inputs, outputs)
	default:
		return false
	}
	return true
}
