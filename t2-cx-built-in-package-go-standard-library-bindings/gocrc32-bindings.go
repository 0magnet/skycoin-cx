package gostd

import (
	"hash"
	"hash/crc32"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gocrc32Functions are the functions of hash/crc32 that CX calls as sys/gocrc32.
func gocrc32Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gocrc32.Checksum", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGocrc32Checksum},
		{RegisteredFunctionDefinitionName: "gocrc32.ChecksumIEEE", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGocrc32ChecksumIEEE},
		{RegisteredFunctionDefinitionName: "gocrc32.IEEETable", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32IEEETable},
		{RegisteredFunctionDefinitionName: "gocrc32.MakeTable", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32MakeTable},
		{RegisteredFunctionDefinitionName: "gocrc32.New", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32New},
		{RegisteredFunctionDefinitionName: "gocrc32.NewIEEE", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32NewIEEE},
		{RegisteredFunctionDefinitionName: "gocrc32.Update", RegisteredFunctionDefinitionInputs: "ui32 i32 []ui8", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGocrc32Update},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32BlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32Hash32BlockSize},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32Reset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGocrc32Hash32Reset},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32Size", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGocrc32Hash32Size},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32Sum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGocrc32Hash32Sum},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32Sum32", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGocrc32Hash32Sum32},
		{RegisteredFunctionDefinitionName: "gocrc32.Hash32Write", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGocrc32Hash32Write},
		{RegisteredFunctionDefinitionName: "gocrc32.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gocrc32.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGocrc32Checksum is crc32.Checksum, func(data []byte, tab *Table) uint32.
func opGocrc32Checksum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*crc32.Table)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*crc32.Table)(nil))
		return
	}
	output0 := crc32.Checksum(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI32Set(prgrm, output0)
}

// opGocrc32ChecksumIEEE is crc32.ChecksumIEEE, func(data []byte) uint32.
func opGocrc32ChecksumIEEE(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := crc32.ChecksumIEEE(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].UI32Set(prgrm, output0)
}

// opGocrc32IEEETable is crc32.IEEETable, the variable, as a new reference.
func opGocrc32IEEETable(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := crc32.IEEETable
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc32MakeTable is crc32.MakeTable, func(poly uint32) *Table.
func opGocrc32MakeTable(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := crc32.MakeTable(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc32New is crc32.New, func(tab *Table) hash.Hash32.
func opGocrc32New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*crc32.Table)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*crc32.Table)(nil))
		return
	}
	output0 := crc32.New(input0)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc32NewIEEE is crc32.NewIEEE, func() hash.Hash32.
func opGocrc32NewIEEE(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := crc32.NewIEEE()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGocrc32Update is crc32.Update, func(crc uint32, tab *Table, p []byte) uint32.
func opGocrc32Update(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*crc32.Table)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*crc32.Table)(nil))
		return
	}
	input2 := sliceUI8Read(prgrm, &inputs[2])
	output0 := crc32.Update(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[2], input2)
	outputs[0].UI32Set(prgrm, output0)
}

// opGocrc32Hash32BlockSize is hash.Hash32.BlockSize, func() int.
func opGocrc32Hash32BlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGocrc32Hash32Reset is hash.Hash32.Reset, func().
func opGocrc32Hash32Reset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	input0.Reset()
}

// opGocrc32Hash32Size is hash.Hash32.Size, func() int.
func opGocrc32Hash32Size(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGocrc32Hash32Sum is hash.Hash32.Sum, func(b []byte) []byte.
func opGocrc32Hash32Sum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGocrc32Hash32Sum32 is hash.Hash32.Sum32, func() uint32.
func opGocrc32Hash32Sum32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash32)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash32)(nil))
		return
	}
	output0 := input0.Sum32()
	outputs[0].UI32Set(prgrm, output0)
}

// opGocrc32Hash32Write is hash.Hash32.Write, func(p []byte) (n int, err error).
func opGocrc32Hash32Write(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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
