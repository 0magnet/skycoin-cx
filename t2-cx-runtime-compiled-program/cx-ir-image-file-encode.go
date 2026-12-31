package ir

import (
	"bytes"

	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// CxIrImageFileVersion is the layout version of an image file. Opcode numbers
// change from one cx version to the next, so a file also stores OpcodeCount
// and CxIrInstructionSizeBytes, and CxIrImageFromFileBytesDecodeFof refuses a file whose values differ.
const CxIrImageFileVersion = 3

// CxIrImageToFileBytesEncodeFof returns image as bytes that CxIrImageFromFileBytesDecodeFof reads back,
// every field little endian in declaration order.
func CxIrImageToFileBytesEncodeFof(image *CxIrImage) []byte {
	file := make([]byte, CxIrImageFileSizeInBytesComputeFof(image))
	CxIrImageToFileBytesEncodeFon(file, image)
	return file
}

// CxIrImageFileSizeInBytesComputeFof returns the size of the file CxIrImageToFileBytesEncodeFof writes.
func CxIrImageFileSizeInBytesComputeFof(image *CxIrImage) int {
	writer := imageFileWriter{}
	writer.imageWrite(image)
	return writer.imageFileWriterAt
}

// CxIrImageToFileBytesEncodeFon writes the file of image into file, which holds at
// least CxIrImageFileSizeInBytesComputeFof bytes, and returns its size, -1 when file is
// shorter. It allocates nothing (D153).
func CxIrImageToFileBytesEncodeFon(file []byte, image *CxIrImage) int {
	fileSizeBytes := CxIrImageFileSizeInBytesComputeFof(image)
	if len(file) < fileSizeBytes {
		return -1
	}
	writer := imageFileWriter{imageFileWriterBytes: file}
	writer.imageWrite(image)
	return fileSizeBytes
}

// imageFileMagicBytes starts every image file, see docs/Microcontrollers.md.
// The run path compares and writes it without a string.
var imageFileMagicBytes = [...]byte{'C', 'X', 'I', 'M', 'A', 'G', 'E', 0}

// CxIrImageFileProblemDescriptionTexts describes each problem. Read only.
var CxIrImageFileProblemDescriptionTexts = [...]CxIrImageProblemDescriptionText{
	CxIrImageFileProblemNone:      "",
	CxIrImageFileProblemMagic:     "not a cx image file",
	CxIrImageFileProblemVersion:   "the image file was written by another cx version, build it again",
	CxIrImageFileProblemTruncated: "the image file is truncated or damaged",
}

// CxIrImageFromFileBytesDecodeFof reads an image that CxIrImageToFileBytesEncodeFof wrote. The image keeps
// slices of file for its data and text, so file must not change after.
func CxIrImageFromFileBytesDecodeFof(file []byte) (CxIrImage, CxIrImageFileProblem) {
	var image CxIrImage
	if len(file) < len(imageFileMagicBytes) || !bytes.Equal(file[:len(imageFileMagicBytes)], imageFileMagicBytes[:]) {
		return image, CxIrImageFileProblemMagic
	}
	reader := &imageFileReader{imageFileReaderBytes: file[len(imageFileMagicBytes):]}
	version, opcodeCount, instrSizeBytes := reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
	if reader.imageFileReaderShort {
		return image, CxIrImageFileProblemTruncated
	}
	if version != CxIrImageFileVersion || opcodeCount != uint32(OpcodeCount) || instrSizeBytes != CxIrInstructionSizeBytes {
		return image, CxIrImageFileProblemVersion
	}
	image.CxIrImageFunctions = make([]CxIrFunction, reader.countRead(4))
	for i := range image.CxIrImageFunctions {
		fn := &image.CxIrImageFunctions[i]
		fn.CxIrFunctionCode = make([]CxIrInstruction, reader.countRead(CxIrInstructionSizeBytes))
		for j := range fn.CxIrFunctionCode {
			in := &fn.CxIrFunctionCode[j]
			in.CxIrInstructionOpcode, in.CxIrInstructionMode = CxIrOpcode(reader.uint16Read()), CxIrInstructionMode(reader.uint16Read())
			in.CxIrInstructionA, in.CxIrInstructionB, in.CxIrInstructionC, in.CxIrInstructionD = reader.uint32Read(), reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
			in.CxIrInstructionN, in.CxIrInstructionM, in.CxIrInstructionAux = reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
		}
		fn.CxIrFunctionFrameSizeBytes = reader.uint32Read()
		fn.CxIrFunctionInputs, fn.CxIrFunctionOutputs = reader.slotsRead(), reader.slotsRead()
		fn.CxIrFunctionLineFirst, fn.CxIrFunctionLineCount = reader.uint32Read(), reader.uint32Read()
		fn.CxIrFunctionLocalVariableFirst, fn.CxIrFunctionLocalVariableCount = reader.uint32Read(), reader.uint32Read()
	}
	image.CxIrImageInitialMemory = reader.bytesRead()
	image.CxIrImageInitialMemoryStart, image.CxIrImageStackSizeBytes, image.CxIrImageScratchSizeBytes = reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
	image.CxIrImageText = reader.bytesRead()
	image.CxIrImageEntryInit, image.CxIrImageEntryMain = reader.uint32Read(), reader.uint32Read()
	image.CxIrImageLines = make([]CxIrSourceLine, reader.countRead(12))
	for i := range image.CxIrImageLines {
		image.CxIrImageLines[i] = CxIrSourceLine{CxIrSourceLineProgramCounter: reader.uint32Read(), CxIrSourceLineFile: reader.uint32Read(), CxIrSourceLineSourceIndex: reader.uint32Read()}
	}
	image.CxIrImageFileNames, image.CxIrImageFunctionNames = reader.stringsRead(), reader.stringsRead()
	image.CxIrImageLocalVariables = make([]CxIrLocalVariable, reader.countRead(20))
	for i := range image.CxIrImageLocalVariables {
		local := &image.CxIrImageLocalVariables[i]
		local.CxIrLocalVariableOffset, local.CxIrLocalVariableSizeBytes = reader.uint32Read(), reader.uint32Read()
		local.CxIrLocalVariableName, local.CxIrLocalVariableTypeName = reader.uint32Read(), reader.uint32Read()
		local.CxIrLocalVariableType = valuetypes.CxTypeCode(int32(reader.uint32Read()))
	}
	image.CxIrImageLocalVariableNames = reader.stringsRead()
	image.CxIrImageReadOnly = make([]CxIrAddressRange, reader.countRead(8))
	for i := range image.CxIrImageReadOnly {
		image.CxIrImageReadOnly[i] = CxIrAddressRange{CxIrAddressRangeStart: reader.uint32Read(), CxIrAddressRangeEnd: reader.uint32Read()}
	}
	if wordCount := reader.uint32Read(); !reader.imageFileReaderShort && wordCount != opcodetable.OpcodeSetWordCount {
		return CxIrImage{}, CxIrImageFileProblemVersion
	}
	for i := range image.CxIrImageOperationsEnabled {
		image.CxIrImageOperationsEnabled[i] = reader.uint64Read()
	}
	if mode := reader.uint32Read(); mode < uint32(output.CxIrRunOutputModeCount) {
		image.CxIrImageOutputMode = output.CxIrRunOutputMode(mode)
	} else if !reader.imageFileReaderShort {
		return CxIrImage{}, CxIrImageFileProblemVersion
	}
	if reader.imageFileReaderShort || len(reader.imageFileReaderBytes) != 0 {
		return CxIrImage{}, CxIrImageFileProblemTruncated
	}
	return image, CxIrImageFileProblemNone
}
