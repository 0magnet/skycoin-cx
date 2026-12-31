package gostd

import (
	"crypto/md5"
	"hash"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gomd5Functions are the functions of crypto/md5 that CX calls as sys/gomd5.
func gomd5Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gomd5.New", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGomd5New},
		{RegisteredFunctionDefinitionName: "gomd5.Sum", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGomd5Sum},
		{RegisteredFunctionDefinitionName: "gomd5.HashBlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGomd5HashBlockSize},
		{RegisteredFunctionDefinitionName: "gomd5.HashReset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGomd5HashReset},
		{RegisteredFunctionDefinitionName: "gomd5.HashSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGomd5HashSize},
		{RegisteredFunctionDefinitionName: "gomd5.HashSum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGomd5HashSum},
		{RegisteredFunctionDefinitionName: "gomd5.HashWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGomd5HashWrite},
		{RegisteredFunctionDefinitionName: "gomd5.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gomd5.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGomd5New is md5.New, func() hash.Hash.
func opGomd5New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := md5.New()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGomd5Sum is md5.Sum, func(data []byte) [16]byte.
func opGomd5Sum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := md5.Sum(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGomd5HashBlockSize is hash.Hash.BlockSize, func() int.
func opGomd5HashBlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGomd5HashReset is hash.Hash.Reset, func().
func opGomd5HashReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	input0.Reset()
}

// opGomd5HashSize is hash.Hash.Size, func() int.
func opGomd5HashSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGomd5HashSum is hash.Hash.Sum, func(b []byte) []byte.
func opGomd5HashSum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0 := input0.Sum(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGomd5HashWrite is hash.Hash.Write, func(p []byte) (n int, err error).
func opGomd5HashWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	input1 := sliceUI8Read(prgrm, &inputs[1])
	output0, output1 := input0.Write(input1)
	sliceUI8WriteBack(prgrm, &inputs[1], input1)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}
