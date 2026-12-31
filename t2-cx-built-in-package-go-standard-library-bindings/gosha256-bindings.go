package gostd

import (
	"crypto/sha256"
	"hash"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gosha256Functions are the functions of crypto/sha256 that CX calls as sys/gosha256.
func gosha256Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gosha256.New", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha256New},
		{RegisteredFunctionDefinitionName: "gosha256.New224", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha256New224},
		{RegisteredFunctionDefinitionName: "gosha256.Sum224", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha256Sum224},
		{RegisteredFunctionDefinitionName: "gosha256.Sum256", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha256Sum256},
		{RegisteredFunctionDefinitionName: "gosha256.HashBlockSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha256HashBlockSize},
		{RegisteredFunctionDefinitionName: "gosha256.HashReset", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGosha256HashReset},
		{RegisteredFunctionDefinitionName: "gosha256.HashSize", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosha256HashSize},
		{RegisteredFunctionDefinitionName: "gosha256.HashSum", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGosha256HashSum},
		{RegisteredFunctionDefinitionName: "gosha256.HashWrite", RegisteredFunctionDefinitionInputs: "i32 []ui8", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGosha256HashWrite},
		{RegisteredFunctionDefinitionName: "gosha256.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "gosha256.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGosha256New is sha256.New, func() hash.Hash.
func opGosha256New(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha256.New()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha256New224 is sha256.New224, func() hash.Hash.
func opGosha256New224(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := sha256.New224()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGosha256Sum224 is sha256.Sum224, func(data []byte) [28]byte.
func opGosha256Sum224(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha256.Sum224(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha256Sum256 is sha256.Sum256, func(data []byte) [32]byte.
func opGosha256Sum256(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := sha256.Sum256(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0[:])
}

// opGosha256HashBlockSize is hash.Hash.BlockSize, func() int.
func opGosha256HashBlockSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.BlockSize()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosha256HashReset is hash.Hash.Reset, func().
func opGosha256HashReset(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	input0.Reset()
}

// opGosha256HashSize is hash.Hash.Size, func() int.
func opGosha256HashSize(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(hash.Hash)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*hash.Hash)(nil))
		return
	}
	output0 := input0.Size()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosha256HashSum is hash.Hash.Sum, func(b []byte) []byte.
func opGosha256HashSum(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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

// opGosha256HashWrite is hash.Hash.Write, func(p []byte) (n int, err error).
func opGosha256HashWrite(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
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
