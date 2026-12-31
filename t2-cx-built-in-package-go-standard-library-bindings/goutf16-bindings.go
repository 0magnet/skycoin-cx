package gostd

import (
	"unicode/utf16"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// goutf16Functions are the functions of unicode/utf16 that CX calls as sys/goutf16.
func goutf16Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "goutf16.AppendRune", RegisteredFunctionDefinitionInputs: "[]ui16 i32", RegisteredFunctionDefinitionOutputs: "[]ui16", RegisteredFunctionDefinitionRun: opGoutf16AppendRune},
		{RegisteredFunctionDefinitionName: "goutf16.Decode", RegisteredFunctionDefinitionInputs: "[]ui16", RegisteredFunctionDefinitionOutputs: "[]i32", RegisteredFunctionDefinitionRun: opGoutf16Decode},
		{RegisteredFunctionDefinitionName: "goutf16.DecodeRune", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf16DecodeRune, RegisteredFunctionDefinitionVmRun: vmGoutf16DecodeRune},
		{RegisteredFunctionDefinitionName: "goutf16.Encode", RegisteredFunctionDefinitionInputs: "[]i32", RegisteredFunctionDefinitionOutputs: "[]ui16", RegisteredFunctionDefinitionRun: opGoutf16Encode},
		{RegisteredFunctionDefinitionName: "goutf16.EncodeRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGoutf16EncodeRune, RegisteredFunctionDefinitionVmRun: vmGoutf16EncodeRune},
		{RegisteredFunctionDefinitionName: "goutf16.IsSurrogate", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf16IsSurrogate, RegisteredFunctionDefinitionVmRun: vmGoutf16IsSurrogate},
		{RegisteredFunctionDefinitionName: "goutf16.RuneLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf16RuneLen, RegisteredFunctionDefinitionVmRun: vmGoutf16RuneLen},
	}
}

// opGoutf16AppendRune is utf16.AppendRune, func(a []uint16, r rune) []uint16.
func opGoutf16AppendRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI16Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := utf16.AppendRune(input0, input1)
	sliceUI16WriteBack(prgrm, &inputs[0], input0)
	sliceUI16Output(prgrm, &outputs[0], output0)
}

// opGoutf16Decode is utf16.Decode, func(s []uint16) []rune.
func opGoutf16Decode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI16Read(prgrm, &inputs[0])
	output0 := utf16.Decode(input0)
	sliceUI16WriteBack(prgrm, &inputs[0], input0)
	sliceI32Output(prgrm, &outputs[0], output0)
}

// opGoutf16DecodeRune is utf16.DecodeRune, func(r1 rune, r2 rune) rune.
func opGoutf16DecodeRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := utf16.DecodeRune(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGoutf16DecodeRune is the vm form of opGoutf16DecodeRune.
func vmGoutf16DecodeRune(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+4)))
	output0 := utf16.DecodeRune(input0, input1)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGoutf16Encode is utf16.Encode, func(s []rune) []uint16.
func opGoutf16Encode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceI32Read(prgrm, &inputs[0])
	output0 := utf16.Encode(input0)
	sliceI32WriteBack(prgrm, &inputs[0], input0)
	sliceUI16Output(prgrm, &outputs[0], output0)
}

// opGoutf16EncodeRune is utf16.EncodeRune, func(r rune) (r1 rune, r2 rune).
func opGoutf16EncodeRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0, output1 := utf16.EncodeRune(input0)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// vmGoutf16EncodeRune is the vm form of opGoutf16EncodeRune.
func vmGoutf16EncodeRune(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0, output1 := utf16.EncodeRune(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output1))
}

// opGoutf16IsSurrogate is utf16.IsSurrogate, func(r rune) bool.
func opGoutf16IsSurrogate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := utf16.IsSurrogate(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGoutf16IsSurrogate is the vm form of opGoutf16IsSurrogate.
func vmGoutf16IsSurrogate(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := utf16.IsSurrogate(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGoutf16RuneLen is utf16.RuneLen, func(r rune) int.
func opGoutf16RuneLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := utf16.RuneLen(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGoutf16RuneLen is the vm form of opGoutf16RuneLen.
func vmGoutf16RuneLen(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := utf16.RuneLen(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}
