package gostd

import (
	"crypto/sha512"
	"hash"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gosha512Functions are the functions of crypto/sha512 that CX calls as sys/gosha512.
func gosha512Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gosha512.New", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512New},
		{RegisteredFunctionDefinitionName: "gosha512.New384", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512New384},
		{RegisteredFunctionDefinitionName: "gosha512.New512_224", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512New512_224},
		{RegisteredFunctionDefinitionName: "gosha512.New512_256", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512New512_256},
		{RegisteredFunctionDefinitionName: "gosha512.Sum384", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha512Sum384},
		{RegisteredFunctionDefinitionName: "gosha512.Sum512", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha512Sum512},
		{RegisteredFunctionDefinitionName: "gosha512.Sum512_224", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha512Sum512_224},
		{RegisteredFunctionDefinitionName: "gosha512.Sum512_256", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha512Sum512_256},
		{RegisteredFunctionDefinitionName: "gosha512.HashBlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512HashBlockSize},
		{RegisteredFunctionDefinitionName: "gosha512.HashReset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGosha512HashReset},
		{RegisteredFunctionDefinitionName: "gosha512.HashSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha512HashSize},
		{RegisteredFunctionDefinitionName: "gosha512.HashSum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha512HashSum},
		{RegisteredFunctionDefinitionName: "gosha512.HashWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGosha512HashWrite},
		{RegisteredFunctionDefinitionName: "gosha512.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gosha512.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGosha512New is sha512.New, func() hash.Hash.
func opGosha512New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha512.New()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha512New384 is sha512.New384, func() hash.Hash.
func opGosha512New384(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha512.New384()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha512New512_224 is sha512.New512_224, func() hash.Hash.
func opGosha512New512_224(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha512.New512_224()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha512New512_256 is sha512.New512_256, func() hash.Hash.
func opGosha512New512_256(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha512.New512_256()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha512Sum384 is sha512.Sum384, func(data []byte) [48]byte.
func opGosha512Sum384(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha512.Sum384(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha512Sum512 is sha512.Sum512, func(data []byte) [64]byte.
func opGosha512Sum512(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha512.Sum512(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha512Sum512_224 is sha512.Sum512_224, func(data []byte) [28]byte.
func opGosha512Sum512_224(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha512.Sum512_224(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha512Sum512_256 is sha512.Sum512_256, func(data []byte) [32]byte.
func opGosha512Sum512_256(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha512.Sum512_256(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha512HashBlockSize is hash.Hash.BlockSize, func() int.
func opGosha512HashBlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosha512HashReset is hash.Hash.Reset, func().
func opGosha512HashReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	input0.Reset()
}

// opGosha512HashSize is hash.Hash.Size, func() int.
func opGosha512HashSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosha512HashSum is hash.Hash.Sum, func(b []byte) []byte.
func opGosha512HashSum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGosha512HashWrite is hash.Hash.Write, func(p []byte) (n int, err error).
func opGosha512HashWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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
