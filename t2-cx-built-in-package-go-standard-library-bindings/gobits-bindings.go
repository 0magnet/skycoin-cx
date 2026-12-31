package gostd

import (
	"math/bits"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gobitsFunctions are the functions of math/bits that CX calls as sys/gobits.
func gobitsFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gobits.Add", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsAdd, RegisteredFunctionDefinitionVmRun: vmGobitsAdd},
		{RegisteredFunctionDefinitionName: "gobits.Add32", RegisteredFunctionDefinitionInputs: "ui32 ui32 ui32", RegisteredFunctionDefinitionOutputs: "ui32 ui32", RegisteredFunctionDefinitionRun: opGobitsAdd32, RegisteredFunctionDefinitionVmRun: vmGobitsAdd32},
		{RegisteredFunctionDefinitionName: "gobits.Add64", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsAdd64, RegisteredFunctionDefinitionVmRun: vmGobitsAdd64},
		{RegisteredFunctionDefinitionName: "gobits.Div", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsDiv, RegisteredFunctionDefinitionVmRun: vmGobitsDiv},
		{RegisteredFunctionDefinitionName: "gobits.Div32", RegisteredFunctionDefinitionInputs: "ui32 ui32 ui32", RegisteredFunctionDefinitionOutputs: "ui32 ui32", RegisteredFunctionDefinitionRun: opGobitsDiv32, RegisteredFunctionDefinitionVmRun: vmGobitsDiv32},
		{RegisteredFunctionDefinitionName: "gobits.Div64", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsDiv64, RegisteredFunctionDefinitionVmRun: vmGobitsDiv64},
		{RegisteredFunctionDefinitionName: "gobits.LeadingZeros", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLeadingZeros, RegisteredFunctionDefinitionVmRun: vmGobitsLeadingZeros},
		{RegisteredFunctionDefinitionName: "gobits.LeadingZeros16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLeadingZeros16, RegisteredFunctionDefinitionVmRun: vmGobitsLeadingZeros16},
		{RegisteredFunctionDefinitionName: "gobits.LeadingZeros32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLeadingZeros32, RegisteredFunctionDefinitionVmRun: vmGobitsLeadingZeros32},
		{RegisteredFunctionDefinitionName: "gobits.LeadingZeros64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLeadingZeros64, RegisteredFunctionDefinitionVmRun: vmGobitsLeadingZeros64},
		{RegisteredFunctionDefinitionName: "gobits.LeadingZeros8", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLeadingZeros8, RegisteredFunctionDefinitionVmRun: vmGobitsLeadingZeros8},
		{RegisteredFunctionDefinitionName: "gobits.Len", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLen, RegisteredFunctionDefinitionVmRun: vmGobitsLen},
		{RegisteredFunctionDefinitionName: "gobits.Len16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLen16, RegisteredFunctionDefinitionVmRun: vmGobitsLen16},
		{RegisteredFunctionDefinitionName: "gobits.Len32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLen32, RegisteredFunctionDefinitionVmRun: vmGobitsLen32},
		{RegisteredFunctionDefinitionName: "gobits.Len64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLen64, RegisteredFunctionDefinitionVmRun: vmGobitsLen64},
		{RegisteredFunctionDefinitionName: "gobits.Len8", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsLen8, RegisteredFunctionDefinitionVmRun: vmGobitsLen8},
		{RegisteredFunctionDefinitionName: "gobits.Mul", RegisteredFunctionDefinitionInputs: "ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsMul, RegisteredFunctionDefinitionVmRun: vmGobitsMul},
		{RegisteredFunctionDefinitionName: "gobits.Mul32", RegisteredFunctionDefinitionInputs: "ui32 ui32", RegisteredFunctionDefinitionOutputs: "ui32 ui32", RegisteredFunctionDefinitionRun: opGobitsMul32, RegisteredFunctionDefinitionVmRun: vmGobitsMul32},
		{RegisteredFunctionDefinitionName: "gobits.Mul64", RegisteredFunctionDefinitionInputs: "ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsMul64, RegisteredFunctionDefinitionVmRun: vmGobitsMul64},
		{RegisteredFunctionDefinitionName: "gobits.OnesCount", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsOnesCount, RegisteredFunctionDefinitionVmRun: vmGobitsOnesCount},
		{RegisteredFunctionDefinitionName: "gobits.OnesCount16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsOnesCount16, RegisteredFunctionDefinitionVmRun: vmGobitsOnesCount16},
		{RegisteredFunctionDefinitionName: "gobits.OnesCount32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsOnesCount32, RegisteredFunctionDefinitionVmRun: vmGobitsOnesCount32},
		{RegisteredFunctionDefinitionName: "gobits.OnesCount64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsOnesCount64, RegisteredFunctionDefinitionVmRun: vmGobitsOnesCount64},
		{RegisteredFunctionDefinitionName: "gobits.OnesCount8", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsOnesCount8, RegisteredFunctionDefinitionVmRun: vmGobitsOnesCount8},
		{RegisteredFunctionDefinitionName: "gobits.Rem", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsRem, RegisteredFunctionDefinitionVmRun: vmGobitsRem},
		{RegisteredFunctionDefinitionName: "gobits.Rem32", RegisteredFunctionDefinitionInputs: "ui32 ui32 ui32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobitsRem32, RegisteredFunctionDefinitionVmRun: vmGobitsRem32},
		{RegisteredFunctionDefinitionName: "gobits.Rem64", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsRem64, RegisteredFunctionDefinitionVmRun: vmGobitsRem64},
		{RegisteredFunctionDefinitionName: "gobits.Reverse", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsReverse, RegisteredFunctionDefinitionVmRun: vmGobitsReverse},
		{RegisteredFunctionDefinitionName: "gobits.Reverse16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "ui16", RegisteredFunctionDefinitionRun: opGobitsReverse16, RegisteredFunctionDefinitionVmRun: vmGobitsReverse16},
		{RegisteredFunctionDefinitionName: "gobits.Reverse32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobitsReverse32, RegisteredFunctionDefinitionVmRun: vmGobitsReverse32},
		{RegisteredFunctionDefinitionName: "gobits.Reverse64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsReverse64, RegisteredFunctionDefinitionVmRun: vmGobitsReverse64},
		{RegisteredFunctionDefinitionName: "gobits.Reverse8", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "ui8", RegisteredFunctionDefinitionRun: opGobitsReverse8, RegisteredFunctionDefinitionVmRun: vmGobitsReverse8},
		{RegisteredFunctionDefinitionName: "gobits.ReverseBytes", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsReverseBytes, RegisteredFunctionDefinitionVmRun: vmGobitsReverseBytes},
		{RegisteredFunctionDefinitionName: "gobits.ReverseBytes16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "ui16", RegisteredFunctionDefinitionRun: opGobitsReverseBytes16, RegisteredFunctionDefinitionVmRun: vmGobitsReverseBytes16},
		{RegisteredFunctionDefinitionName: "gobits.ReverseBytes32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobitsReverseBytes32, RegisteredFunctionDefinitionVmRun: vmGobitsReverseBytes32},
		{RegisteredFunctionDefinitionName: "gobits.ReverseBytes64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsReverseBytes64, RegisteredFunctionDefinitionVmRun: vmGobitsReverseBytes64},
		{RegisteredFunctionDefinitionName: "gobits.RotateLeft", RegisteredFunctionDefinitionInputs: "ui64 i32", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsRotateLeft, RegisteredFunctionDefinitionVmRun: vmGobitsRotateLeft},
		{RegisteredFunctionDefinitionName: "gobits.RotateLeft16", RegisteredFunctionDefinitionInputs: "ui16 i32", RegisteredFunctionDefinitionOutputs: "ui16", RegisteredFunctionDefinitionRun: opGobitsRotateLeft16, RegisteredFunctionDefinitionVmRun: vmGobitsRotateLeft16},
		{RegisteredFunctionDefinitionName: "gobits.RotateLeft32", RegisteredFunctionDefinitionInputs: "ui32 i32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGobitsRotateLeft32, RegisteredFunctionDefinitionVmRun: vmGobitsRotateLeft32},
		{RegisteredFunctionDefinitionName: "gobits.RotateLeft64", RegisteredFunctionDefinitionInputs: "ui64 i32", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGobitsRotateLeft64, RegisteredFunctionDefinitionVmRun: vmGobitsRotateLeft64},
		{RegisteredFunctionDefinitionName: "gobits.RotateLeft8", RegisteredFunctionDefinitionInputs: "ui8 i32", RegisteredFunctionDefinitionOutputs: "ui8", RegisteredFunctionDefinitionRun: opGobitsRotateLeft8, RegisteredFunctionDefinitionVmRun: vmGobitsRotateLeft8},
		{RegisteredFunctionDefinitionName: "gobits.Sub", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsSub, RegisteredFunctionDefinitionVmRun: vmGobitsSub},
		{RegisteredFunctionDefinitionName: "gobits.Sub32", RegisteredFunctionDefinitionInputs: "ui32 ui32 ui32", RegisteredFunctionDefinitionOutputs: "ui32 ui32", RegisteredFunctionDefinitionRun: opGobitsSub32, RegisteredFunctionDefinitionVmRun: vmGobitsSub32},
		{RegisteredFunctionDefinitionName: "gobits.Sub64", RegisteredFunctionDefinitionInputs: "ui64 ui64 ui64", RegisteredFunctionDefinitionOutputs: "ui64 ui64", RegisteredFunctionDefinitionRun: opGobitsSub64, RegisteredFunctionDefinitionVmRun: vmGobitsSub64},
		{RegisteredFunctionDefinitionName: "gobits.TrailingZeros", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsTrailingZeros, RegisteredFunctionDefinitionVmRun: vmGobitsTrailingZeros},
		{RegisteredFunctionDefinitionName: "gobits.TrailingZeros16", RegisteredFunctionDefinitionInputs: "ui16", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsTrailingZeros16, RegisteredFunctionDefinitionVmRun: vmGobitsTrailingZeros16},
		{RegisteredFunctionDefinitionName: "gobits.TrailingZeros32", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsTrailingZeros32, RegisteredFunctionDefinitionVmRun: vmGobitsTrailingZeros32},
		{RegisteredFunctionDefinitionName: "gobits.TrailingZeros64", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsTrailingZeros64, RegisteredFunctionDefinitionVmRun: vmGobitsTrailingZeros64},
		{RegisteredFunctionDefinitionName: "gobits.TrailingZeros8", RegisteredFunctionDefinitionInputs: "ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGobitsTrailingZeros8, RegisteredFunctionDefinitionVmRun: vmGobitsTrailingZeros8},
	}
}

// opGobitsAdd is bits.Add, func(x uint, y uint, carry uint) (sum uint, carryOut uint).
func opGobitsAdd(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := uint(inputs[1].UI64Get(prgrm))
	input2 := uint(inputs[2].UI64Get(prgrm))
	output0, output1 := bits.Add(input0, input1, input2)
	outputs[0].UI64Set(prgrm, uint64(output0))
	outputs[1].UI64Set(prgrm, uint64(output1))
}

// vmGobitsAdd is the vm form of opGobitsAdd.
func vmGobitsAdd(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	input2 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16)))
	output0, output1 := bits.Add(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), uint64(output0))
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), uint64(output1))
}

// opGobitsAdd32 is bits.Add32, func(x uint32, y uint32, carry uint32) (sum uint32, carryOut uint32).
func opGobitsAdd32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := inputs[1].UI32Get(prgrm)
	input2 := inputs[2].UI32Get(prgrm)
	output0, output1 := bits.Add32(input0, input1, input2)
	outputs[0].UI32Set(prgrm, output0)
	outputs[1].UI32Set(prgrm, output1)
}

// vmGobitsAdd32 is the vm form of opGobitsAdd32.
func vmGobitsAdd32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+4))
	input2 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0, output1 := bits.Add32(input0, input1, input2)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+16), output1)
}

// opGobitsAdd64 is bits.Add64, func(x uint64, y uint64, carry uint64) (sum uint64, carryOut uint64).
func opGobitsAdd64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := inputs[1].UI64Get(prgrm)
	input2 := inputs[2].UI64Get(prgrm)
	output0, output1 := bits.Add64(input0, input1, input2)
	outputs[0].UI64Set(prgrm, output0)
	outputs[1].UI64Set(prgrm, output1)
}

// vmGobitsAdd64 is the vm form of opGobitsAdd64.
func vmGobitsAdd64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8))
	input2 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16))
	output0, output1 := bits.Add64(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), output0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), output1)
}

// opGobitsDiv is bits.Div, func(hi uint, lo uint, y uint) (quo uint, rem uint).
func opGobitsDiv(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := uint(inputs[1].UI64Get(prgrm))
	input2 := uint(inputs[2].UI64Get(prgrm))
	output0, output1 := bits.Div(input0, input1, input2)
	outputs[0].UI64Set(prgrm, uint64(output0))
	outputs[1].UI64Set(prgrm, uint64(output1))
}

// vmGobitsDiv is the vm form of opGobitsDiv.
func vmGobitsDiv(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	input2 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16)))
	output0, output1 := bits.Div(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), uint64(output0))
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), uint64(output1))
}

// opGobitsDiv32 is bits.Div32, func(hi uint32, lo uint32, y uint32) (quo uint32, rem uint32).
func opGobitsDiv32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := inputs[1].UI32Get(prgrm)
	input2 := inputs[2].UI32Get(prgrm)
	output0, output1 := bits.Div32(input0, input1, input2)
	outputs[0].UI32Set(prgrm, output0)
	outputs[1].UI32Set(prgrm, output1)
}

// vmGobitsDiv32 is the vm form of opGobitsDiv32.
func vmGobitsDiv32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+4))
	input2 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0, output1 := bits.Div32(input0, input1, input2)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+16), output1)
}

// opGobitsDiv64 is bits.Div64, func(hi uint64, lo uint64, y uint64) (quo uint64, rem uint64).
func opGobitsDiv64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := inputs[1].UI64Get(prgrm)
	input2 := inputs[2].UI64Get(prgrm)
	output0, output1 := bits.Div64(input0, input1, input2)
	outputs[0].UI64Set(prgrm, output0)
	outputs[1].UI64Set(prgrm, output1)
}

// vmGobitsDiv64 is the vm form of opGobitsDiv64.
func vmGobitsDiv64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8))
	input2 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16))
	output0, output1 := bits.Div64(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), output0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), output1)
}

// opGobitsLeadingZeros is bits.LeadingZeros, func(x uint) int.
func opGobitsLeadingZeros(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.LeadingZeros(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLeadingZeros is the vm form of opGobitsLeadingZeros.
func vmGobitsLeadingZeros(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.LeadingZeros(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsLeadingZeros16 is bits.LeadingZeros16, func(x uint16) int.
func opGobitsLeadingZeros16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.LeadingZeros16(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLeadingZeros16 is the vm form of opGobitsLeadingZeros16.
func vmGobitsLeadingZeros16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.LeadingZeros16(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+2), int32(output0))
}

// opGobitsLeadingZeros32 is bits.LeadingZeros32, func(x uint32) int.
func opGobitsLeadingZeros32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.LeadingZeros32(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLeadingZeros32 is the vm form of opGobitsLeadingZeros32.
func vmGobitsLeadingZeros32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.LeadingZeros32(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGobitsLeadingZeros64 is bits.LeadingZeros64, func(x uint64) int.
func opGobitsLeadingZeros64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.LeadingZeros64(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLeadingZeros64 is the vm form of opGobitsLeadingZeros64.
func vmGobitsLeadingZeros64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.LeadingZeros64(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsLeadingZeros8 is bits.LeadingZeros8, func(x uint8) int.
func opGobitsLeadingZeros8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	output0 := bits.LeadingZeros8(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLeadingZeros8 is the vm form of opGobitsLeadingZeros8.
func vmGobitsLeadingZeros8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.LeadingZeros8(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+1), int32(output0))
}

// opGobitsLen is bits.Len, func(x uint) int.
func opGobitsLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.Len(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLen is the vm form of opGobitsLen.
func vmGobitsLen(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.Len(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsLen16 is bits.Len16, func(x uint16) (n int).
func opGobitsLen16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.Len16(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLen16 is the vm form of opGobitsLen16.
func vmGobitsLen16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Len16(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+2), int32(output0))
}

// opGobitsLen32 is bits.Len32, func(x uint32) (n int).
func opGobitsLen32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.Len32(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLen32 is the vm form of opGobitsLen32.
func vmGobitsLen32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Len32(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGobitsLen64 is bits.Len64, func(x uint64) (n int).
func opGobitsLen64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.Len64(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLen64 is the vm form of opGobitsLen64.
func vmGobitsLen64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Len64(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsLen8 is bits.Len8, func(x uint8) int.
func opGobitsLen8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	output0 := bits.Len8(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsLen8 is the vm form of opGobitsLen8.
func vmGobitsLen8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Len8(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+1), int32(output0))
}

// opGobitsMul is bits.Mul, func(x uint, y uint) (hi uint, lo uint).
func opGobitsMul(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := uint(inputs[1].UI64Get(prgrm))
	output0, output1 := bits.Mul(input0, input1)
	outputs[0].UI64Set(prgrm, uint64(output0))
	outputs[1].UI64Set(prgrm, uint64(output1))
}

// vmGobitsMul is the vm form of opGobitsMul.
func vmGobitsMul(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0, output1 := bits.Mul(input0, input1)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+16), uint64(output0))
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), uint64(output1))
}

// opGobitsMul32 is bits.Mul32, func(x uint32, y uint32) (hi uint32, lo uint32).
func opGobitsMul32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := inputs[1].UI32Get(prgrm)
	output0, output1 := bits.Mul32(input0, input1)
	outputs[0].UI32Set(prgrm, output0)
	outputs[1].UI32Set(prgrm, output1)
}

// vmGobitsMul32 is the vm form of opGobitsMul32.
func vmGobitsMul32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+4))
	output0, output1 := bits.Mul32(input0, input1)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+12), output1)
}

// opGobitsMul64 is bits.Mul64, func(x uint64, y uint64) (hi uint64, lo uint64).
func opGobitsMul64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := inputs[1].UI64Get(prgrm)
	output0, output1 := bits.Mul64(input0, input1)
	outputs[0].UI64Set(prgrm, output0)
	outputs[1].UI64Set(prgrm, output1)
}

// vmGobitsMul64 is the vm form of opGobitsMul64.
func vmGobitsMul64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0, output1 := bits.Mul64(input0, input1)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), output1)
}

// opGobitsOnesCount is bits.OnesCount, func(x uint) int.
func opGobitsOnesCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.OnesCount(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsOnesCount is the vm form of opGobitsOnesCount.
func vmGobitsOnesCount(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.OnesCount(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsOnesCount16 is bits.OnesCount16, func(x uint16) int.
func opGobitsOnesCount16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.OnesCount16(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsOnesCount16 is the vm form of opGobitsOnesCount16.
func vmGobitsOnesCount16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.OnesCount16(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+2), int32(output0))
}

// opGobitsOnesCount32 is bits.OnesCount32, func(x uint32) int.
func opGobitsOnesCount32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.OnesCount32(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsOnesCount32 is the vm form of opGobitsOnesCount32.
func vmGobitsOnesCount32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.OnesCount32(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGobitsOnesCount64 is bits.OnesCount64, func(x uint64) int.
func opGobitsOnesCount64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.OnesCount64(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsOnesCount64 is the vm form of opGobitsOnesCount64.
func vmGobitsOnesCount64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.OnesCount64(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsOnesCount8 is bits.OnesCount8, func(x uint8) int.
func opGobitsOnesCount8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	output0 := bits.OnesCount8(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsOnesCount8 is the vm form of opGobitsOnesCount8.
func vmGobitsOnesCount8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.OnesCount8(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+1), int32(output0))
}

// opGobitsRem is bits.Rem, func(hi uint, lo uint, y uint) uint.
func opGobitsRem(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := uint(inputs[1].UI64Get(prgrm))
	input2 := uint(inputs[2].UI64Get(prgrm))
	output0 := bits.Rem(input0, input1, input2)
	outputs[0].UI64Set(prgrm, uint64(output0))
}

// vmGobitsRem is the vm form of opGobitsRem.
func vmGobitsRem(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	input2 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16)))
	output0 := bits.Rem(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), uint64(output0))
}

// opGobitsRem32 is bits.Rem32, func(hi uint32, lo uint32, y uint32) uint32.
func opGobitsRem32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := inputs[1].UI32Get(prgrm)
	input2 := inputs[2].UI32Get(prgrm)
	output0 := bits.Rem32(input0, input1, input2)
	outputs[0].UI32Set(prgrm, output0)
}

// vmGobitsRem32 is the vm form of opGobitsRem32.
func vmGobitsRem32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+4))
	input2 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := bits.Rem32(input0, input1, input2)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
}

// opGobitsRem64 is bits.Rem64, func(hi uint64, lo uint64, y uint64) uint64.
func opGobitsRem64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := inputs[1].UI64Get(prgrm)
	input2 := inputs[2].UI64Get(prgrm)
	output0 := bits.Rem64(input0, input1, input2)
	outputs[0].UI64Set(prgrm, output0)
}

// vmGobitsRem64 is the vm form of opGobitsRem64.
func vmGobitsRem64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8))
	input2 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16))
	output0 := bits.Rem64(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), output0)
}

// opGobitsReverse is bits.Reverse, func(x uint) uint.
func opGobitsReverse(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.Reverse(input0)
	outputs[0].UI64Set(prgrm, uint64(output0))
}

// vmGobitsReverse is the vm form of opGobitsReverse.
func vmGobitsReverse(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.Reverse(input0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+8), uint64(output0))
}

// opGobitsReverse16 is bits.Reverse16, func(x uint16) uint16.
func opGobitsReverse16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.Reverse16(input0)
	outputs[0].UI16Set(prgrm, output0)
}

// vmGobitsReverse16 is the vm form of opGobitsReverse16.
func vmGobitsReverse16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Reverse16(input0)
	valuetypes.UI16Write(memory, valuetypes.CxMemoryAddress(block+2), output0)
}

// opGobitsReverse32 is bits.Reverse32, func(x uint32) uint32.
func opGobitsReverse32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.Reverse32(input0)
	outputs[0].UI32Set(prgrm, output0)
}

// vmGobitsReverse32 is the vm form of opGobitsReverse32.
func vmGobitsReverse32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Reverse32(input0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGobitsReverse64 is bits.Reverse64, func(x uint64) uint64.
func opGobitsReverse64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.Reverse64(input0)
	outputs[0].UI64Set(prgrm, output0)
}

// vmGobitsReverse64 is the vm form of opGobitsReverse64.
func vmGobitsReverse64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Reverse64(input0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGobitsReverse8 is bits.Reverse8, func(x uint8) uint8.
func opGobitsReverse8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	output0 := bits.Reverse8(input0)
	outputs[0].UI8Set(prgrm, output0)
}

// vmGobitsReverse8 is the vm form of opGobitsReverse8.
func vmGobitsReverse8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.Reverse8(input0)
	valuetypes.UI8Write(memory, valuetypes.CxMemoryAddress(block+1), output0)
}

// opGobitsReverseBytes is bits.ReverseBytes, func(x uint) uint.
func opGobitsReverseBytes(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.ReverseBytes(input0)
	outputs[0].UI64Set(prgrm, uint64(output0))
}

// vmGobitsReverseBytes is the vm form of opGobitsReverseBytes.
func vmGobitsReverseBytes(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.ReverseBytes(input0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+8), uint64(output0))
}

// opGobitsReverseBytes16 is bits.ReverseBytes16, func(x uint16) uint16.
func opGobitsReverseBytes16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.ReverseBytes16(input0)
	outputs[0].UI16Set(prgrm, output0)
}

// vmGobitsReverseBytes16 is the vm form of opGobitsReverseBytes16.
func vmGobitsReverseBytes16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.ReverseBytes16(input0)
	valuetypes.UI16Write(memory, valuetypes.CxMemoryAddress(block+2), output0)
}

// opGobitsReverseBytes32 is bits.ReverseBytes32, func(x uint32) uint32.
func opGobitsReverseBytes32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.ReverseBytes32(input0)
	outputs[0].UI32Set(prgrm, output0)
}

// vmGobitsReverseBytes32 is the vm form of opGobitsReverseBytes32.
func vmGobitsReverseBytes32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.ReverseBytes32(input0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGobitsReverseBytes64 is bits.ReverseBytes64, func(x uint64) uint64.
func opGobitsReverseBytes64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.ReverseBytes64(input0)
	outputs[0].UI64Set(prgrm, output0)
}

// vmGobitsReverseBytes64 is the vm form of opGobitsReverseBytes64.
func vmGobitsReverseBytes64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.ReverseBytes64(input0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGobitsRotateLeft is bits.RotateLeft, func(x uint, k int) uint.
func opGobitsRotateLeft(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bits.RotateLeft(input0, input1)
	outputs[0].UI64Set(prgrm, uint64(output0))
}

// vmGobitsRotateLeft is the vm form of opGobitsRotateLeft.
func vmGobitsRotateLeft(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := bits.RotateLeft(input0, input1)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+12), uint64(output0))
}

// opGobitsRotateLeft16 is bits.RotateLeft16, func(x uint16, k int) uint16.
func opGobitsRotateLeft16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bits.RotateLeft16(input0, input1)
	outputs[0].UI16Set(prgrm, output0)
}

// vmGobitsRotateLeft16 is the vm form of opGobitsRotateLeft16.
func vmGobitsRotateLeft16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+2)))
	output0 := bits.RotateLeft16(input0, input1)
	valuetypes.UI16Write(memory, valuetypes.CxMemoryAddress(block+6), output0)
}

// opGobitsRotateLeft32 is bits.RotateLeft32, func(x uint32, k int) uint32.
func opGobitsRotateLeft32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bits.RotateLeft32(input0, input1)
	outputs[0].UI32Set(prgrm, output0)
}

// vmGobitsRotateLeft32 is the vm form of opGobitsRotateLeft32.
func vmGobitsRotateLeft32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+4)))
	output0 := bits.RotateLeft32(input0, input1)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGobitsRotateLeft64 is bits.RotateLeft64, func(x uint64, k int) uint64.
func opGobitsRotateLeft64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bits.RotateLeft64(input0, input1)
	outputs[0].UI64Set(prgrm, output0)
}

// vmGobitsRotateLeft64 is the vm form of opGobitsRotateLeft64.
func vmGobitsRotateLeft64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := bits.RotateLeft64(input0, input1)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
}

// opGobitsRotateLeft8 is bits.RotateLeft8, func(x uint8, k int) uint8.
func opGobitsRotateLeft8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := bits.RotateLeft8(input0, input1)
	outputs[0].UI8Set(prgrm, output0)
}

// vmGobitsRotateLeft8 is the vm form of opGobitsRotateLeft8.
func vmGobitsRotateLeft8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+1)))
	output0 := bits.RotateLeft8(input0, input1)
	valuetypes.UI8Write(memory, valuetypes.CxMemoryAddress(block+5), output0)
}

// opGobitsSub is bits.Sub, func(x uint, y uint, borrow uint) (diff uint, borrowOut uint).
func opGobitsSub(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	input1 := uint(inputs[1].UI64Get(prgrm))
	input2 := uint(inputs[2].UI64Get(prgrm))
	output0, output1 := bits.Sub(input0, input1, input2)
	outputs[0].UI64Set(prgrm, uint64(output0))
	outputs[1].UI64Set(prgrm, uint64(output1))
}

// vmGobitsSub is the vm form of opGobitsSub.
func vmGobitsSub(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8)))
	input2 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16)))
	output0, output1 := bits.Sub(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), uint64(output0))
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), uint64(output1))
}

// opGobitsSub32 is bits.Sub32, func(x uint32, y uint32, borrow uint32) (diff uint32, borrowOut uint32).
func opGobitsSub32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	input1 := inputs[1].UI32Get(prgrm)
	input2 := inputs[2].UI32Get(prgrm)
	output0, output1 := bits.Sub32(input0, input1, input2)
	outputs[0].UI32Set(prgrm, output0)
	outputs[1].UI32Set(prgrm, output1)
}

// vmGobitsSub32 is the vm form of opGobitsSub32.
func vmGobitsSub32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+4))
	input2 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0, output1 := bits.Sub32(input0, input1, input2)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+16), output1)
}

// opGobitsSub64 is bits.Sub64, func(x uint64, y uint64, borrow uint64) (diff uint64, borrowOut uint64).
func opGobitsSub64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := inputs[1].UI64Get(prgrm)
	input2 := inputs[2].UI64Get(prgrm)
	output0, output1 := bits.Sub64(input0, input1, input2)
	outputs[0].UI64Set(prgrm, output0)
	outputs[1].UI64Set(prgrm, output1)
}

// vmGobitsSub64 is the vm form of opGobitsSub64.
func vmGobitsSub64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+8))
	input2 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+16))
	output0, output1 := bits.Sub64(input0, input1, input2)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+24), output0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+32), output1)
}

// opGobitsTrailingZeros is bits.TrailingZeros, func(x uint) int.
func opGobitsTrailingZeros(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := uint(inputs[0].UI64Get(prgrm))
	output0 := bits.TrailingZeros(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsTrailingZeros is the vm form of opGobitsTrailingZeros.
func vmGobitsTrailingZeros(memory []byte, block uint32) {
	input0 := uint(valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := bits.TrailingZeros(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsTrailingZeros16 is bits.TrailingZeros16, func(x uint16) int.
func opGobitsTrailingZeros16(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI16Get(prgrm)
	output0 := bits.TrailingZeros16(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsTrailingZeros16 is the vm form of opGobitsTrailingZeros16.
func vmGobitsTrailingZeros16(memory []byte, block uint32) {
	input0 := valuetypes.UI16Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.TrailingZeros16(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+2), int32(output0))
}

// opGobitsTrailingZeros32 is bits.TrailingZeros32, func(x uint32) int.
func opGobitsTrailingZeros32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := bits.TrailingZeros32(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsTrailingZeros32 is the vm form of opGobitsTrailingZeros32.
func vmGobitsTrailingZeros32(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.TrailingZeros32(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGobitsTrailingZeros64 is bits.TrailingZeros64, func(x uint64) int.
func opGobitsTrailingZeros64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := bits.TrailingZeros64(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsTrailingZeros64 is the vm form of opGobitsTrailingZeros64.
func vmGobitsTrailingZeros64(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.TrailingZeros64(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGobitsTrailingZeros8 is bits.TrailingZeros8, func(x uint8) int.
func opGobitsTrailingZeros8(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI8Get(prgrm)
	output0 := bits.TrailingZeros8(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGobitsTrailingZeros8 is the vm form of opGobitsTrailingZeros8.
func vmGobitsTrailingZeros8(memory []byte, block uint32) {
	input0 := valuetypes.UI8Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := bits.TrailingZeros8(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+1), int32(output0))
}
