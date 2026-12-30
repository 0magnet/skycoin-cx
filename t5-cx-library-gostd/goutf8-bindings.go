package gostd

import (
	"unicode/utf8"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// goutf8Functions are the functions of unicode/utf8 that CX calls as sys/goutf8.
func goutf8Functions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "goutf8.AppendRune", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGoutf8AppendRune},
		{RegisteredFunctionDefinitionName: "goutf8.DecodeLastRune", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGoutf8DecodeLastRune},
		{RegisteredFunctionDefinitionName: "goutf8.DecodeLastRuneInString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGoutf8DecodeLastRuneInString},
		{RegisteredFunctionDefinitionName: "goutf8.DecodeRune", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGoutf8DecodeRune},
		{RegisteredFunctionDefinitionName: "goutf8.DecodeRuneInString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32 i32", RegisteredFunctionDefinitionRun: opGoutf8DecodeRuneInString},
		{RegisteredFunctionDefinitionName: "goutf8.EncodeRune", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf8EncodeRune},
		{RegisteredFunctionDefinitionName: "goutf8.FullRune", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8FullRune},
		{RegisteredFunctionDefinitionName: "goutf8.FullRuneInString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8FullRuneInString},
		{RegisteredFunctionDefinitionName: "goutf8.RuneCount", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf8RuneCount},
		{RegisteredFunctionDefinitionName: "goutf8.RuneCountInString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf8RuneCountInString},
		{RegisteredFunctionDefinitionName: "goutf8.RuneLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGoutf8RuneLen, RegisteredFunctionDefinitionVmRun: vmGoutf8RuneLen},
		{RegisteredFunctionDefinitionName: "goutf8.RuneStart", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8RuneStart, RegisteredFunctionDefinitionVmRun: vmGoutf8RuneStart},
		{RegisteredFunctionDefinitionName: "goutf8.Valid", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8Valid},
		{RegisteredFunctionDefinitionName: "goutf8.ValidRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8ValidRune, RegisteredFunctionDefinitionVmRun: vmGoutf8ValidRune},
		{RegisteredFunctionDefinitionName: "goutf8.ValidString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGoutf8ValidString},
	}
}

// opGoutf8AppendRune is utf8.AppendRune, func(p []byte, r rune) []byte.
func opGoutf8AppendRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := utf8.AppendRune(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGoutf8DecodeLastRune is utf8.DecodeLastRune, func(p []byte) (r rune, size int).
func opGoutf8DecodeLastRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0, output1 := utf8.DecodeLastRune(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGoutf8DecodeLastRuneInString is utf8.DecodeLastRuneInString, func(s string) (r rune, size int).
// VIOLATION STRHOT-515: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoutf8DecodeLastRuneInString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := utf8.DecodeLastRuneInString(input0)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGoutf8DecodeRune is utf8.DecodeRune, func(p []byte) (r rune, size int).
func opGoutf8DecodeRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0, output1 := utf8.DecodeRune(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGoutf8DecodeRuneInString is utf8.DecodeRuneInString, func(s string) (r rune, size int).
// VIOLATION STRHOT-516: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoutf8DecodeRuneInString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := utf8.DecodeRuneInString(input0)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].I32Set(prgrm, int32(output1))
}

// opGoutf8EncodeRune is utf8.EncodeRune, func(p []byte, r rune) int.
func opGoutf8EncodeRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := utf8.EncodeRune(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGoutf8FullRune is utf8.FullRune, func(p []byte) bool.
func opGoutf8FullRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := utf8.FullRune(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGoutf8FullRuneInString is utf8.FullRuneInString, func(s string) bool.
// VIOLATION STRHOT-517: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoutf8FullRuneInString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := utf8.FullRuneInString(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGoutf8RuneCount is utf8.RuneCount, func(p []byte) int.
func opGoutf8RuneCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := utf8.RuneCount(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGoutf8RuneCountInString is utf8.RuneCountInString, func(s string) (n int).
// VIOLATION STRHOT-518: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoutf8RuneCountInString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := utf8.RuneCountInString(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGoutf8RuneLen is utf8.RuneLen, func(r rune) int.
func opGoutf8RuneLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := utf8.RuneLen(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGoutf8RuneLen is the vm form of opGoutf8RuneLen.
func vmGoutf8RuneLen(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := utf8.RuneLen(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGoutf8RuneStart is utf8.RuneStart, func(b byte) bool.
func opGoutf8RuneStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := byte(inputs[0].UI8Get(prgrm))
	output0 := utf8.RuneStart(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGoutf8RuneStart is the vm form of opGoutf8RuneStart.
func vmGoutf8RuneStart(memory []byte, block uint32) {
	input0 := byte(valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := utf8.RuneStart(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+1), output0)
}

// opGoutf8Valid is utf8.Valid, func(p []byte) bool.
func opGoutf8Valid(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	output0 := utf8.Valid(input0)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGoutf8ValidRune is utf8.ValidRune, func(r rune) bool.
func opGoutf8ValidRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := utf8.ValidRune(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGoutf8ValidRune is the vm form of opGoutf8ValidRune.
func vmGoutf8ValidRune(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := utf8.ValidRune(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGoutf8ValidString is utf8.ValidString, func(s string) bool.
// VIOLATION STRHOT-519: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGoutf8ValidString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := utf8.ValidString(input0)
	outputs[0].BoolSet(prgrm, output0)
}
