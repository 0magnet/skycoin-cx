package gostd

import (
	"io"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// goioFunctions are the functions of io that CX calls as sys/goio.
func goioFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "goio.Copy", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGoioCopy},
		{RegisteredFunctionDefinitionName: "goio.CopyBuffer", RegisteredFunctionDefinitionInputs: "i32 i32 []ui8", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGoioCopyBuffer},
		{RegisteredFunctionDefinitionName: "goio.CopyN", RegisteredFunctionDefinitionInputs: "i32 i32 i64", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGoioCopyN},
		{RegisteredFunctionDefinitionName: "goio.Discard", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoioDiscard},
		{RegisteredFunctionDefinitionName: "goio.DiscardWrite", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioDiscardWrite},
		{RegisteredFunctionDefinitionName: "goio.EOFError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioEOFError},
		{RegisteredFunctionDefinitionName: "goio.ErrClosedPipeError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioErrClosedPipeError},
		{RegisteredFunctionDefinitionName: "goio.ErrNoProgressError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioErrNoProgressError},
		{RegisteredFunctionDefinitionName: "goio.ErrShortBufferError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioErrShortBufferError},
		{RegisteredFunctionDefinitionName: "goio.ErrShortWriteError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioErrShortWriteError},
		{RegisteredFunctionDefinitionName: "goio.ErrUnexpectedEOFError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGoioErrUnexpectedEOFError},
		{RegisteredFunctionDefinitionName: "goio.LimitReader", RegisteredFunctionDefinitionInputs: "i32 i64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoioLimitReader},
		{RegisteredFunctionDefinitionName: "goio.ReadAll", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGoioReadAll},
		{RegisteredFunctionDefinitionName: "goio.ReadAtLeast", RegisteredFunctionDefinitionInputs: "i32 []ui8 i32", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioReadAtLeast},
		{RegisteredFunctionDefinitionName: "goio.ReadFull", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioReadFull},
		{RegisteredFunctionDefinitionName: "goio.TeeReader", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoioTeeReader},
		{RegisteredFunctionDefinitionName: "goio.WriteString", RegisteredFunctionDefinitionInputs: "i32 str", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioWriteString},
		{RegisteredFunctionDefinitionName: "goio.ReaderRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioReaderRead},
		{RegisteredFunctionDefinitionName: "goio.WriterWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoioWriterWrite},
		{RegisteredFunctionDefinitionName: "goio.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "goio.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGoioCopy is io.Copy, func(dst Writer, src Reader) (written int64, err error).
func opGoioCopy(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Reader)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0, output1 := io.Copy(input0, input1)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioCopyBuffer is io.CopyBuffer, func(dst Writer, src Reader, buf []byte) (written int64, err error).
func opGoioCopyBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Reader)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input2 := sliceUI8Read(prgrm, &inputs[2])
	output0, output1 := io.CopyBuffer(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[2], input2)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioCopyN is io.CopyN, func(dst Writer, src Reader, n int64) (written int64, err error).
func opGoioCopyN(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Reader)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input2 := inputs[2].I64Get(prgrm)
	output0, output1 := io.CopyN(input0, input1, input2)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioDiscard is io.Discard, the variable, as a new reference.
func opGoioDiscard(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.Discard
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGoioDiscardWrite is io.Discard.Write, func(p []byte) (n int, err error).
func opGoioDiscardWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0, output1 := io.Discard.Write(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioEOFError is io.EOF.Error, func() string.
// VIOLATION STRHOT-546: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioEOFError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.EOF.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioErrClosedPipeError is io.ErrClosedPipe.Error, func() string.
// VIOLATION STRHOT-547: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioErrClosedPipeError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.ErrClosedPipe.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioErrNoProgressError is io.ErrNoProgress.Error, func() string.
// VIOLATION STRHOT-548: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioErrNoProgressError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.ErrNoProgress.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioErrShortBufferError is io.ErrShortBuffer.Error, func() string.
// VIOLATION STRHOT-549: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioErrShortBufferError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.ErrShortBuffer.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioErrShortWriteError is io.ErrShortWrite.Error, func() string.
// VIOLATION STRHOT-550: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioErrShortWriteError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.ErrShortWrite.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioErrUnexpectedEOFError is io.ErrUnexpectedEOF.Error, func() string.
// VIOLATION STRHOT-551: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioErrUnexpectedEOFError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := io.ErrUnexpectedEOF.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGoioLimitReader is io.LimitReader, func(r Reader, n int64) Reader.
func opGoioLimitReader(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input1 := inputs[1].I64Get(prgrm)
	output0 := io.LimitReader(input0, input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGoioReadAll is io.ReadAll, func(r Reader) ([]byte, error).
func opGoioReadAll(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0, output1 := io.ReadAll(input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioReadAtLeast is io.ReadAtLeast, func(r Reader, buf []byte, min int) (n int, err error).
func opGoioReadAtLeast(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := int(inputs[2].I32Get(prgrm))
	output0, output1 := io.ReadAtLeast(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioReadFull is io.ReadFull, func(r Reader, buf []byte) (n int, err error).
func opGoioReadFull(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := io.ReadFull(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioTeeReader is io.TeeReader, func(r Reader, w Writer) Reader.
func opGoioTeeReader(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Writer)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0 := io.TeeReader(input0, input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGoioWriteString is io.WriteString, func(w Writer, s string) (n int, err error).
// VIOLATION STRHOT-552: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoioWriteString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0, output1 := io.WriteString(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGoioReaderRead is Reader.Read, func(p []byte) (n int, err error).
func opGoioReaderRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGoioWriterWrite is Writer.Write, func(p []byte) (n int, err error).
func opGoioWriterWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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
