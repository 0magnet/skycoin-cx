package gostd

import (
	"sort"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gosortFunctions are the functions of sort that CX calls as sys/gosort.
func gosortFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gosort.Find", RegisteredFunctionDefinitionInputs: "i32 func(i32)(i32)", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opGosortFind},
		{RegisteredFunctionDefinitionName: "gosort.Float64s", RegisteredFunctionDefinitionInputs: "[]f64", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGosortFloat64s},
		{RegisteredFunctionDefinitionName: "gosort.Float64sAreSorted", RegisteredFunctionDefinitionInputs: "[]f64", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGosortFloat64sAreSorted},
		{RegisteredFunctionDefinitionName: "gosort.Ints", RegisteredFunctionDefinitionInputs: "[]i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGosortInts},
		{RegisteredFunctionDefinitionName: "gosort.IntsAreSorted", RegisteredFunctionDefinitionInputs: "[]i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGosortIntsAreSorted},
		{RegisteredFunctionDefinitionName: "gosort.Search", RegisteredFunctionDefinitionInputs: "i32 func(i32)(bool)", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosortSearch},
		{RegisteredFunctionDefinitionName: "gosort.SearchFloat64s", RegisteredFunctionDefinitionInputs: "[]f64 f64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosortSearchFloat64s},
		{RegisteredFunctionDefinitionName: "gosort.SearchInts", RegisteredFunctionDefinitionInputs: "[]i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosortSearchInts},
		{RegisteredFunctionDefinitionName: "gosort.SearchStrings", RegisteredFunctionDefinitionInputs: "[]str str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGosortSearchStrings},
		{RegisteredFunctionDefinitionName: "gosort.Strings", RegisteredFunctionDefinitionInputs: "[]str", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGosortStrings},
		{RegisteredFunctionDefinitionName: "gosort.StringsAreSorted", RegisteredFunctionDefinitionInputs: "[]str", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGosortStringsAreSorted},
	}
}

// opGosortFind is sort.Find, func(n int, cmp func(int) int) (i int, found bool).
func opGosortFind(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 int) int {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return int(valuetypes.I32Read(results.functionValueResult(), 0))
	}
	output0, output1 := sort.Find(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].BoolSet(prgrm, output1)
}

// opGosortFloat64s is sort.Float64s, func(x []float64).
func opGosortFloat64s(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceF64Read(prgrm, &inputs[0])
	sort.Float64s(input0)
	sliceF64WriteBack(prgrm, &inputs[0], input0)
}

// opGosortFloat64sAreSorted is sort.Float64sAreSorted, func(x []float64) bool.
func opGosortFloat64sAreSorted(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceF64Read(prgrm, &inputs[0])
	output0 := sort.Float64sAreSorted(input0)
	sliceF64WriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGosortInts is sort.Ints, func(x []int).
func opGosortInts(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceIntRead(prgrm, &inputs[0])
	sort.Ints(input0)
	sliceIntWriteBack(prgrm, &inputs[0], input0)
}

// opGosortIntsAreSorted is sort.IntsAreSorted, func(x []int) bool.
func opGosortIntsAreSorted(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceIntRead(prgrm, &inputs[0])
	output0 := sort.IntsAreSorted(input0)
	sliceIntWriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGosortSearch is sort.Search, func(n int, f func(int) bool) int.
func opGosortSearch(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	functionValue1 := inputs[1].I64Get(prgrm)
	input1 := func(parameter0 int) bool {
		results := functionValueCall(prgrm, functionValue1, functionValueArgument(valuetypes.I32Write, 4, int32(parameter0)))
		return valuetypes.BoolRead(results.functionValueResult(), 0)
	}
	output0 := sort.Search(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosortSearchFloat64s is sort.SearchFloat64s, func(a []float64, x float64) int.
func opGosortSearchFloat64s(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceF64Read(prgrm, &inputs[0])
	input1 := inputs[1].F64Get(prgrm)
	output0 := sort.SearchFloat64s(input0, input1)
	sliceF64WriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosortSearchInts is sort.SearchInts, func(a []int, x int) int.
func opGosortSearchInts(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceIntRead(prgrm, &inputs[0])
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := sort.SearchInts(input0, input1)
	sliceIntWriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosortSearchStrings is sort.SearchStrings, func(a []string, x string) int.
// VIOLATION STRHOT-473: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGosortSearchStrings(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceStrRead(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := sort.SearchStrings(input0, input1)
	sliceStrWriteBack(prgrm, &inputs[0], input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGosortStrings is sort.Strings, func(x []string).
// VIOLATION STRHOT-474: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGosortStrings(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceStrRead(prgrm, &inputs[0])
	sort.Strings(input0)
	sliceStrWriteBack(prgrm, &inputs[0], input0)
}

// opGosortStringsAreSorted is sort.StringsAreSorted, func(x []string) bool.
// VIOLATION STRHOT-475: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGosortStringsAreSorted(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceStrRead(prgrm, &inputs[0])
	output0 := sort.StringsAreSorted(input0)
	sliceStrWriteBack(prgrm, &inputs[0], input0)
	outputs[0].BoolSet(prgrm, output0)
}
