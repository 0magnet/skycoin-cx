package gostd

import (
	"hash"
	"hash/adler32"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// goadler32Functions are the functions of hash/adler32 that CX calls as sys/goadler32.
func goadler32Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "goadler32.Checksum", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGoadler32Checksum},
		{RegisteredFunctionDefinitionName: "goadler32.New", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoadler32New},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32BlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoadler32Hash32BlockSize},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32Reset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGoadler32Hash32Reset},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32Size", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoadler32Hash32Size},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32Sum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGoadler32Hash32Sum},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32Sum32", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGoadler32Hash32Sum32},
		{RegisteredFunctionDefinitionName: "goadler32.Hash32Write", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGoadler32Hash32Write},
		{RegisteredFunctionDefinitionName: "goadler32.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "goadler32.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGoadler32Checksum is adler32.Checksum, func(data []byte) uint32.
func opGoadler32Checksum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := adler32.Checksum(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI32Set(prgrm, output0)
}

// opGoadler32New is adler32.New, func() hash.Hash32.
func opGoadler32New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := adler32.New()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGoadler32Hash32BlockSize is hash.Hash32.BlockSize, func() int.
func opGoadler32Hash32BlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGoadler32Hash32Reset is hash.Hash32.Reset, func().
func opGoadler32Hash32Reset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	input0.Reset()
}

// opGoadler32Hash32Size is hash.Hash32.Size, func() int.
func opGoadler32Hash32Size(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGoadler32Hash32Sum is hash.Hash32.Sum, func(b []byte) []byte.
func opGoadler32Hash32Sum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.Sum(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGoadler32Hash32Sum32 is hash.Hash32.Sum32, func() uint32.
func opGoadler32Hash32Sum32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.Sum32()
	outputs[0].UI32Set(prgrm, output0)
}

// opGoadler32Hash32Write is hash.Hash32.Write, func(p []byte) (n int, err error).
func opGoadler32Hash32Write(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
