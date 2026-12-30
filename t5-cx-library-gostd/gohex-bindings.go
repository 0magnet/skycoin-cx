package gostd

import (
	"encoding/hex"
	"io"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gohexFunctions are the functions of encoding/hex that CX calls as sys/gohex.
func gohexFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gohex.AppendDecode", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGohexAppendDecode},
		{RegisteredFunctionDefinitionName: "gohex.AppendEncode", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGohexAppendEncode},
		{RegisteredFunctionDefinitionName: "gohex.Decode", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGohexDecode},
		{RegisteredFunctionDefinitionName: "gohex.DecodeString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGohexDecodeString},
		{RegisteredFunctionDefinitionName: "gohex.DecodedLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexDecodedLen, RegisteredFunctionDefinitionVmRun: vmGohexDecodedLen},
		{RegisteredFunctionDefinitionName: "gohex.Dump", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohexDump},
		{RegisteredFunctionDefinitionName: "gohex.Dumper", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexDumper},
		{RegisteredFunctionDefinitionName: "gohex.Encode", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexEncode},
		{RegisteredFunctionDefinitionName: "gohex.EncodeToString", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohexEncodeToString},
		{RegisteredFunctionDefinitionName: "gohex.EncodedLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexEncodedLen, RegisteredFunctionDefinitionVmRun: vmGohexEncodedLen},
		{RegisteredFunctionDefinitionName: "gohex.ErrLengthError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohexErrLengthError},
		{RegisteredFunctionDefinitionName: "gohex.InvalidByteErrorError", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohexInvalidByteErrorError},
		{RegisteredFunctionDefinitionName: "gohex.NewDecoder", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexNewDecoder},
		{RegisteredFunctionDefinitionName: "gohex.NewEncoder", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGohexNewEncoder},
		{RegisteredFunctionDefinitionName: "gohex.ReaderRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGohexReaderRead},
		{RegisteredFunctionDefinitionName: "gohex.WriterWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGohexWriterWrite},
		{RegisteredFunctionDefinitionName: "gohex.WriteCloserClose", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohexWriteCloserClose},
		{RegisteredFunctionDefinitionName: "gohex.WriteCloserWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGohexWriteCloserWrite},
		{RegisteredFunctionDefinitionName: "gohex.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gohex.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGohexAppendDecode is hex.AppendDecode, func(dst []byte, src []byte) ([]byte, error).
func opGohexAppendDecode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := hex.AppendDecode(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGohexAppendEncode is hex.AppendEncode, func(dst []byte, src []byte) []byte.
func opGohexAppendEncode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := hex.AppendEncode(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGohexDecode is hex.Decode, func(dst []byte, src []byte) (int, error).
func opGohexDecode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := hex.Decode(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGohexDecodeString is hex.DecodeString, func(s string) ([]byte, error).
// VIOLATION STRHOT-445: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohexDecodeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := hex.DecodeString(input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGohexDecodedLen is hex.DecodedLen, func(x int) int.
func opGohexDecodedLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	output0 := hex.DecodedLen(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGohexDecodedLen is the vm form of opGohexDecodedLen.
func vmGohexDecodedLen(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := hex.DecodedLen(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGohexDump is hex.Dump, func(data []byte) string.
// VIOLATION STRHOT-446: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohexDump(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := hex.Dump(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohexDumper is hex.Dumper, func(w io.Writer) io.WriteCloser.
func opGohexDumper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0 := hex.Dumper(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGohexEncode is hex.Encode, func(dst []byte, src []byte) int.
func opGohexEncode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := hex.Encode(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGohexEncodeToString is hex.EncodeToString, func(src []byte) string.
// VIOLATION STRHOT-447: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohexEncodeToString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := hex.EncodeToString(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohexEncodedLen is hex.EncodedLen, func(n int) int.
func opGohexEncodedLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	output0 := hex.EncodedLen(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGohexEncodedLen is the vm form of opGohexEncodedLen.
func vmGohexEncodedLen(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := hex.EncodedLen(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGohexErrLengthError is hex.ErrLength.Error, func() string.
// VIOLATION STRHOT-448: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohexErrLengthError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := hex.ErrLength.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohexInvalidByteErrorError is hex.InvalidByteError.Error, func() string.
// VIOLATION STRHOT-449: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohexInvalidByteErrorError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := hex.InvalidByteError(inputs[0].UI8Get(prgrm))
	output0 := input0.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohexNewDecoder is hex.NewDecoder, func(r io.Reader) io.Reader.
func opGohexNewDecoder(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0 := hex.NewDecoder(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGohexNewEncoder is hex.NewEncoder, func(w io.Writer) io.Writer.
func opGohexNewEncoder(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0 := hex.NewEncoder(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGohexReaderRead is io.Reader.Read, func(p []byte) (n int, err error).
func opGohexReaderRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGohexWriterWrite is io.Writer.Write, func(p []byte) (n int, err error).
func opGohexWriterWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGohexWriteCloserClose is io.WriteCloser.Close, func() error.
func opGohexWriteCloserClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.WriteCloser)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.WriteCloser)(nil))
		return
	}
	output0 := input0.Close()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGohexWriteCloserWrite is io.WriteCloser.Write, func(p []byte) (n int, err error).
func opGohexWriteCloserWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.WriteCloser)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.WriteCloser)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
