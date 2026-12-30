//go:build !nocxos

package fileopcodes

import (
	"encoding/binary"
	"math"
	"os"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

const (
	OsSeekSet = iota
	OsSeekCurrent
	OsSeekEnd
)

// osFileCommandRun runs OsLibraryCommand on the provider of prgrm, docs/Sandbox.md section 2.
func osFileCommandRun(prgrm *ast.CXProgram) *hostcommand.HostCommandResult {
	commandResult := &prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommandResult
	prgrm.ProgramHostProviderOf().HostCommandExecutorCommandExecuteFon(&prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand, commandResult)
	return commandResult
}

// osFilePathRead checks the program path in pathArgument and cleans it into the
// call pool, false for a refused path, which issues no command.
func osFilePathRead(prgrm *ast.CXProgram, pathArgument *ast.CXValue) ([]byte, bool) {
	programPath, _, fileError := ast.ProgramFileSystemPathRead(prgrm, pathArgument, prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCallPoolReset())
	return programPath.CxProgramFilePathTextReadFof(), fileError == nil
}

// osFilePathCommandRun runs the command commandMake builds from the cleaned
// program path in pathArgument and reports whether it worked.
func osFilePathCommandRun(prgrm *ast.CXProgram, pathArgument *ast.CXValue, commandMake func(path []byte) hostcommand.HostCommand) (*hostcommand.HostCommandResult, bool) {
	path, valid := osFilePathRead(prgrm, pathArgument)
	if !valid {
		return nil, false
	}
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = commandMake(path)
	commandResult := osFileCommandRun(prgrm)
	return commandResult, commandResult.HostCommandResultCode == 0
}

// osFileOpen opens the program path in pathArgument for mode and returns the
// file descriptor, or -1.
func osFileOpen(prgrm *ast.CXProgram, pathArgument *ast.CXValue, mode int64) int32 {
	path, valid := osFilePathRead(prgrm, pathArgument)
	if !valid {
		return -1
	}
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileOpenMakeFof(path, mode)
	if commandResult := osFileCommandRun(prgrm); commandResult.HostCommandResultCode == 0 {
		return int32(commandResult.HostCommandResultResource)
	}
	return -1
}

// osFileRead reads exactly count bytes from the file descriptor resource. The bytes
// stay valid until the next command.
func osFileRead(prgrm *ast.CXProgram, resource int32, count int64) ([]byte, bool) {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileReadMakeFof(int64(resource), count)
	commandResult := osFileCommandRun(prgrm)
	return commandResult.HostCommandResultBytes, commandResult.HostCommandResultCode == 0
}

// osFileWrite writes content to the file descriptor resource.
func osFileWrite(prgrm *ast.CXProgram, resource int32, content []byte) bool {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileWriteMakeFof(int64(resource), content)
	return osFileCommandRun(prgrm).HostCommandResultCode == 0
}

// osWriteBuffer returns the reused scratch a typed write encodes into.
func osWriteBuffer(prgrm *ast.CXProgram) []byte {
	return prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryWriteBuffer[:0]
}

// osWriteEncoded writes the encoded value, keeping the scratch it grew.
func osWriteEncoded(prgrm *ast.CXProgram, resource int32, encoded []byte) bool {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryWriteBuffer = encoded
	return osFileWrite(prgrm, resource, encoded)
}

func OpOsFileAccessLogEnabledSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramFileLogEnable(inputs[0].BoolGet(prgrm))
}

func OpOsFileTextReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	commandResult, read := osFilePathCommandRun(prgrm, &inputs[0], hostcommand.HostCommandFileReadWholeMakeFof)
	if read {
		outputs[0].StrBytesSet(prgrm, commandResult.HostCommandResultBytes)
	}
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileWithReadAccessOpenFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, osFileOpen(prgrm, &inputs[0], hostcommand.HostCommandFileOpenModeRead))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileCreateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, osFileOpen(prgrm, &inputs[0], hostcommand.HostCommandFileOpenModeCreate))
}

// OpOsFileWithReadWriteAccessOpenFon is os.FileOpenWithReadWriteAccess(path str) (fileDescriptor i32): the file at
// path opened for reading and writing, created when it does not exist, or -1.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileWithReadWriteAccessOpenFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, osFileOpen(prgrm, &inputs[0], hostcommand.HostCommandFileOpenModeReadWrite))
}

// OpOsFileRemoveFon is os.FileRemove(path str) (removed bool): removes the file or empty
// directory at path inside the sandbox.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileRemoveFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	_, removed := osFilePathCommandRun(prgrm, &inputs[0], hostcommand.HostCommandFileRemoveMakeFof)
	outputs[0].BoolSet(prgrm, removed)
}

// OpOsDirectoryTreeCreateFon is os.DirectoryCreateWithParents(path str) (created bool): creates
// the directory at path and the missing directories above it inside the
// sandbox, true as well when it exists.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsDirectoryTreeCreateFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	_, created := osFilePathCommandRun(prgrm, &inputs[0], hostcommand.HostCommandDirectoryTreeCreateMakeFof)
	outputs[0].BoolSet(prgrm, created)
}

// OpOsDirectoryTreeRemoveFon is os.DirectoryRemoveWithContents(path str) (removed bool): removes
// the file or directory at path and everything below it inside the sandbox.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsDirectoryTreeRemoveFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	_, removed := osFilePathCommandRun(prgrm, &inputs[0], hostcommand.HostCommandDirectoryTreeRemoveMakeFof)
	outputs[0].BoolSet(prgrm, removed)
}

// OpOsDirectoryEntryNamesReadFof is os.DirectoryReadEntryNames(path str) (names str, listed bool):
// the entry names of the directory at path inside the sandbox, sorted, each
// on its own line, with '/' after the name of a directory.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsDirectoryEntryNamesReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var text []byte
	commandResult, listed := osFilePathCommandRun(prgrm, &inputs[0], hostcommand.HostCommandDirectoryEntriesReadMakeFof)
	if listed {
		text = commandResult.HostCommandResultBytes
	}
	outputs[0].StrBytesSet(prgrm, text)
	outputs[1].BoolSet(prgrm, listed)
}

func OpOsFileDescriptorCloseFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileCloseMakeFof(int64(inputs[0].I32Get(prgrm)))
	outputs[0].BoolSet(prgrm, osFileCommandRun(prgrm).HostCommandResultCode == 0)
}

// OpOsFileDescriptorSyncFon is os.FileDescriptorSyncWrittenBytesToDisk(fileDescriptor i32) (synced bool): commits what was written to
// the file of fileDescriptor to stable storage.
func OpOsFileDescriptorSyncFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileSyncMakeFof(int64(inputs[0].I32Get(prgrm)))
	outputs[0].BoolSet(prgrm, osFileCommandRun(prgrm).HostCommandResultCode == 0)
}

func OpOsFileDescriptorOffsetSetFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandFileSeekMakeFof(int64(inputs[0].I32Get(prgrm)), inputs[1].I64Get(prgrm), int64(inputs[2].I32Get(prgrm)))
	position := int64(-1)
	if commandResult := osFileCommandRun(prgrm); commandResult.HostCommandResultCode == 0 {
		position = commandResult.HostCommandResultIntegers[0]
	}
	outputs[0].I64Set(prgrm, position)
}

// OpOsFileDescriptorStringWithByteCountReadFon reads a ui64 length and then that many bytes.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorStringWithByteCountReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var strBytes []byte
	resource := inputs[0].I32Get(prgrm)
	sizeHeaderBytes, read := osFileRead(prgrm, resource, 8)
	if read {
		strBytes, read = osFileRead(prgrm, resource, int64(binary.LittleEndian.Uint64(sizeHeaderBytes)))
		if !read {
			strBytes = nil
		}
	}
	outputs[0].StrBytesSet(prgrm, strBytes)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF64ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedFloat float64
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 8)
	if read {
		decodedFloat = math.Float64frombits(binary.LittleEndian.Uint64(content))
	}
	outputs[0].F64Set(prgrm, decodedFloat)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF32ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedFloat float32
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 4)
	if read {
		decodedFloat = math.Float32frombits(binary.LittleEndian.Uint32(content))
	}
	outputs[0].F32Set(prgrm, decodedFloat)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi64ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedUint uint64
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 8)
	if read {
		decodedUint = binary.LittleEndian.Uint64(content)
	}
	outputs[0].UI64Set(prgrm, decodedUint)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi32ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedUint uint32
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 4)
	if read {
		decodedUint = binary.LittleEndian.Uint32(content)
	}
	outputs[0].UI32Set(prgrm, decodedUint)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi16ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedUint uint16
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 2)
	if read {
		decodedUint = binary.LittleEndian.Uint16(content)
	}
	outputs[0].UI16Set(prgrm, decodedUint)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi8ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedUint uint8
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 1)
	if read {
		decodedUint = content[0]
	}
	outputs[0].UI8Set(prgrm, decodedUint)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI64ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedInt int64
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 8)
	if read {
		decodedInt = int64(binary.LittleEndian.Uint64(content))
	}
	outputs[0].I64Set(prgrm, decodedInt)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI32ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedInt int32
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 4)
	if read {
		decodedInt = int32(binary.LittleEndian.Uint32(content))
	}
	outputs[0].I32Set(prgrm, decodedInt)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI16ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedInt int16
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 2)
	if read {
		decodedInt = int16(binary.LittleEndian.Uint16(content))
	}
	outputs[0].I16Set(prgrm, decodedInt)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI8ReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var decodedInt int8
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 1)
	if read {
		decodedInt = int8(content[0])
	}
	outputs[0].I8Set(prgrm, decodedInt)
	outputs[1].BoolSet(prgrm, read)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorBoolReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var fileBool bool
	content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), 1)
	if read {
		fileBool = content[0] != 0
	}
	outputs[0].BoolSet(prgrm, fileBool)
	outputs[1].BoolSet(prgrm, read)
}

// OpOsFileDescriptorStringWithByteCountWriteFon writes the length of the str as a ui64 and then its bytes,
// two writes as binary.Write made them before commands.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorStringWithByteCountWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	resource := inputs[0].I32Get(prgrm)
	strBytes := inputs[1].StrBytesGet(prgrm)
	written := osWriteEncoded(prgrm, resource, binary.LittleEndian.AppendUint64(osWriteBuffer(prgrm), uint64(len(strBytes)))) && osFileWrite(prgrm, resource, strBytes)
	outputs[0].BoolSet(prgrm, written)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF64WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint64(osWriteBuffer(prgrm), math.Float64bits(inputs[1].F64Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF32WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint32(osWriteBuffer(prgrm), math.Float32bits(inputs[1].F32Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi64WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint64(osWriteBuffer(prgrm), inputs[1].UI64Get(prgrm))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi32WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint32(osWriteBuffer(prgrm), uint32(inputs[1].I32Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi16WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint16(osWriteBuffer(prgrm), inputs[1].UI16Get(prgrm))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi8WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), append(osWriteBuffer(prgrm), inputs[1].UI8Get(prgrm))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI64WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint64(osWriteBuffer(prgrm), uint64(inputs[1].I64Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI32WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint32(osWriteBuffer(prgrm), uint32(inputs[1].I32Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI16WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), binary.LittleEndian.AppendUint16(osWriteBuffer(prgrm), uint16(inputs[1].I16Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI8WriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), append(osWriteBuffer(prgrm), byte(inputs[1].I8Get(prgrm)))))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorBoolWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var boolByte byte
	if inputs[1].BoolGet(prgrm) {
		boolByte = 1
	}
	outputs[0].BoolSet(prgrm, osWriteEncoded(prgrm, inputs[0].I32Get(prgrm), append(osWriteBuffer(prgrm), boolByte)))
}

func getSlice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) (outputSlicePointer valuetypes.CxMemoryAddress, outputSliceOffset valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress, count valuetypes.CxMemoryAddress) {
	var inp1, out0 *ast.CXArgument

	var inpType, outType valuetypes.CxTypeCode
	var inpIsSlice, outIsSlice bool
	var inpSizeBytes valuetypes.CxMemoryAddress
	if inputs[1].TypeSignature.Type == ast.TypeCXArgumentDeprecate {
		// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
		// Now an arena getter, site S1388.
		inp1 = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(inputs[1].TypeSignature.Meta))

		inpType = inp1.Type
		inpIsSlice = (inp1.AssignmentElementGet(prgrm)).SliceTyped()
		inpSizeBytes = (inp1.AssignmentElementGet(prgrm)).SizeBytes
	} else if inputs[1].TypeSignature.Type == ast.TypeSliceAtomic {
		// OBJMODEL: state.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(gid), phase 5 #317.
		// Now an arena getter, site S1389.
		sliceDetails := prgrm.CXTypeSignatureArrayFromArrayGet(inputs[1].TypeSignature.Meta)
		inpType = valuetypes.CxTypeCode(sliceDetails.Meta)
		inpIsSlice = true
		inpSizeBytes = inpType.CxTypeCodeSizeInBytesReadFof()
	} else {
		ast.RuntimeFaultRaise(prgrm, ast.RuntimeTypeUnknown{})
		return
	}

	if outputs[0].TypeSignature.Type == ast.TypeCXArgumentDeprecate {
		// OBJMODEL: state.CXArgumentMng.CXArgumentReadFof(gid), phase 5 #327.
		// Now an arena getter, site S1390.
		out0 = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(outputs[0].TypeSignature.Meta))

		outType = out0.Type
		outIsSlice = (out0.AssignmentElementGet(prgrm)).SliceTyped()
	} else if outputs[0].TypeSignature.Type == ast.TypeSliceAtomic {
		// OBJMODEL: state.CXTypeSignatureArrayMng.CXTypeSignatureArrayReadFof(gid), phase 5 #317.
		// Now an arena getter, site S1391.
		sliceDetails := prgrm.CXTypeSignatureArrayFromArrayGet(outputs[0].TypeSignature.Meta)

		outType = valuetypes.CxTypeCode(sliceDetails.Meta)
		outIsSlice = true
	} else {
		ast.RuntimeFaultRaise(prgrm, ast.RuntimeTypeUnknown{})
		return
	}

	if inpType != outType || !inpIsSlice || !outIsSlice {
		ast.RuntimeFaultRaise(prgrm, valuetypes.CXRuntimeInvalidArgument)
		return
	}

	outputSlicePointer = outputs[0].Offset
	sizeofElement = inpSizeBytes
	// The count is a ui64. One past what the heap can hold reads nothing.
	count64 := inputs[2].UI64Get(prgrm)
	if count64 > uint64(ast.SliceElementLimit(prgrm, sizeofElement)) {
		outputSliceOffset = ast.SliceOffsetGet(prgrm, inputs[1].FramePointer, inputs[1].TypeSignature)
		return
	}
	count = valuetypes.CxMemoryAddress(count64)
	outputSliceOffset = ast.SliceResize(prgrm, outputs[0].FramePointer, outputs[0].TypeSignature, inputs[1].TypeSignature, count, sizeofElement)
	return
}

// osSliceRead reads count elements of elementSizeBytes bytes into the
// output slice of a slice read opcode, decode writing each element as the
// opcode's type.
func osSliceRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue, elementSizeBytes valuetypes.CxMemoryAddress, decode func(elements []byte, offset valuetypes.CxMemoryAddress, content []byte)) {
	success := false
	_, outputSliceOffset, sizeofElement, count := getSlice(prgrm, inputs, outputs)
	if count > 0 {
		if content, read := osFileRead(prgrm, inputs[0].I32Get(prgrm), int64(count*elementSizeBytes)); read {
			success = true
			outputSliceElements := ast.SliceElementsGet(prgrm, outputSliceOffset, sizeofElement)
			for i := valuetypes.CxMemoryAddress(0); i < count; i++ {
				decode(outputSliceElements, i*sizeofElement, content[i*elementSizeBytes:])
			}
		}
	}
	outputs[0].PtrSet(prgrm, outputSliceOffset)
	outputs[1].BoolSet(prgrm, success)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF64SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 8, osReadF64Decode)
}

func osReadF64Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.F64Write(elements, offset, math.Float64frombits(binary.LittleEndian.Uint64(content)))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF32SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 4, osReadF32Decode)
}

func osReadF32Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.F32Write(elements, offset, math.Float32frombits(binary.LittleEndian.Uint32(content)))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi64SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 8, osReadUI64Decode)
}

func osReadUI64Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.UI64Write(elements, offset, binary.LittleEndian.Uint64(content))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi32SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 4, osReadUI32Decode)
}

func osReadUI32Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.UI32Write(elements, offset, binary.LittleEndian.Uint32(content))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi16SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 2, osReadUI16Decode)
}

func osReadUI16Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.UI16Write(elements, offset, binary.LittleEndian.Uint16(content))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi8SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 1, osReadUI8Decode)
}

func osReadUI8Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.UI8Write(elements, offset, content[0])
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI64SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 8, osReadI64Decode)
}

func osReadI64Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.I64Write(elements, offset, int64(binary.LittleEndian.Uint64(content)))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI32SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 4, osReadI32Decode)
}

func osReadI32Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.I32Write(elements, offset, int32(binary.LittleEndian.Uint32(content)))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI16SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 2, osReadI16Decode)
}

func osReadI16Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.I16Write(elements, offset, int16(binary.LittleEndian.Uint16(content)))
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI8SliceReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceRead(prgrm, inputs, outputs, 1, osReadI8Decode)
}

func osReadI8Decode(elements []byte, offset valuetypes.CxMemoryAddress, content []byte) {
	valuetypes.I8Write(elements, offset, int8(content[0]))
}

// osSliceWrite writes the elements of the slice in inputs[1],
// elementSizeBytes bytes each, as the SliceXGet getters saw them before
// commands: an empty slice writes nothing and fails. The bytes are the little
// endian elements of program memory, which is what binary.Write wrote.
func osSliceWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue, elementSizeBytes valuetypes.CxMemoryAddress) {
	success := false
	elements := ast.SliceElementsGet(prgrm, valuetypes.PtrRead(prgrm.Memory, inputs[1].Offset), elementSizeBytes)
	if count := len(elements) / int(elementSizeBytes); count > 0 {
		success = osFileWrite(prgrm, inputs[0].I32Get(prgrm), elements[:count*int(elementSizeBytes)])
	}
	outputs[0].BoolSet(prgrm, success)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF64SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 8)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorF32SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 4)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi64SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 8)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi32SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 4)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi16SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 2)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorUi8SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 1)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI64SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 8)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI32SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 4)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI16SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 2)
}

// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpOsFileDescriptorI8SliceWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	osSliceWrite(prgrm, inputs, outputs, 1)
}

// OpOsWorkingDirectoryPathReadFof is os.WorkingDirectoryReadPath() (dir str): the working
// directory the file system backing gives, ending in the path separator, or
// the empty str when it has none, as the ram disk.
// VIOLATION HOST-117: E, adds the path separator of the host, needs always a slash.
func OpOsWorkingDirectoryPathReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	prgrm.ProgramRun.CxIrRunOsLibrary.OsLibraryCommand = hostcommand.HostCommandWorkingDirectoryReadMakeFof()
	dir := osFileCommandRun(prgrm).HostCommandResultBytes
	separator := osPathSeparator[:]
	if len(dir) == 0 || dir[len(dir)-1] == os.PathSeparator {
		separator = nil
	}
	outputs[0].StrConcatSet(prgrm, dir, separator)
}

// VIOLATION HOST-118: E, gives the program the path separator of the host, needs always a slash.
var osPathSeparator = [1]byte{os.PathSeparator}
