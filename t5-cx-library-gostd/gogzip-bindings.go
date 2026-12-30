package gostd

import (
	"compress/gzip"
	"io"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gogzipFunctions are the functions of compress/gzip that CX calls as sys/gogzip.
func gogzipFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gogzip.ErrChecksumError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipErrChecksumError},
		{RegisteredFunctionDefinitionName: "gogzip.ErrHeaderError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipErrHeaderError},
		{RegisteredFunctionDefinitionName: "gogzip.NewReader", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGogzipNewReader},
		{RegisteredFunctionDefinitionName: "gogzip.NewWriter", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGogzipNewWriter},
		{RegisteredFunctionDefinitionName: "gogzip.NewWriterLevel", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGogzipNewWriterLevel},
		{RegisteredFunctionDefinitionName: "gogzip.ReaderClose", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipReaderClose},
		{RegisteredFunctionDefinitionName: "gogzip.ReaderMultistream", RegisteredFunctionDefinitionInputs: "i32 bool", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGogzipReaderMultistream},
		{RegisteredFunctionDefinitionName: "gogzip.ReaderRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGogzipReaderRead},
		{RegisteredFunctionDefinitionName: "gogzip.ReaderReset", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipReaderReset},
		{RegisteredFunctionDefinitionName: "gogzip.WriterClose", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipWriterClose},
		{RegisteredFunctionDefinitionName: "gogzip.WriterFlush", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGogzipWriterFlush},
		{RegisteredFunctionDefinitionName: "gogzip.WriterReset", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGogzipWriterReset},
		{RegisteredFunctionDefinitionName: "gogzip.WriterWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGogzipWriterWrite},
		{RegisteredFunctionDefinitionName: "gogzip.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gogzip.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGogzipErrChecksumError is gzip.ErrChecksum.Error, func() string.
// VIOLATION STRHOT-565: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGogzipErrChecksumError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := gzip.ErrChecksum.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGogzipErrHeaderError is gzip.ErrHeader.Error, func() string.
// VIOLATION STRHOT-566: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGogzipErrHeaderError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := gzip.ErrHeader.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGogzipNewReader is gzip.NewReader, func(r io.Reader) (*Reader, error).
func opGogzipNewReader(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0, output1 := gzip.NewReader(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGogzipNewWriter is gzip.NewWriter, func(w io.Writer) *Writer.
func opGogzipNewWriter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0 := gzip.NewWriter(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGogzipNewWriterLevel is gzip.NewWriterLevel, func(w io.Writer, level int) (*Writer, error).
func opGogzipNewWriterLevel(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(io.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	output0, output1 := gzip.NewWriterLevel(input0, input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGogzipReaderClose is gzip.Reader.Close, func() error.
func opGogzipReaderClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Reader)(nil))
		return
	}
	output0 := input0.Close()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGogzipReaderMultistream is gzip.Reader.Multistream, func(ok bool).
func opGogzipReaderMultistream(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Reader)(nil))
		return
	}
	input1 := inputs[1].BoolGet(prgrm)
	input0.Multistream(input1)
}

// opGogzipReaderRead is gzip.Reader.Read, func(p []byte) (n int, err error).
func opGogzipReaderRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Read(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGogzipReaderReset is gzip.Reader.Reset, func(r io.Reader) error.
func opGogzipReaderReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Reader)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Reader)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0 := input0.Reset(input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGogzipWriterClose is gzip.Writer.Close, func() error.
func opGogzipWriterClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Writer)(nil))
		return
	}
	output0 := input0.Close()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGogzipWriterFlush is gzip.Writer.Flush, func() error.
func opGogzipWriterFlush(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Writer)(nil))
		return
	}
	output0 := input0.Flush()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGogzipWriterReset is gzip.Writer.Reset, func(w io.Writer).
func opGogzipWriterReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Writer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Writer)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	input0.Reset(input1)
}

// opGogzipWriterWrite is gzip.Writer.Write, func(p []byte) (int, error).
func opGogzipWriterWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*gzip.Writer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*gzip.Writer)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
