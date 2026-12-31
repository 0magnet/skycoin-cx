// VIOLATION HOST-123: M, the functions of Go math differ by processor in the last bit.

package gostd

import (
	"math"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gomathFunctions are the functions of math that CX calls as sys/gomath.
func gomathFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gomath.Abs", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAbs, RegisteredFunctionDefinitionVmRun: vmGomathAbs},
		{RegisteredFunctionDefinitionName: "gomath.Acos", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAcos, RegisteredFunctionDefinitionVmRun: vmGomathAcos},
		{RegisteredFunctionDefinitionName: "gomath.Acosh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAcosh, RegisteredFunctionDefinitionVmRun: vmGomathAcosh},
		{RegisteredFunctionDefinitionName: "gomath.Asin", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAsin, RegisteredFunctionDefinitionVmRun: vmGomathAsin},
		{RegisteredFunctionDefinitionName: "gomath.Asinh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAsinh, RegisteredFunctionDefinitionVmRun: vmGomathAsinh},
		{RegisteredFunctionDefinitionName: "gomath.Atan", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAtan, RegisteredFunctionDefinitionVmRun: vmGomathAtan},
		{RegisteredFunctionDefinitionName: "gomath.Atan2", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAtan2, RegisteredFunctionDefinitionVmRun: vmGomathAtan2},
		{RegisteredFunctionDefinitionName: "gomath.Atanh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathAtanh, RegisteredFunctionDefinitionVmRun: vmGomathAtanh},
		{RegisteredFunctionDefinitionName: "gomath.Cbrt", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathCbrt, RegisteredFunctionDefinitionVmRun: vmGomathCbrt},
		{RegisteredFunctionDefinitionName: "gomath.Ceil", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathCeil, RegisteredFunctionDefinitionVmRun: vmGomathCeil},
		{RegisteredFunctionDefinitionName: "gomath.Copysign", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathCopysign, RegisteredFunctionDefinitionVmRun: vmGomathCopysign},
		{RegisteredFunctionDefinitionName: "gomath.Cos", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathCos, RegisteredFunctionDefinitionVmRun: vmGomathCos},
		{RegisteredFunctionDefinitionName: "gomath.Cosh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathCosh, RegisteredFunctionDefinitionVmRun: vmGomathCosh},
		{RegisteredFunctionDefinitionName: "gomath.Dim", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathDim, RegisteredFunctionDefinitionVmRun: vmGomathDim},
		{RegisteredFunctionDefinitionName: "gomath.Erf", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathErf, RegisteredFunctionDefinitionVmRun: vmGomathErf},
		{RegisteredFunctionDefinitionName: "gomath.Erfc", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathErfc, RegisteredFunctionDefinitionVmRun: vmGomathErfc},
		{RegisteredFunctionDefinitionName: "gomath.Erfcinv", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathErfcinv, RegisteredFunctionDefinitionVmRun: vmGomathErfcinv},
		{RegisteredFunctionDefinitionName: "gomath.Erfinv", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathErfinv, RegisteredFunctionDefinitionVmRun: vmGomathErfinv},
		{RegisteredFunctionDefinitionName: "gomath.Exp", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathExp, RegisteredFunctionDefinitionVmRun: vmGomathExp},
		{RegisteredFunctionDefinitionName: "gomath.Exp2", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathExp2, RegisteredFunctionDefinitionVmRun: vmGomathExp2},
		{RegisteredFunctionDefinitionName: "gomath.Expm1", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathExpm1, RegisteredFunctionDefinitionVmRun: vmGomathExpm1},
		{RegisteredFunctionDefinitionName: "gomath.FMA", RegisteredFunctionDefinitionInputs: "f64 f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathFMA, RegisteredFunctionDefinitionVmRun: vmGomathFMA},
		{RegisteredFunctionDefinitionName: "gomath.Float32bits", RegisteredFunctionDefinitionInputs: "f32", RegisteredFunctionDefinitionOutputs: "ui32", RegisteredFunctionDefinitionRun: opGomathFloat32bits, RegisteredFunctionDefinitionVmRun: vmGomathFloat32bits},
		{RegisteredFunctionDefinitionName: "gomath.Float32frombits", RegisteredFunctionDefinitionInputs: "ui32", RegisteredFunctionDefinitionOutputs: "f32", RegisteredFunctionDefinitionRun: opGomathFloat32frombits, RegisteredFunctionDefinitionVmRun: vmGomathFloat32frombits},
		{RegisteredFunctionDefinitionName: "gomath.Float64bits", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "ui64", RegisteredFunctionDefinitionRun: opGomathFloat64bits, RegisteredFunctionDefinitionVmRun: vmGomathFloat64bits},
		{RegisteredFunctionDefinitionName: "gomath.Float64frombits", RegisteredFunctionDefinitionInputs: "ui64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathFloat64frombits, RegisteredFunctionDefinitionVmRun: vmGomathFloat64frombits},
		{RegisteredFunctionDefinitionName: "gomath.Floor", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathFloor, RegisteredFunctionDefinitionVmRun: vmGomathFloor},
		{RegisteredFunctionDefinitionName: "gomath.Frexp", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64 i32", RegisteredFunctionDefinitionRun: opGomathFrexp, RegisteredFunctionDefinitionVmRun: vmGomathFrexp},
		{RegisteredFunctionDefinitionName: "gomath.Gamma", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathGamma, RegisteredFunctionDefinitionVmRun: vmGomathGamma},
		{RegisteredFunctionDefinitionName: "gomath.Hypot", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathHypot, RegisteredFunctionDefinitionVmRun: vmGomathHypot},
		{RegisteredFunctionDefinitionName: "gomath.Ilogb", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGomathIlogb, RegisteredFunctionDefinitionVmRun: vmGomathIlogb},
		{RegisteredFunctionDefinitionName: "gomath.Inf", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathInf, RegisteredFunctionDefinitionVmRun: vmGomathInf},
		{RegisteredFunctionDefinitionName: "gomath.IsInf", RegisteredFunctionDefinitionInputs: "f64 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGomathIsInf, RegisteredFunctionDefinitionVmRun: vmGomathIsInf},
		{RegisteredFunctionDefinitionName: "gomath.IsNaN", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGomathIsNaN, RegisteredFunctionDefinitionVmRun: vmGomathIsNaN},
		{RegisteredFunctionDefinitionName: "gomath.J0", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathJ0, RegisteredFunctionDefinitionVmRun: vmGomathJ0},
		{RegisteredFunctionDefinitionName: "gomath.J1", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathJ1, RegisteredFunctionDefinitionVmRun: vmGomathJ1},
		{RegisteredFunctionDefinitionName: "gomath.Jn", RegisteredFunctionDefinitionInputs: "i32 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathJn, RegisteredFunctionDefinitionVmRun: vmGomathJn},
		{RegisteredFunctionDefinitionName: "gomath.Ldexp", RegisteredFunctionDefinitionInputs: "f64 i32", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLdexp, RegisteredFunctionDefinitionVmRun: vmGomathLdexp},
		{RegisteredFunctionDefinitionName: "gomath.Lgamma", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64 i32", RegisteredFunctionDefinitionRun: opGomathLgamma, RegisteredFunctionDefinitionVmRun: vmGomathLgamma},
		{RegisteredFunctionDefinitionName: "gomath.Log", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLog, RegisteredFunctionDefinitionVmRun: vmGomathLog},
		{RegisteredFunctionDefinitionName: "gomath.Log10", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLog10, RegisteredFunctionDefinitionVmRun: vmGomathLog10},
		{RegisteredFunctionDefinitionName: "gomath.Log1p", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLog1p, RegisteredFunctionDefinitionVmRun: vmGomathLog1p},
		{RegisteredFunctionDefinitionName: "gomath.Log2", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLog2, RegisteredFunctionDefinitionVmRun: vmGomathLog2},
		{RegisteredFunctionDefinitionName: "gomath.Logb", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathLogb, RegisteredFunctionDefinitionVmRun: vmGomathLogb},
		{RegisteredFunctionDefinitionName: "gomath.Max", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathMax, RegisteredFunctionDefinitionVmRun: vmGomathMax},
		{RegisteredFunctionDefinitionName: "gomath.Min", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathMin, RegisteredFunctionDefinitionVmRun: vmGomathMin},
		{RegisteredFunctionDefinitionName: "gomath.Mod", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathMod, RegisteredFunctionDefinitionVmRun: vmGomathMod},
		{RegisteredFunctionDefinitionName: "gomath.Modf", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64 f64", RegisteredFunctionDefinitionRun: opGomathModf, RegisteredFunctionDefinitionVmRun: vmGomathModf},
		{RegisteredFunctionDefinitionName: "gomath.NaN", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathNaN, RegisteredFunctionDefinitionVmRun: vmGomathNaN},
		{RegisteredFunctionDefinitionName: "gomath.Nextafter", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathNextafter, RegisteredFunctionDefinitionVmRun: vmGomathNextafter},
		{RegisteredFunctionDefinitionName: "gomath.Nextafter32", RegisteredFunctionDefinitionInputs: "f32 f32", RegisteredFunctionDefinitionOutputs: "f32", RegisteredFunctionDefinitionRun: opGomathNextafter32, RegisteredFunctionDefinitionVmRun: vmGomathNextafter32},
		{RegisteredFunctionDefinitionName: "gomath.Pow", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathPow, RegisteredFunctionDefinitionVmRun: vmGomathPow},
		{RegisteredFunctionDefinitionName: "gomath.Pow10", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathPow10, RegisteredFunctionDefinitionVmRun: vmGomathPow10},
		{RegisteredFunctionDefinitionName: "gomath.Remainder", RegisteredFunctionDefinitionInputs: "f64 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathRemainder, RegisteredFunctionDefinitionVmRun: vmGomathRemainder},
		{RegisteredFunctionDefinitionName: "gomath.Round", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathRound, RegisteredFunctionDefinitionVmRun: vmGomathRound},
		{RegisteredFunctionDefinitionName: "gomath.RoundToEven", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathRoundToEven, RegisteredFunctionDefinitionVmRun: vmGomathRoundToEven},
		{RegisteredFunctionDefinitionName: "gomath.Signbit", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGomathSignbit, RegisteredFunctionDefinitionVmRun: vmGomathSignbit},
		{RegisteredFunctionDefinitionName: "gomath.Sin", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathSin, RegisteredFunctionDefinitionVmRun: vmGomathSin},
		{RegisteredFunctionDefinitionName: "gomath.Sincos", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64 f64", RegisteredFunctionDefinitionRun: opGomathSincos, RegisteredFunctionDefinitionVmRun: vmGomathSincos},
		{RegisteredFunctionDefinitionName: "gomath.Sinh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathSinh, RegisteredFunctionDefinitionVmRun: vmGomathSinh},
		{RegisteredFunctionDefinitionName: "gomath.Sqrt", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathSqrt, RegisteredFunctionDefinitionVmRun: vmGomathSqrt},
		{RegisteredFunctionDefinitionName: "gomath.Tan", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathTan, RegisteredFunctionDefinitionVmRun: vmGomathTan},
		{RegisteredFunctionDefinitionName: "gomath.Tanh", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathTanh, RegisteredFunctionDefinitionVmRun: vmGomathTanh},
		{RegisteredFunctionDefinitionName: "gomath.Trunc", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathTrunc, RegisteredFunctionDefinitionVmRun: vmGomathTrunc},
		{RegisteredFunctionDefinitionName: "gomath.Y0", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathY0, RegisteredFunctionDefinitionVmRun: vmGomathY0},
		{RegisteredFunctionDefinitionName: "gomath.Y1", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathY1, RegisteredFunctionDefinitionVmRun: vmGomathY1},
		{RegisteredFunctionDefinitionName: "gomath.Yn", RegisteredFunctionDefinitionInputs: "i32 f64", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opGomathYn, RegisteredFunctionDefinitionVmRun: vmGomathYn},
	}
}

// opGomathAbs is math.Abs, func(x float64) float64.
func opGomathAbs(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Abs(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAbs is the vm form of opGomathAbs.
func vmGomathAbs(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Abs(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAcos is math.Acos, func(x float64) float64.
func opGomathAcos(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Acos(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAcos is the vm form of opGomathAcos.
func vmGomathAcos(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Acos(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAcosh is math.Acosh, func(x float64) float64.
func opGomathAcosh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Acosh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAcosh is the vm form of opGomathAcosh.
func vmGomathAcosh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Acosh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAsin is math.Asin, func(x float64) float64.
func opGomathAsin(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Asin(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAsin is the vm form of opGomathAsin.
func vmGomathAsin(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Asin(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAsinh is math.Asinh, func(x float64) float64.
func opGomathAsinh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Asinh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAsinh is the vm form of opGomathAsinh.
func vmGomathAsinh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Asinh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAtan is math.Atan, func(x float64) float64.
func opGomathAtan(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Atan(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAtan is the vm form of opGomathAtan.
func vmGomathAtan(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Atan(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathAtan2 is math.Atan2, func(y float64, x float64) float64.
func opGomathAtan2(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Atan2(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAtan2 is the vm form of opGomathAtan2.
func vmGomathAtan2(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Atan2(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathAtanh is math.Atanh, func(x float64) float64.
func opGomathAtanh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Atanh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathAtanh is the vm form of opGomathAtanh.
func vmGomathAtanh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Atanh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathCbrt is math.Cbrt, func(x float64) float64.
func opGomathCbrt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Cbrt(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathCbrt is the vm form of opGomathCbrt.
func vmGomathCbrt(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Cbrt(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathCeil is math.Ceil, func(x float64) float64.
func opGomathCeil(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Ceil(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathCeil is the vm form of opGomathCeil.
func vmGomathCeil(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Ceil(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathCopysign is math.Copysign, func(f float64, sign float64) float64.
func opGomathCopysign(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Copysign(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathCopysign is the vm form of opGomathCopysign.
func vmGomathCopysign(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Copysign(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathCos is math.Cos, func(x float64) float64.
func opGomathCos(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Cos(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathCos is the vm form of opGomathCos.
func vmGomathCos(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Cos(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathCosh is math.Cosh, func(x float64) float64.
func opGomathCosh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Cosh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathCosh is the vm form of opGomathCosh.
func vmGomathCosh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Cosh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathDim is math.Dim, func(x float64, y float64) float64.
func opGomathDim(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Dim(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathDim is the vm form of opGomathDim.
func vmGomathDim(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Dim(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathErf is math.Erf, func(x float64) float64.
func opGomathErf(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Erf(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathErf is the vm form of opGomathErf.
func vmGomathErf(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Erf(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathErfc is math.Erfc, func(x float64) float64.
func opGomathErfc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Erfc(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathErfc is the vm form of opGomathErfc.
func vmGomathErfc(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Erfc(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathErfcinv is math.Erfcinv, func(x float64) float64.
func opGomathErfcinv(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Erfcinv(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathErfcinv is the vm form of opGomathErfcinv.
func vmGomathErfcinv(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Erfcinv(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathErfinv is math.Erfinv, func(x float64) float64.
func opGomathErfinv(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Erfinv(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathErfinv is the vm form of opGomathErfinv.
func vmGomathErfinv(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Erfinv(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathExp is math.Exp, func(x float64) float64.
func opGomathExp(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Exp(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathExp is the vm form of opGomathExp.
func vmGomathExp(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Exp(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathExp2 is math.Exp2, func(x float64) float64.
func opGomathExp2(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Exp2(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathExp2 is the vm form of opGomathExp2.
func vmGomathExp2(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Exp2(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathExpm1 is math.Expm1, func(x float64) float64.
func opGomathExpm1(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Expm1(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathExpm1 is the vm form of opGomathExpm1.
func vmGomathExpm1(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Expm1(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathFMA is math.FMA, func(x float64, y float64, z float64) float64.
func opGomathFMA(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	input2 := inputs[2].F64Get(prgrm)
	output0 := math.FMA(input0, input1, input2)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathFMA is the vm form of opGomathFMA.
func vmGomathFMA(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	input2 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+16))
	output0 := math.FMA(input0, input1, input2)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+24), output0)
}

// opGomathFloat32bits is math.Float32bits, func(f float32) uint32.
func opGomathFloat32bits(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F32Get(prgrm)
	output0 := math.Float32bits(input0)
	outputs[0].UI32Set(prgrm, output0)
}

// vmGomathFloat32bits is the vm form of opGomathFloat32bits.
func vmGomathFloat32bits(memory []byte, block uint32) {
	input0 := valuetypes.F32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Float32bits(input0)
	valuetypes.UI32Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGomathFloat32frombits is math.Float32frombits, func(b uint32) float32.
func opGomathFloat32frombits(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI32Get(prgrm)
	output0 := math.Float32frombits(input0)
	outputs[0].F32Set(prgrm, output0)
}

// vmGomathFloat32frombits is the vm form of opGomathFloat32frombits.
func vmGomathFloat32frombits(memory []byte, block uint32) {
	input0 := valuetypes.UI32Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Float32frombits(input0)
	valuetypes.F32Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGomathFloat64bits is math.Float64bits, func(f float64) uint64.
func opGomathFloat64bits(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Float64bits(input0)
	outputs[0].UI64Set(prgrm, output0)
}

// vmGomathFloat64bits is the vm form of opGomathFloat64bits.
func vmGomathFloat64bits(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Float64bits(input0)
	valuetypes.UI64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathFloat64frombits is math.Float64frombits, func(b uint64) float64.
func opGomathFloat64frombits(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	output0 := math.Float64frombits(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathFloat64frombits is the vm form of opGomathFloat64frombits.
func vmGomathFloat64frombits(memory []byte, block uint32) {
	input0 := valuetypes.UI64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Float64frombits(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathFloor is math.Floor, func(x float64) float64.
func opGomathFloor(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Floor(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathFloor is the vm form of opGomathFloor.
func vmGomathFloor(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Floor(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathFrexp is math.Frexp, func(f float64) (frac float64, exp int).
func opGomathFrexp(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0, output1 := math.Frexp(input0)
	outputs[0].F64Set(prgrm, output0)
	outputs[1].I32Set(prgrm, int32(output1))
}

// vmGomathFrexp is the vm form of opGomathFrexp.
func vmGomathFrexp(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0, output1 := math.Frexp(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+16), int32(output1))
}

// opGomathGamma is math.Gamma, func(x float64) float64.
func opGomathGamma(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Gamma(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathGamma is the vm form of opGomathGamma.
func vmGomathGamma(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Gamma(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathHypot is math.Hypot, func(p float64, q float64) float64.
func opGomathHypot(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Hypot(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathHypot is the vm form of opGomathHypot.
func vmGomathHypot(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Hypot(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathIlogb is math.Ilogb, func(x float64) int.
func opGomathIlogb(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Ilogb(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGomathIlogb is the vm form of opGomathIlogb.
func vmGomathIlogb(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Ilogb(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGomathInf is math.Inf, func(sign int) float64.
func opGomathInf(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	output0 := math.Inf(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathInf is the vm form of opGomathInf.
func vmGomathInf(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := math.Inf(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGomathIsInf is math.IsInf, func(f float64, sign int) bool.
func opGomathIsInf(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := math.IsInf(input0, input1)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGomathIsInf is the vm form of opGomathIsInf.
func vmGomathIsInf(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := math.IsInf(input0, input1)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+12), output0)
}

// opGomathIsNaN is math.IsNaN, func(f float64) (is bool).
func opGomathIsNaN(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.IsNaN(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGomathIsNaN is the vm form of opGomathIsNaN.
func vmGomathIsNaN(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.IsNaN(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathJ0 is math.J0, func(x float64) float64.
func opGomathJ0(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.J0(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathJ0 is the vm form of opGomathJ0.
func vmGomathJ0(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.J0(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathJ1 is math.J1, func(x float64) float64.
func opGomathJ1(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.J1(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathJ1 is the vm form of opGomathJ1.
func vmGomathJ1(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.J1(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathJn is math.Jn, func(n int, x float64) float64.
func opGomathJn(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Jn(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathJn is the vm form of opGomathJn.
func vmGomathJn(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+4))
	output0 := math.Jn(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
}

// opGomathLdexp is math.Ldexp, func(frac float64, exp int) float64.
func opGomathLdexp(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := math.Ldexp(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLdexp is the vm form of opGomathLdexp.
func vmGomathLdexp(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+8)))
	output0 := math.Ldexp(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
}

// opGomathLgamma is math.Lgamma, func(x float64) (lgamma float64, sign int).
func opGomathLgamma(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0, output1 := math.Lgamma(input0)
	outputs[0].F64Set(prgrm, output0)
	outputs[1].I32Set(prgrm, int32(output1))
}

// vmGomathLgamma is the vm form of opGomathLgamma.
func vmGomathLgamma(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0, output1 := math.Lgamma(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+16), int32(output1))
}

// opGomathLog is math.Log, func(x float64) float64.
func opGomathLog(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Log(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLog is the vm form of opGomathLog.
func vmGomathLog(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Log(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathLog10 is math.Log10, func(x float64) float64.
func opGomathLog10(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Log10(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLog10 is the vm form of opGomathLog10.
func vmGomathLog10(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Log10(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathLog1p is math.Log1p, func(x float64) float64.
func opGomathLog1p(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Log1p(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLog1p is the vm form of opGomathLog1p.
func vmGomathLog1p(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Log1p(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathLog2 is math.Log2, func(x float64) float64.
func opGomathLog2(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Log2(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLog2 is the vm form of opGomathLog2.
func vmGomathLog2(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Log2(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathLogb is math.Logb, func(x float64) float64.
func opGomathLogb(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Logb(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathLogb is the vm form of opGomathLogb.
func vmGomathLogb(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Logb(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathMax is math.Max, func(x float64, y float64) float64.
func opGomathMax(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Max(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathMax is the vm form of opGomathMax.
func vmGomathMax(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Max(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathMin is math.Min, func(x float64, y float64) float64.
func opGomathMin(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Min(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathMin is the vm form of opGomathMin.
func vmGomathMin(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Min(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathMod is math.Mod, func(x float64, y float64) float64.
func opGomathMod(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Mod(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathMod is the vm form of opGomathMod.
func vmGomathMod(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Mod(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathModf is math.Modf, func(f float64) (integer float64, fractional float64).
func opGomathModf(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0, output1 := math.Modf(input0)
	outputs[0].F64Set(prgrm, output0)
	outputs[1].F64Set(prgrm, output1)
}

// vmGomathModf is the vm form of opGomathModf.
func vmGomathModf(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0, output1 := math.Modf(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output1)
}

// opGomathNaN is math.NaN, func() float64.
func opGomathNaN(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := math.NaN()
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathNaN is the vm form of opGomathNaN.
func vmGomathNaN(memory []byte, block uint32) {
	output0 := math.NaN()
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+0), output0)
}

// opGomathNextafter is math.Nextafter, func(x float64, y float64) (r float64).
func opGomathNextafter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Nextafter(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathNextafter is the vm form of opGomathNextafter.
func vmGomathNextafter(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Nextafter(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathNextafter32 is math.Nextafter32, func(x float32, y float32) (r float32).
func opGomathNextafter32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F32Get(prgrm)
	input1 := inputs[1].F32Get(prgrm)
	output0 := math.Nextafter32(input0, input1)
	outputs[0].F32Set(prgrm, output0)
}

// vmGomathNextafter32 is the vm form of opGomathNextafter32.
func vmGomathNextafter32(memory []byte, block uint32) {
	input0 := valuetypes.F32Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F32Read(memory, valuetypes.CxMemoryAddress(block+4))
	output0 := math.Nextafter32(input0, input1)
	valuetypes.F32Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathPow is math.Pow, func(x float64, y float64) float64.
func opGomathPow(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Pow(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathPow is the vm form of opGomathPow.
func vmGomathPow(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Pow(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathPow10 is math.Pow10, func(n int) float64.
func opGomathPow10(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	output0 := math.Pow10(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathPow10 is the vm form of opGomathPow10.
func vmGomathPow10(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := math.Pow10(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGomathRemainder is math.Remainder, func(x float64, y float64) float64.
func opGomathRemainder(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Remainder(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathRemainder is the vm form of opGomathRemainder.
func vmGomathRemainder(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+8))
	output0 := math.Remainder(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output0)
}

// opGomathRound is math.Round, func(x float64) float64.
func opGomathRound(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Round(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathRound is the vm form of opGomathRound.
func vmGomathRound(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Round(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathRoundToEven is math.RoundToEven, func(x float64) float64.
func opGomathRoundToEven(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.RoundToEven(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathRoundToEven is the vm form of opGomathRoundToEven.
func vmGomathRoundToEven(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.RoundToEven(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathSignbit is math.Signbit, func(x float64) bool.
func opGomathSignbit(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Signbit(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGomathSignbit is the vm form of opGomathSignbit.
func vmGomathSignbit(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Signbit(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathSin is math.Sin, func(x float64) float64.
func opGomathSin(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Sin(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathSin is the vm form of opGomathSin.
func vmGomathSin(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Sin(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathSincos is math.Sincos, func(x float64) (sin float64, cos float64).
func opGomathSincos(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0, output1 := math.Sincos(input0)
	outputs[0].F64Set(prgrm, output0)
	outputs[1].F64Set(prgrm, output1)
}

// vmGomathSincos is the vm form of opGomathSincos.
func vmGomathSincos(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0, output1 := math.Sincos(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+16), output1)
}

// opGomathSinh is math.Sinh, func(x float64) float64.
func opGomathSinh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Sinh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathSinh is the vm form of opGomathSinh.
func vmGomathSinh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Sinh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathSqrt is math.Sqrt, func(x float64) float64.
func opGomathSqrt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Sqrt(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathSqrt is the vm form of opGomathSqrt.
func vmGomathSqrt(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Sqrt(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathTan is math.Tan, func(x float64) float64.
func opGomathTan(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Tan(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathTan is the vm form of opGomathTan.
func vmGomathTan(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Tan(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathTanh is math.Tanh, func(x float64) float64.
func opGomathTanh(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Tanh(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathTanh is the vm form of opGomathTanh.
func vmGomathTanh(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Tanh(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathTrunc is math.Trunc, func(x float64) float64.
func opGomathTrunc(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Trunc(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathTrunc is the vm form of opGomathTrunc.
func vmGomathTrunc(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Trunc(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathY0 is math.Y0, func(x float64) float64.
func opGomathY0(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Y0(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathY0 is the vm form of opGomathY0.
func vmGomathY0(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Y0(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathY1 is math.Y1, func(x float64) float64.
func opGomathY1(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	output0 := math.Y1(input0)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathY1 is the vm form of opGomathY1.
func vmGomathY1(memory []byte, block uint32) {
	input0 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+0))
	output0 := math.Y1(input0)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+8), output0)
}

// opGomathYn is math.Yn, func(n int, x float64) float64.
func opGomathYn(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	input1 := inputs[1].F64Get(prgrm)
	output0 := math.Yn(input0, input1)
	outputs[0].F64Set(prgrm, output0)
}

// vmGomathYn is the vm form of opGomathYn.
func vmGomathYn(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := valuetypes.F64Read(memory, valuetypes.CxMemoryAddress(block+4))
	output0 := math.Yn(input0, input1)
	valuetypes.F64Write(memory, valuetypes.CxMemoryAddress(block+12), output0)
}
