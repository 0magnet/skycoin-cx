package gostd

import (
	"encoding/binary"
	"io"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gobinaryFunctions are the functions of encoding/binary that CX calls as sys/gobinary.
func gobinaryFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gobinary.AppendUvarint", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryAppendUvarint},
		{RegisteredFunctionDefinitionName: "gobinary.AppendVarint", RegisteredFunctionDefinitionInputs: "[]ui8 i64", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryAppendVarint},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianAppendUint16", RegisteredFunctionDefinitionInputs: "[]ui8 ui16", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryBigEndianAppendUint16},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianAppendUint32", RegisteredFunctionDefinitionInputs: "[]ui8 ui32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryBigEndianAppendUint32},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianAppendUint64", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryBigEndianAppendUint64},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianGoString", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobinaryBigEndianGoString},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianPutUint16", RegisteredFunctionDefinitionInputs: "[]ui8 ui16", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryBigEndianPutUint16},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianPutUint32", RegisteredFunctionDefinitionInputs: "[]ui8 ui32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryBigEndianPutUint32},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianPutUint64", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryBigEndianPutUint64},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianString", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobinaryBigEndianString},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianUint16", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui16", RegisteredFunctionDefinitionRun: opGobinaryBigEndianUint16},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianUint32", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobinaryBigEndianUint32},
		{RegisteredFunctionDefinitionName: "gobinary.BigEndianUint64", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobinaryBigEndianUint64},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianAppendUint16", RegisteredFunctionDefinitionInputs: "[]ui8 ui16", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianAppendUint16},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianAppendUint32", RegisteredFunctionDefinitionInputs: "[]ui8 ui32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianAppendUint32},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianAppendUint64", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianAppendUint64},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianGoString", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianGoString},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianPutUint16", RegisteredFunctionDefinitionInputs: "[]ui8 ui16", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianPutUint16},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianPutUint32", RegisteredFunctionDefinitionInputs: "[]ui8 ui32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianPutUint32},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianPutUint64", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianPutUint64},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianString", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianString},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianUint16", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui16", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianUint16},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianUint32", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianUint32},
		{RegisteredFunctionDefinitionName: "gobinary.LittleEndianUint64", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobinaryLittleEndianUint64},
		{RegisteredFunctionDefinitionName: "gobinary.PutUvarint", RegisteredFunctionDefinitionInputs: "[]ui8 ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobinaryPutUvarint},
		{RegisteredFunctionDefinitionName: "gobinary.PutVarint", RegisteredFunctionDefinitionInputs: "[]ui8 i64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobinaryPutVarint},
		{RegisteredFunctionDefinitionName: "gobinary.ReadUvarint", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui64 str", RegisteredFunctionDefinitionRun: opGobinaryReadUvarint},
		{RegisteredFunctionDefinitionName: "gobinary.ReadVarint", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGobinaryReadVarint},
		{RegisteredFunctionDefinitionName: "gobinary.Uvarint", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui64 i32", RegisteredFunctionDefinitionRun: opGobinaryUvarint},
		{RegisteredFunctionDefinitionName: "gobinary.Varint", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i64 i32", RegisteredFunctionDefinitionRun: opGobinaryVarint},
		{RegisteredFunctionDefinitionName: "gobinary.ReaderRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobinaryReaderRead},
		{RegisteredFunctionDefinitionName: "gobinary.WriterWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobinaryWriterWrite},
		{RegisteredFunctionDefinitionName: "gobinary.ByteReaderReadByte", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui8 str", RegisteredFunctionDefinitionRun: opGobinaryByteReaderReadByte},
		{RegisteredFunctionDefinitionName: "gobinary.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gobinary.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGobinaryAppendUvarint is binary.AppendUvarint, func(buf []byte, x uint64) []byte.
func opGobinaryAppendUvarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	output0 := binary.AppendUvarint(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryAppendVarint is binary.AppendVarint, func(buf []byte, x int64) []byte.
func opGobinaryAppendVarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].I64Get(prgrm)
	output0 := binary.AppendVarint(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryBigEndianAppendUint16 is binary.BigEndian.AppendUint16, func(b []byte, v uint16) []byte.
func opGobinaryBigEndianAppendUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI16Get(prgrm)
	output0 := binary.BigEndian.AppendUint16(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryBigEndianAppendUint32 is binary.BigEndian.AppendUint32, func(b []byte, v uint32) []byte.
func opGobinaryBigEndianAppendUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI32Get(prgrm)
	output0 := binary.BigEndian.AppendUint32(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryBigEndianAppendUint64 is binary.BigEndian.AppendUint64, func(b []byte, v uint64) []byte.
func opGobinaryBigEndianAppendUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	output0 := binary.BigEndian.AppendUint64(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryBigEndianGoString is binary.BigEndian.GoString, func() string.
// VIOLATION STRHOT-531: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobinaryBigEndianGoString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := binary.BigEndian.GoString()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobinaryBigEndianPutUint16 is binary.BigEndian.PutUint16, func(b []byte, v uint16).
func opGobinaryBigEndianPutUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI16Get(prgrm)
	binary.BigEndian.PutUint16(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryBigEndianPutUint32 is binary.BigEndian.PutUint32, func(b []byte, v uint32).
func opGobinaryBigEndianPutUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI32Get(prgrm)
	binary.BigEndian.PutUint32(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryBigEndianPutUint64 is binary.BigEndian.PutUint64, func(b []byte, v uint64).
func opGobinaryBigEndianPutUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	binary.BigEndian.PutUint64(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryBigEndianString is binary.BigEndian.String, func() string.
// VIOLATION STRHOT-532: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobinaryBigEndianString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := binary.BigEndian.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobinaryBigEndianUint16 is binary.BigEndian.Uint16, func(b []byte) uint16.
func opGobinaryBigEndianUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.BigEndian.Uint16(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI16Set(prgrm, output0)
}

// opGobinaryBigEndianUint32 is binary.BigEndian.Uint32, func(b []byte) uint32.
func opGobinaryBigEndianUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.BigEndian.Uint32(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI32Set(prgrm, output0)
}

// opGobinaryBigEndianUint64 is binary.BigEndian.Uint64, func(b []byte) uint64.
func opGobinaryBigEndianUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.BigEndian.Uint64(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI64Set(prgrm, output0)
}

// opGobinaryLittleEndianAppendUint16 is binary.LittleEndian.AppendUint16, func(b []byte, v uint16) []byte.
func opGobinaryLittleEndianAppendUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI16Get(prgrm)
	output0 := binary.LittleEndian.AppendUint16(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryLittleEndianAppendUint32 is binary.LittleEndian.AppendUint32, func(b []byte, v uint32) []byte.
func opGobinaryLittleEndianAppendUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI32Get(prgrm)
	output0 := binary.LittleEndian.AppendUint32(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryLittleEndianAppendUint64 is binary.LittleEndian.AppendUint64, func(b []byte, v uint64) []byte.
func opGobinaryLittleEndianAppendUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	output0 := binary.LittleEndian.AppendUint64(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobinaryLittleEndianGoString is binary.LittleEndian.GoString, func() string.
// VIOLATION STRHOT-533: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobinaryLittleEndianGoString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := binary.LittleEndian.GoString()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobinaryLittleEndianPutUint16 is binary.LittleEndian.PutUint16, func(b []byte, v uint16).
func opGobinaryLittleEndianPutUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI16Get(prgrm)
	binary.LittleEndian.PutUint16(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryLittleEndianPutUint32 is binary.LittleEndian.PutUint32, func(b []byte, v uint32).
func opGobinaryLittleEndianPutUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI32Get(prgrm)
	binary.LittleEndian.PutUint32(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryLittleEndianPutUint64 is binary.LittleEndian.PutUint64, func(b []byte, v uint64).
func opGobinaryLittleEndianPutUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	binary.LittleEndian.PutUint64(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
}

// opGobinaryLittleEndianString is binary.LittleEndian.String, func() string.
// VIOLATION STRHOT-534: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobinaryLittleEndianString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := binary.LittleEndian.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobinaryLittleEndianUint16 is binary.LittleEndian.Uint16, func(b []byte) uint16.
func opGobinaryLittleEndianUint16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.LittleEndian.Uint16(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI16Set(prgrm, output0)
}

// opGobinaryLittleEndianUint32 is binary.LittleEndian.Uint32, func(b []byte) uint32.
func opGobinaryLittleEndianUint32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.LittleEndian.Uint32(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI32Set(prgrm, output0)
}

// opGobinaryLittleEndianUint64 is binary.LittleEndian.Uint64, func(b []byte) uint64.
func opGobinaryLittleEndianUint64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := binary.LittleEndian.Uint64(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI64Set(prgrm, output0)
}

// opGobinaryPutUvarint is binary.PutUvarint, func(buf []byte, x uint64) int.
func opGobinaryPutUvarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	output0 := binary.PutUvarint(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobinaryPutVarint is binary.PutVarint, func(buf []byte, x int64) int.
func opGobinaryPutVarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].I64Get(prgrm)
	output0 := binary.PutVarint(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobinaryReadUvarint is binary.ReadUvarint, func(r io.ByteReader) (uint64, error).
func opGobinaryReadUvarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.ByteReader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.ByteReader)(nil))
		return
	}
	output0, output1 := binary.ReadUvarint(input0)
	outputs[0].UI64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobinaryReadVarint is binary.ReadVarint, func(r io.ByteReader) (int64, error).
func opGobinaryReadVarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.ByteReader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.ByteReader)(nil))
		return
	}
	output0, output1 := binary.ReadVarint(input0)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobinaryUvarint is binary.Uvarint, func(buf []byte) (uint64, int).
func opGobinaryUvarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0, output1 := binary.Uvarint(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI64Set(prgrm, output0)
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGobinaryVarint is binary.Varint, func(buf []byte) (int64, int).
func opGobinaryVarint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0, output1 := binary.Varint(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I64Set(prgrm, output0)
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGobinaryReaderRead is io.Reader.Read, func(p []byte) (n int, err error).
func opGobinaryReaderRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Read(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobinaryWriterWrite is io.Writer.Write, func(p []byte) (n int, err error).
func opGobinaryWriterWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobinaryByteReaderReadByte is io.ByteReader.ReadByte, func() (byte, error).
func opGobinaryByteReaderReadByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.ByteReader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.ByteReader)(nil))
		return
	}
	output0, output1 := input0.ReadByte()
	outputs[0].UI8Set(prgrm, uint8(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
