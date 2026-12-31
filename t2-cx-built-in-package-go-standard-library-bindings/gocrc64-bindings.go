package gostd

import (
	"hash"
	"hash/crc64"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gocrc64Functions are the functions of hash/crc64 that CX calls as sys/gocrc64.
func gocrc64Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gocrc64.Checksum", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGocrc64Checksum},
		{RegisteredFunctionDefinitionName: "gocrc64.MakeTable", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc64MakeTable},
		{RegisteredFunctionDefinitionName: "gocrc64.New", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc64New},
		{RegisteredFunctionDefinitionName: "gocrc64.Update", RegisteredFunctionDefinitionInputs: "ui64 i32 []ui8", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGocrc64Update},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64BlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc64Hash64BlockSize},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64Reset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGocrc64Hash64Reset},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64Size", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc64Hash64Size},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64Sum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGocrc64Hash64Sum},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64Sum64", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGocrc64Hash64Sum64},
		{RegisteredFunctionDefinitionName: "gocrc64.Hash64Write", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGocrc64Hash64Write},
		{RegisteredFunctionDefinitionName: "gocrc64.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gocrc64.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGocrc64Checksum is crc64.Checksum, func(data []byte, tab *Table) uint64.
func opGocrc64Checksum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*crc64.Table)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*crc64.Table)(nil))
		return
	}
	output0 := crc64.Checksum(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI64Set(prgrm, output0)
}

// opGocrc64MakeTable is crc64.MakeTable, func(poly uint64) *Table.
func opGocrc64MakeTable(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := crc64.MakeTable(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc64New is crc64.New, func(tab *Table) hash.Hash64.
func opGocrc64New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*crc64.Table)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*crc64.Table)(nil))
		return
	}
	output0 := crc64.New(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc64Update is crc64.Update, func(crc uint64, tab *Table, p []byte) uint64.
func opGocrc64Update(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*crc64.Table)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*crc64.Table)(nil))
		return
	}
	input2 := sliceUI8Read(prgrm, &inputs[2])
	output0 := crc64.Update(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[2], input2)
	outputs[0].UI64Set(prgrm, output0)
}

// opGocrc64Hash64BlockSize is hash.Hash64.BlockSize, func() int.
func opGocrc64Hash64BlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGocrc64Hash64Reset is hash.Hash64.Reset, func().
func opGocrc64Hash64Reset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	input0.Reset()
}

// opGocrc64Hash64Size is hash.Hash64.Size, func() int.
func opGocrc64Hash64Size(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGocrc64Hash64Sum is hash.Hash64.Sum, func(b []byte) []byte.
func opGocrc64Hash64Sum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.Sum(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGocrc64Hash64Sum64 is hash.Hash64.Sum64, func() uint64.
func opGocrc64Hash64Sum64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	output0 := input0.Sum64()
	outputs[0].UI64Set(prgrm, output0)
}

// opGocrc64Hash64Write is hash.Hash64.Write, func(p []byte) (n int, err error).
func opGocrc64Hash64Write(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash64)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash64)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
