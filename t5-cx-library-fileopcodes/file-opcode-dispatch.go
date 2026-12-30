//go:build !nocxos

package fileopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// FileOpcodeDispatch runs the opcode code of opcodetable.OpcodeGroupFile on its operands
// and reports false for any other opcode.
func FileOpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	switch code {
	case 820:
		OpOsWorkingDirectoryPathReadFof(prgrm, inputs, outputs)
	case 821:
		OpOsFileAccessLogEnabledSetFon(prgrm, inputs, outputs)
	case 822:
		OpOsFileWithReadAccessOpenFon(prgrm, inputs, outputs)
	case 823:
		OpOsFileCreateFon(prgrm, inputs, outputs)
	case 824:
		OpOsFileDescriptorCloseFon(prgrm, inputs, outputs)
	case 825:
		OpOsFileDescriptorOffsetSetFon(prgrm, inputs, outputs)
	case 826:
		OpOsFileDescriptorStringWithByteCountReadFon(prgrm, inputs, outputs)
	case 827:
		OpOsFileDescriptorF64ReadFon(prgrm, inputs, outputs)
	case 828:
		OpOsFileDescriptorF32ReadFon(prgrm, inputs, outputs)
	case 829:
		OpOsFileDescriptorUi64ReadFon(prgrm, inputs, outputs)
	case 830:
		OpOsFileDescriptorUi32ReadFon(prgrm, inputs, outputs)
	case 831:
		OpOsFileDescriptorUi16ReadFon(prgrm, inputs, outputs)
	case 832:
		OpOsFileDescriptorUi8ReadFon(prgrm, inputs, outputs)
	case 833:
		OpOsFileDescriptorI64ReadFon(prgrm, inputs, outputs)
	case 834:
		OpOsFileDescriptorI32ReadFon(prgrm, inputs, outputs)
	case 835:
		OpOsFileDescriptorI16ReadFon(prgrm, inputs, outputs)
	case 836:
		OpOsFileDescriptorI8ReadFon(prgrm, inputs, outputs)
	case 837:
		OpOsFileDescriptorBoolReadFon(prgrm, inputs, outputs)
	case 838:
		OpOsFileDescriptorF64SliceReadFon(prgrm, inputs, outputs)
	case 839:
		OpOsFileDescriptorF32SliceReadFon(prgrm, inputs, outputs)
	case 840:
		OpOsFileDescriptorUi64SliceReadFon(prgrm, inputs, outputs)
	case 841:
		OpOsFileDescriptorUi32SliceReadFon(prgrm, inputs, outputs)
	case 842:
		OpOsFileDescriptorUi16SliceReadFon(prgrm, inputs, outputs)
	case 843:
		OpOsFileDescriptorUi8SliceReadFon(prgrm, inputs, outputs)
	case 844:
		OpOsFileDescriptorI64SliceReadFon(prgrm, inputs, outputs)
	case 845:
		OpOsFileDescriptorI32SliceReadFon(prgrm, inputs, outputs)
	case 846:
		OpOsFileDescriptorI16SliceReadFon(prgrm, inputs, outputs)
	case 847:
		OpOsFileDescriptorI8SliceReadFon(prgrm, inputs, outputs)
	case 848:
		OpOsFileTextReadFof(prgrm, inputs, outputs)
	case 849:
		OpOsFileDescriptorStringWithByteCountWriteFon(prgrm, inputs, outputs)
	case 850:
		OpOsFileDescriptorF64WriteFon(prgrm, inputs, outputs)
	case 851:
		OpOsFileDescriptorF32WriteFon(prgrm, inputs, outputs)
	case 852:
		OpOsFileDescriptorUi64WriteFon(prgrm, inputs, outputs)
	case 853:
		OpOsFileDescriptorUi32WriteFon(prgrm, inputs, outputs)
	case 854:
		OpOsFileDescriptorUi16WriteFon(prgrm, inputs, outputs)
	case 855:
		OpOsFileDescriptorUi8WriteFon(prgrm, inputs, outputs)
	case 856:
		OpOsFileDescriptorI64WriteFon(prgrm, inputs, outputs)
	case 857:
		OpOsFileDescriptorI32WriteFon(prgrm, inputs, outputs)
	case 858:
		OpOsFileDescriptorI16WriteFon(prgrm, inputs, outputs)
	case 859:
		OpOsFileDescriptorI8WriteFon(prgrm, inputs, outputs)
	case 860:
		OpOsFileDescriptorBoolWriteFon(prgrm, inputs, outputs)
	case 861:
		OpOsFileDescriptorF64SliceWriteFon(prgrm, inputs, outputs)
	case 862:
		OpOsFileDescriptorF32SliceWriteFon(prgrm, inputs, outputs)
	case 863:
		OpOsFileDescriptorUi64SliceWriteFon(prgrm, inputs, outputs)
	case 864:
		OpOsFileDescriptorUi32SliceWriteFon(prgrm, inputs, outputs)
	case 865:
		OpOsFileDescriptorUi16SliceWriteFon(prgrm, inputs, outputs)
	case 866:
		OpOsFileDescriptorUi8SliceWriteFon(prgrm, inputs, outputs)
	case 867:
		OpOsFileDescriptorI64SliceWriteFon(prgrm, inputs, outputs)
	case 868:
		OpOsFileDescriptorI32SliceWriteFon(prgrm, inputs, outputs)
	case 869:
		OpOsFileDescriptorI16SliceWriteFon(prgrm, inputs, outputs)
	case 870:
		OpOsFileDescriptorI8SliceWriteFon(prgrm, inputs, outputs)
	case 871:
		OpStartProfile(prgrm, inputs, outputs)
	case 872:
		OpStopProfile(prgrm, inputs, outputs)
	case 873:
		OpOsFileWithReadWriteAccessOpenFon(prgrm, inputs, outputs)
	case 874:
		OpOsFileDescriptorSyncFon(prgrm, inputs, outputs)
	case 875:
		OpOsFileRemoveFon(prgrm, inputs, outputs)
	case 975:
		OpOsDirectoryTreeCreateFon(prgrm, inputs, outputs)
	case 976:
		OpOsDirectoryTreeRemoveFon(prgrm, inputs, outputs)
	case 977:
		OpOsDirectoryEntryNamesReadFof(prgrm, inputs, outputs)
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
