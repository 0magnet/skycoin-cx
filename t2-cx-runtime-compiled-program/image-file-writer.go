package ir

import (
	"encoding/binary"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// imageFileWriter writes the fields of an image file in order. Without
// bytes it only counts them.
type imageFileWriter struct {
	imageFileWriterBytes []byte
	imageFileWriterAt    int
}

func (writer *imageFileWriter) uint16Write(word uint16) {
	if writer.imageFileWriterBytes != nil {
		binary.LittleEndian.PutUint16(writer.imageFileWriterBytes[writer.imageFileWriterAt:], word)
	}
	writer.imageFileWriterAt += 2
}

func (writer *imageFileWriter) uint32Write(word uint32) {
	if writer.imageFileWriterBytes != nil {
		binary.LittleEndian.PutUint32(writer.imageFileWriterBytes[writer.imageFileWriterAt:], word)
	}
	writer.imageFileWriterAt += 4
}

func (writer *imageFileWriter) uint64Write(word uint64) {
	if writer.imageFileWriterBytes != nil {
		binary.LittleEndian.PutUint64(writer.imageFileWriterBytes[writer.imageFileWriterAt:], word)
	}
	writer.imageFileWriterAt += 8
}

func (writer *imageFileWriter) bytesWrite(bytes []byte) {
	writer.uint32Write(uint32(len(bytes)))
	if writer.imageFileWriterBytes != nil {
		copy(writer.imageFileWriterBytes[writer.imageFileWriterAt:], bytes)
	}
	writer.imageFileWriterAt += len(bytes)
}

func (writer *imageFileWriter) stringsWrite(strs []CxIrImageNameText) {
	writer.uint32Write(uint32(len(strs)))
	for _, imageNameText := range strs {
		writer.uint32Write(uint32(len(imageNameText)))
		if writer.imageFileWriterBytes != nil {
			copy(writer.imageFileWriterBytes[writer.imageFileWriterAt:], imageNameText)
		}
		writer.imageFileWriterAt += len(imageNameText)
	}
}

func (writer *imageFileWriter) slotsWrite(slots []CxIrFunctionSlot) {
	writer.uint32Write(uint32(len(slots)))
	for _, slot := range slots {
		writer.uint32Write(slot.CxIrFunctionSlotOffset)
		writer.uint32Write(slot.CxIrFunctionSlotSizeBytes)
	}
}

// imageWrite writes every field of image.
func (writer *imageFileWriter) imageWrite(image *CxIrImage) {
	writer.imageWriteHead(image)
	writer.stringsWrite(image.CxIrImageFileNames)
	writer.stringsWrite(image.CxIrImageFunctionNames)
	writer.imageWriteLocals(image)
	writer.stringsWrite(image.CxIrImageLocalVariableNames)
	writer.imageWriteTail(image)
}

// imageWriteHead writes the fields before the file names. With
// imageWriteLocals and imageWriteTail it writes every field but the name
// tables, so CxIrImageStore writes those from its names without a string.
func (writer *imageFileWriter) imageWriteHead(image *CxIrImage) {
	if writer.imageFileWriterBytes != nil {
		copy(writer.imageFileWriterBytes, imageFileMagicBytes[:])
	}
	writer.imageFileWriterAt += len(imageFileMagicBytes)
	writer.uint32Write(CxIrImageFileVersion)
	writer.uint32Write(uint32(OpcodeCount))
	writer.uint32Write(CxIrInstructionSizeBytes)
	writer.uint32Write(uint32(len(image.CxIrImageFunctions)))
	for i := range image.CxIrImageFunctions {
		fn := &image.CxIrImageFunctions[i]
		writer.uint32Write(uint32(len(fn.CxIrFunctionCode)))
		for j := range fn.CxIrFunctionCode {
			in := &fn.CxIrFunctionCode[j]
			writer.uint16Write(uint16(in.CxIrInstructionOpcode))
			writer.uint16Write(uint16(in.CxIrInstructionMode))
			for _, operand := range [...]uint32{in.CxIrInstructionA, in.CxIrInstructionB, in.CxIrInstructionC, in.CxIrInstructionD, in.CxIrInstructionN, in.CxIrInstructionM, in.CxIrInstructionAux} {
				writer.uint32Write(operand)
			}
		}
		writer.uint32Write(fn.CxIrFunctionFrameSizeBytes)
		writer.slotsWrite(fn.CxIrFunctionInputs)
		writer.slotsWrite(fn.CxIrFunctionOutputs)
		for _, headerWord := range [...]uint32{fn.CxIrFunctionLineFirst, fn.CxIrFunctionLineCount, fn.CxIrFunctionLocalVariableFirst, fn.CxIrFunctionLocalVariableCount} {
			writer.uint32Write(headerWord)
		}
	}
	writer.bytesWrite(image.CxIrImageInitialMemory)
	for _, headerWord := range [...]uint32{image.CxIrImageInitialMemoryStart, image.CxIrImageStackSizeBytes, image.CxIrImageScratchSizeBytes} {
		writer.uint32Write(headerWord)
	}
	writer.bytesWrite(image.CxIrImageText)
	writer.uint32Write(image.CxIrImageEntryInit)
	writer.uint32Write(image.CxIrImageEntryMain)
	writer.uint32Write(uint32(len(image.CxIrImageLines)))
	for _, line := range image.CxIrImageLines {
		writer.uint32Write(line.CxIrSourceLineProgramCounter)
		writer.uint32Write(line.CxIrSourceLineFile)
		writer.uint32Write(line.CxIrSourceLineSourceIndex)
	}
}

// imageWriteLocals writes the variables, after the function names.
func (writer *imageFileWriter) imageWriteLocals(image *CxIrImage) {
	writer.uint32Write(uint32(len(image.CxIrImageLocalVariables)))
	for _, local := range image.CxIrImageLocalVariables {
		writer.uint32Write(local.CxIrLocalVariableOffset)
		writer.uint32Write(local.CxIrLocalVariableSizeBytes)
		writer.uint32Write(local.CxIrLocalVariableName)
		writer.uint32Write(local.CxIrLocalVariableTypeName)
		writer.uint32Write(uint32(int32(local.CxIrLocalVariableType)))
	}
}

// imageWriteTail writes the fields after the variable names.
func (writer *imageFileWriter) imageWriteTail(image *CxIrImage) {
	writer.uint32Write(uint32(len(image.CxIrImageReadOnly)))
	for _, span := range image.CxIrImageReadOnly {
		writer.uint32Write(span.CxIrAddressRangeStart)
		writer.uint32Write(span.CxIrAddressRangeEnd)
	}
	writer.uint32Write(opcodetable.OpcodeSetWordCount)
	for _, word := range image.CxIrImageOperationsEnabled {
		writer.uint64Write(word)
	}
	writer.uint32Write(uint32(image.CxIrImageOutputMode))
}
