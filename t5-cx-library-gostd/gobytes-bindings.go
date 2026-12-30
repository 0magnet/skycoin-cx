package gostd

import (
	"bytes"
	"io"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gobytesFunctions are the functions of bytes that CX calls as sys/gobytes.
func gobytesFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gobytes.BufferAvailable", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesBufferAvailable},
		{RegisteredFunctionDefinitionName: "gobytes.BufferAvailableBuffer", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesBufferAvailableBuffer},
		{RegisteredFunctionDefinitionName: "gobytes.BufferBytes", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesBufferBytes},
		{RegisteredFunctionDefinitionName: "gobytes.BufferCap", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesBufferCap},
		{RegisteredFunctionDefinitionName: "gobytes.BufferGrow", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobytesBufferGrow},
		{RegisteredFunctionDefinitionName: "gobytes.BufferLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesBufferLen},
		{RegisteredFunctionDefinitionName: "gobytes.BufferNext", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesBufferNext},
		{RegisteredFunctionDefinitionName: "gobytes.BufferPeek", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGobytesBufferPeek},
		{RegisteredFunctionDefinitionName: "gobytes.BufferRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesBufferRead},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReadByte", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui8 str", RegisteredFunctionDefinitionRun: opGobytesBufferReadByte},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReadBytes", RegisteredFunctionDefinitionInputs: "i32 ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 str", RegisteredFunctionDefinitionRun: opGobytesBufferReadBytes},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReadFrom", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGobytesBufferReadFrom},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReadRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32 str", RegisteredFunctionDefinitionRun: opGobytesBufferReadRune},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReadString", RegisteredFunctionDefinitionInputs: "i32 ui8", RegisteredFunctionDefinitionOutputs: "str str", RegisteredFunctionDefinitionRun: opGobytesBufferReadString},
		{RegisteredFunctionDefinitionName: "gobytes.BufferReset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobytesBufferReset},
		{RegisteredFunctionDefinitionName: "gobytes.BufferString", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesBufferString},
		{RegisteredFunctionDefinitionName: "gobytes.BufferTruncate", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobytesBufferTruncate},
		{RegisteredFunctionDefinitionName: "gobytes.BufferUnreadByte", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesBufferUnreadByte},
		{RegisteredFunctionDefinitionName: "gobytes.BufferUnreadRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesBufferUnreadRune},
		{RegisteredFunctionDefinitionName: "gobytes.BufferWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesBufferWrite},
		{RegisteredFunctionDefinitionName: "gobytes.BufferWriteByte", RegisteredFunctionDefinitionInputs: "i32 ui8", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesBufferWriteByte},
		{RegisteredFunctionDefinitionName: "gobytes.BufferWriteRune", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesBufferWriteRune},
		{RegisteredFunctionDefinitionName: "gobytes.BufferWriteString", RegisteredFunctionDefinitionInputs: "i32 str", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesBufferWriteString},
		{RegisteredFunctionDefinitionName: "gobytes.BufferWriteTo", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGobytesBufferWriteTo},
		{RegisteredFunctionDefinitionName: "gobytes.Clone", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesClone},
		{RegisteredFunctionDefinitionName: "gobytes.Compare", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesCompare},
		{RegisteredFunctionDefinitionName: "gobytes.Contains", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesContains},
		{RegisteredFunctionDefinitionName: "gobytes.ContainsAny", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesContainsAny},
		{RegisteredFunctionDefinitionName: "gobytes.ContainsFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesContainsFunc},
		{RegisteredFunctionDefinitionName: "gobytes.ContainsRune", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesContainsRune},
		{RegisteredFunctionDefinitionName: "gobytes.Count", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesCount},
		{RegisteredFunctionDefinitionName: "gobytes.Cut", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 []ui8 bool", RegisteredFunctionDefinitionRun: opGobytesCut},
		{RegisteredFunctionDefinitionName: "gobytes.CutLast", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 []ui8 bool", RegisteredFunctionDefinitionRun: opGobytesCutLast},
		{RegisteredFunctionDefinitionName: "gobytes.CutPrefix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 bool", RegisteredFunctionDefinitionRun: opGobytesCutPrefix},
		{RegisteredFunctionDefinitionName: "gobytes.CutSuffix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8 bool", RegisteredFunctionDefinitionRun: opGobytesCutSuffix},
		{RegisteredFunctionDefinitionName: "gobytes.Equal", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesEqual},
		{RegisteredFunctionDefinitionName: "gobytes.EqualFold", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesEqualFold},
		{RegisteredFunctionDefinitionName: "gobytes.ErrTooLargeError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesErrTooLargeError},
		{RegisteredFunctionDefinitionName: "gobytes.Fields", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesFields},
		{RegisteredFunctionDefinitionName: "gobytes.FieldsFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesFieldsFunc},
		{RegisteredFunctionDefinitionName: "gobytes.HasPrefix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesHasPrefix},
		{RegisteredFunctionDefinitionName: "gobytes.HasSuffix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGobytesHasSuffix},
		{RegisteredFunctionDefinitionName: "gobytes.Index", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesIndex},
		{RegisteredFunctionDefinitionName: "gobytes.IndexAny", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesIndexAny},
		{RegisteredFunctionDefinitionName: "gobytes.IndexByte", RegisteredFunctionDefinitionInputs: "[]ui8 ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesIndexByte},
		{RegisteredFunctionDefinitionName: "gobytes.IndexFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesIndexFunc},
		{RegisteredFunctionDefinitionName: "gobytes.IndexRune", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesIndexRune},
		{RegisteredFunctionDefinitionName: "gobytes.Join", RegisteredFunctionDefinitionInputs: "[][]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesJoin},
		{RegisteredFunctionDefinitionName: "gobytes.LastIndex", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesLastIndex},
		{RegisteredFunctionDefinitionName: "gobytes.LastIndexAny", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesLastIndexAny},
		{RegisteredFunctionDefinitionName: "gobytes.LastIndexByte", RegisteredFunctionDefinitionInputs: "[]ui8 ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesLastIndexByte},
		{RegisteredFunctionDefinitionName: "gobytes.LastIndexFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesLastIndexFunc},
		{RegisteredFunctionDefinitionName: "gobytes.Map", RegisteredFunctionDefinitionInputs: "func(i32)(i32) []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesMap},
		{RegisteredFunctionDefinitionName: "gobytes.NewBuffer", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesNewBuffer},
		{RegisteredFunctionDefinitionName: "gobytes.NewBufferString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesNewBufferString},
		{RegisteredFunctionDefinitionName: "gobytes.NewReader", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesNewReader},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobytesReaderLen},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderRead", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesReaderRead},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderReadAt", RegisteredFunctionDefinitionInputs: "i32 []ui8 i64", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesReaderReadAt},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderReadByte", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui8 str", RegisteredFunctionDefinitionRun: opGobytesReaderReadByte},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderReadRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32 str", RegisteredFunctionDefinitionRun: opGobytesReaderReadRune},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderReset", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGobytesReaderReset},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderSeek", RegisteredFunctionDefinitionInputs: "i32 i64 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGobytesReaderSeek},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i64", RegisteredFunctionDefinitionRun: opGobytesReaderSize},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderUnreadByte", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesReaderUnreadByte},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderUnreadRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGobytesReaderUnreadRune},
		{RegisteredFunctionDefinitionName: "gobytes.ReaderWriteTo", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGobytesReaderWriteTo},
		{RegisteredFunctionDefinitionName: "gobytes.Repeat", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesRepeat},
		{RegisteredFunctionDefinitionName: "gobytes.Replace", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8 []ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesReplace},
		{RegisteredFunctionDefinitionName: "gobytes.ReplaceAll", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesReplaceAll},
		{RegisteredFunctionDefinitionName: "gobytes.Runes", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]i32", RegisteredFunctionDefinitionRun: opGobytesRunes},
		{RegisteredFunctionDefinitionName: "gobytes.Split", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesSplit},
		{RegisteredFunctionDefinitionName: "gobytes.SplitAfter", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesSplitAfter},
		{RegisteredFunctionDefinitionName: "gobytes.SplitAfterN", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8 i32", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesSplitAfterN},
		{RegisteredFunctionDefinitionName: "gobytes.SplitN", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8 i32", RegisteredFunctionDefinitionOutputs: "[][]ui8", RegisteredFunctionDefinitionRun: opGobytesSplitN},
		{RegisteredFunctionDefinitionName: "gobytes.Title", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTitle},
		{RegisteredFunctionDefinitionName: "gobytes.ToLower", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesToLower},
		{RegisteredFunctionDefinitionName: "gobytes.ToTitle", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesToTitle},
		{RegisteredFunctionDefinitionName: "gobytes.ToUpper", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesToUpper},
		{RegisteredFunctionDefinitionName: "gobytes.ToValidUTF8", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesToValidUTF8},
		{RegisteredFunctionDefinitionName: "gobytes.Trim", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrim},
		{RegisteredFunctionDefinitionName: "gobytes.TrimFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimFunc},
		{RegisteredFunctionDefinitionName: "gobytes.TrimLeft", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimLeft},
		{RegisteredFunctionDefinitionName: "gobytes.TrimLeftFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimLeftFunc},
		{RegisteredFunctionDefinitionName: "gobytes.TrimPrefix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimPrefix},
		{RegisteredFunctionDefinitionName: "gobytes.TrimRight", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimRight},
		{RegisteredFunctionDefinitionName: "gobytes.TrimRightFunc", RegisteredFunctionDefinitionInputs: "[]ui8 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimRightFunc},
		{RegisteredFunctionDefinitionName: "gobytes.TrimSpace", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimSpace},
		{RegisteredFunctionDefinitionName: "gobytes.TrimSuffix", RegisteredFunctionDefinitionInputs: "[]ui8 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGobytesTrimSuffix},
		{RegisteredFunctionDefinitionName: "gobytes.WriterWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGobytesWriterWrite},
		{RegisteredFunctionDefinitionName: "gobytes.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gobytes.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGobytesBufferAvailable is bytes.Buffer.Available, func() int.
func opGobytesBufferAvailable(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.Available()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesBufferAvailableBuffer is bytes.Buffer.AvailableBuffer, func() []byte.
func opGobytesBufferAvailableBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.AvailableBuffer()
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesBufferBytes is bytes.Buffer.Bytes, func() []byte.
func opGobytesBufferBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.Bytes()
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesBufferCap is bytes.Buffer.Cap, func() int.
func opGobytesBufferCap(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.Cap()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesBufferGrow is bytes.Buffer.Grow, func(n int).
func opGobytesBufferGrow(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	input0.Grow(input1)
}

// opGobytesBufferLen is bytes.Buffer.Len, func() int.
func opGobytesBufferLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.Len()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesBufferNext is bytes.Buffer.Next, func(n int) []byte.
func opGobytesBufferNext(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := input0.Next(input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesBufferPeek is bytes.Buffer.Peek, func(n int) ([]byte, error).
func opGobytesBufferPeek(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	output0, output1 := input0.Peek(input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferRead is bytes.Buffer.Read, func(p []byte) (n int, err error).
func opGobytesBufferRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Read(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferReadByte is bytes.Buffer.ReadByte, func() (byte, error).
func opGobytesBufferReadByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0, output1 := input0.ReadByte()
	outputs[0].UI8Set(prgrm, uint8(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferReadBytes is bytes.Buffer.ReadBytes, func(delim byte) (line []byte, err error).
func opGobytesBufferReadBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0, output1 := input0.ReadBytes(input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferReadFrom is bytes.Buffer.ReadFrom, func(r io.Reader) (n int64, err error).
func opGobytesBufferReadFrom(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Reader)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Reader)(nil))
		return
	}
	output0, output1 := input0.ReadFrom(input1)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferReadRune is bytes.Buffer.ReadRune, func() (r rune, size int, err error).
func opGobytesBufferReadRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0, output1, output2 := input0.ReadRune()
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
	errorOutput(prgrm, &outputs[2], output2)
}

// opGobytesBufferReadString is bytes.Buffer.ReadString, func(delim byte) (line string, err error).
// VIOLATION STRHOT-482: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesBufferReadString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0, output1 := input0.ReadString(input1)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferReset is bytes.Buffer.Reset, func().
func opGobytesBufferReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input0.Reset()
}

// opGobytesBufferString is bytes.Buffer.String, func() string.
// VIOLATION STRHOT-483: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesBufferString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.String()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobytesBufferTruncate is bytes.Buffer.Truncate, func(n int).
func opGobytesBufferTruncate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := int(inputs[1].I32Get(prgrm))
	input0.Truncate(input1)
}

// opGobytesBufferUnreadByte is bytes.Buffer.UnreadByte, func() error.
func opGobytesBufferUnreadByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.UnreadByte()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGobytesBufferUnreadRune is bytes.Buffer.UnreadRune, func() error.
func opGobytesBufferUnreadRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	output0 := input0.UnreadRune()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGobytesBufferWrite is bytes.Buffer.Write, func(p []byte) (n int, err error).
func opGobytesBufferWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferWriteByte is bytes.Buffer.WriteByte, func(c byte) error.
func opGobytesBufferWriteByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0 := input0.WriteByte(input1)
	errorOutput(prgrm, &outputs[0], output0)
}

// opGobytesBufferWriteRune is bytes.Buffer.WriteRune, func(r rune) (n int, err error).
func opGobytesBufferWriteRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := rune(inputs[1].I32Get(prgrm))
	output0, output1 := input0.WriteRune(input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferWriteString is bytes.Buffer.WriteString, func(s string) (n int, err error).
// VIOLATION STRHOT-484: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesBufferWriteString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0, output1 := input0.WriteString(input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesBufferWriteTo is bytes.Buffer.WriteTo, func(w io.Writer) (n int64, err error).
func opGobytesBufferWriteTo(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Buffer)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Buffer)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Writer)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0, output1 := input0.WriteTo(input1)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesClone is bytes.Clone, func(b []byte) []byte.
func opGobytesClone(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.Clone(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesCompare is bytes.Compare, func(a []byte, b []byte) int.
func opGobytesCompare(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Compare(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesContains is bytes.Contains, func(b []byte, subslice []byte) bool.
func opGobytesContains(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Contains(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesContainsAny is bytes.ContainsAny, func(b []byte, chars string) bool.
// VIOLATION STRHOT-438: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesContainsAny(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.ContainsAny(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesContainsFunc is bytes.ContainsFunc, func(b []byte, f func(rune) bool) bool.
func opGobytesContainsFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.ContainsFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesContainsRune is bytes.ContainsRune, func(b []byte, r rune) bool.
func opGobytesContainsRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := bytes.ContainsRune(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesCount is bytes.Count, func(s []byte, sep []byte) int.
func opGobytesCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Count(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesCut is bytes.Cut, func(s []byte, sep []byte) (before []byte, after []byte, found bool).
func opGobytesCut(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1, output2 := bytes.Cut(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	sliceUI8Output(prgrm, &outputs[1], output1)
	outputs[2].BoolSet(prgrm, output2)
}

// opGobytesCutLast is bytes.CutLast, func(s []byte, sep []byte) (before []byte, after []byte, found bool).
func opGobytesCutLast(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1, output2 := bytes.CutLast(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	sliceUI8Output(prgrm, &outputs[1], output1)
	outputs[2].BoolSet(prgrm, output2)
}

// opGobytesCutPrefix is bytes.CutPrefix, func(s []byte, prefix []byte) (after []byte, found bool).
func opGobytesCutPrefix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := bytes.CutPrefix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	outputs[1].BoolSet(prgrm, output1)
}

// opGobytesCutSuffix is bytes.CutSuffix, func(s []byte, suffix []byte) (before []byte, found bool).
func opGobytesCutSuffix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := bytes.CutSuffix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
	outputs[1].BoolSet(prgrm, output1)
}

// opGobytesEqual is bytes.Equal, func(a []byte, b []byte) bool.
func opGobytesEqual(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Equal(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesEqualFold is bytes.EqualFold, func(s []byte, t []byte) bool.
func opGobytesEqualFold(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.EqualFold(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesErrTooLargeError is bytes.ErrTooLarge.Error, func() string.
// VIOLATION STRHOT-439: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesErrTooLargeError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := bytes.ErrTooLarge.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGobytesFields is bytes.Fields, func(s []byte) [][]byte.
func opGobytesFields(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.Fields(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesFieldsFunc is bytes.FieldsFunc, func(s []byte, f func(rune) bool) [][]byte.
func opGobytesFieldsFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.FieldsFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesHasPrefix is bytes.HasPrefix, func(s []byte, prefix []byte) bool.
func opGobytesHasPrefix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.HasPrefix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesHasSuffix is bytes.HasSuffix, func(s []byte, suffix []byte) bool.
func opGobytesHasSuffix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.HasSuffix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].BoolSet(prgrm, output0)
}

// opGobytesIndex is bytes.Index, func(s []byte, sep []byte) int.
func opGobytesIndex(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Index(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesIndexAny is bytes.IndexAny, func(s []byte, chars string) int.
// VIOLATION STRHOT-440: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesIndexAny(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.IndexAny(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesIndexByte is bytes.IndexByte, func(b []byte, c byte) int.
func opGobytesIndexByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0 := bytes.IndexByte(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesIndexFunc is bytes.IndexFunc, func(s []byte, f func(r rune) bool) int.
func opGobytesIndexFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.IndexFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesIndexRune is bytes.IndexRune, func(s []byte, r rune) int.
func opGobytesIndexRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := bytes.IndexRune(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesJoin is bytes.Join, func(s [][]byte, sep []byte) []byte.
func opGobytesJoin(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8SliceRead(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Join(input0, input1)
	sliceUI8SliceWriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesLastIndex is bytes.LastIndex, func(s []byte, sep []byte) int.
func opGobytesLastIndex(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.LastIndex(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesLastIndexAny is bytes.LastIndexAny, func(s []byte, chars string) int.
// VIOLATION STRHOT-441: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesLastIndexAny(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.LastIndexAny(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesLastIndexByte is bytes.LastIndexByte, func(s []byte, c byte) int.
func opGobytesLastIndexByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0 := bytes.LastIndexByte(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesLastIndexFunc is bytes.LastIndexFunc, func(s []byte, f func(r rune) bool) int.
func opGobytesLastIndexFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.LastIndexFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesMap is bytes.Map, func(mapping func(r rune) rune, s []byte) []byte.
func opGobytesMap(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	functionValue0 := inputs[0].I64Get(prgrm)
	input0 := func(parameter0 rune) rune {
		results := functionValueCall(prgrm, functionValue0, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return rune(valuetypes.I32Read(results.functionValueResult(), 0))
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Map(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesNewBuffer is bytes.NewBuffer, func(buf []byte) *Buffer.
func opGobytesNewBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.NewBuffer(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGobytesNewBufferString is bytes.NewBufferString, func(s string) *Buffer.
// VIOLATION STRHOT-485: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesNewBufferString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := bytes.NewBufferString(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGobytesNewReader is bytes.NewReader, func(b []byte) *Reader.
func opGobytesNewReader(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.NewReader(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGobytesReaderLen is bytes.Reader.Len, func() int.
func opGobytesReaderLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0 := input0.Len()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGobytesReaderRead is bytes.Reader.Read, func(b []byte) (n int, err error).
func opGobytesReaderRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Read(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesReaderReadAt is bytes.Reader.ReadAt, func(b []byte, off int64) (n int, err error).
func opGobytesReaderReadAt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := inputs[2].I64Get(prgrm)
	output0, output1 := input0.ReadAt(input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesReaderReadByte is bytes.Reader.ReadByte, func() (byte, error).
func opGobytesReaderReadByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0, output1 := input0.ReadByte()
	outputs[0].UI8Set(prgrm, uint8(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesReaderReadRune is bytes.Reader.ReadRune, func() (ch rune, size int, err error).
func opGobytesReaderReadRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0, output1, output2 := input0.ReadRune()
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
	errorOutput(prgrm, &outputs[2], output2)
}

// opGobytesReaderReset is bytes.Reader.Reset, func(b []byte).
func opGobytesReaderReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input0.Reset(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
}

// opGobytesReaderSeek is bytes.Reader.Seek, func(offset int64, whence int) (int64, error).
func opGobytesReaderSeek(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	input1 := inputs[1].I64Get(prgrm)
	input2 := int(inputs[2].I32Get(prgrm))
	output0, output1 := input0.Seek(input1, input2)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesReaderSize is bytes.Reader.Size, func() int64.
func opGobytesReaderSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I64Set(prgrm, output0)
}

// opGobytesReaderUnreadByte is bytes.Reader.UnreadByte, func() error.
func opGobytesReaderUnreadByte(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0 := input0.UnreadByte()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGobytesReaderUnreadRune is bytes.Reader.UnreadRune, func() error.
func opGobytesReaderUnreadRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	output0 := input0.UnreadRune()
	errorOutput(prgrm, &outputs[0], output0)
}

// opGobytesReaderWriteTo is bytes.Reader.WriteTo, func(w io.Writer) (n int64, err error).
func opGobytesReaderWriteTo(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*bytes.Reader)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*bytes.Reader)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(io.Writer)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*io.Writer)(nil))
		return
	}
	output0, output1 := input0.WriteTo(input1)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGobytesRepeat is bytes.Repeat, func(b []byte, count int) []byte.
func opGobytesRepeat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bytes.Repeat(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesReplace is bytes.Replace, func(s []byte, old []byte, new []byte, n int) []byte.
func opGobytesReplace(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := sliceUI8Read(prgrm, &inputs[2])
	input3 := int(inputs[3].I32Get(prgrm))
	output0 := bytes.Replace(input0, input1, input2, input3)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8WriteBack(prgrm, &inputs[2], input2)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesReplaceAll is bytes.ReplaceAll, func(s []byte, old []byte, new []byte) []byte.
func opGobytesReplaceAll(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := sliceUI8Read(prgrm, &inputs[2])
	output0 := bytes.ReplaceAll(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8WriteBack(prgrm, &inputs[2], input2)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesRunes is bytes.Runes, func(s []byte) []rune.
func opGobytesRunes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.Runes(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceI32Output(prgrm, &outputs[0], output0)
}

// opGobytesSplit is bytes.Split, func(s []byte, sep []byte) [][]byte.
func opGobytesSplit(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.Split(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesSplitAfter is bytes.SplitAfter, func(s []byte, sep []byte) [][]byte.
func opGobytesSplitAfter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.SplitAfter(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesSplitAfterN is bytes.SplitAfterN, func(s []byte, sep []byte, n int) [][]byte.
func opGobytesSplitAfterN(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := int(inputs[2].I32Get(prgrm))
	output0 := bytes.SplitAfterN(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesSplitN is bytes.SplitN, func(s []byte, sep []byte, n int) [][]byte.
func opGobytesSplitN(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	input2 := int(inputs[2].I32Get(prgrm))
	output0 := bytes.SplitN(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8SliceOutput(prgrm, &outputs[0], output0)
}

// opGobytesTitle is bytes.Title, func(s []byte) []byte.
func opGobytesTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.Title(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesToLower is bytes.ToLower, func(s []byte) []byte.
func opGobytesToLower(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.ToLower(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesToTitle is bytes.ToTitle, func(s []byte) []byte.
func opGobytesToTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.ToTitle(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesToUpper is bytes.ToUpper, func(s []byte) []byte.
func opGobytesToUpper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.ToUpper(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesToValidUTF8 is bytes.ToValidUTF8, func(s []byte, replacement []byte) []byte.
func opGobytesToValidUTF8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.ToValidUTF8(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrim is bytes.Trim, func(s []byte, cutset string) []byte.
// VIOLATION STRHOT-442: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesTrim(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.Trim(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimFunc is bytes.TrimFunc, func(s []byte, f func(r rune) bool) []byte.
func opGobytesTrimFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.TrimFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimLeft is bytes.TrimLeft, func(s []byte, cutset string) []byte.
// VIOLATION STRHOT-443: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesTrimLeft(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.TrimLeft(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimLeftFunc is bytes.TrimLeftFunc, func(s []byte, f func(r rune) bool) []byte.
func opGobytesTrimLeftFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.TrimLeftFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimPrefix is bytes.TrimPrefix, func(s []byte, prefix []byte) []byte.
func opGobytesTrimPrefix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.TrimPrefix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimRight is bytes.TrimRight, func(s []byte, cutset string) []byte.
// VIOLATION STRHOT-444: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGobytesTrimRight(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := bytes.TrimRight(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimRightFunc is bytes.TrimRightFunc, func(s []byte, f func(r rune) bool) []byte.
func opGobytesTrimRightFunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 rune) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := bytes.TrimRightFunc(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimSpace is bytes.TrimSpace, func(s []byte) []byte.
func opGobytesTrimSpace(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := bytes.TrimSpace(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesTrimSuffix is bytes.TrimSuffix, func(s []byte, suffix []byte) []byte.
func opGobytesTrimSuffix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := bytes.TrimSuffix(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGobytesWriterWrite is io.Writer.Write, func(p []byte) (n int, err error).
func opGobytesWriterWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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
