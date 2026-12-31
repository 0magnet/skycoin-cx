package gostd

import (
	"strconv"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gostrconvFunctions are the functions of strconv that CX calls as sys/gostrconv.
func gostrconvFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gostrconv.AppendBool", RegisteredFunctionDefinitionInputs: "[]ui8 bool", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendBool},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendFloat", RegisteredFunctionDefinitionInputs: "[]ui8 f64 ui8 i32 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendFloat},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendInt", RegisteredFunctionDefinitionInputs: "[]ui8 i64 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendInt},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuote", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuote},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuoteRune", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuoteRune},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuoteRuneToASCII", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuoteRuneToASCII},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuoteRuneToGraphic", RegisteredFunctionDefinitionInputs: "[]ui8 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuoteRuneToGraphic},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuoteToASCII", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuoteToASCII},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendQuoteToGraphic", RegisteredFunctionDefinitionInputs: "[]ui8 str", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendQuoteToGraphic},
		{RegisteredFunctionDefinitionName: "gostrconv.AppendUint", RegisteredFunctionDefinitionInputs: "[]ui8 ui64 i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opGostrconvAppendUint},
		{RegisteredFunctionDefinitionName: "gostrconv.Atoi", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32 str", RegisteredFunctionDefinitionRun: opGostrconvAtoi},
		{RegisteredFunctionDefinitionName: "gostrconv.CanBackquote", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGostrconvCanBackquote},
		{RegisteredFunctionDefinitionName: "gostrconv.ErrRangeError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvErrRangeError},
		{RegisteredFunctionDefinitionName: "gostrconv.ErrSyntaxError", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvErrSyntaxError},
		{RegisteredFunctionDefinitionName: "gostrconv.FormatBool", RegisteredFunctionDefinitionInputs: "bool", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvFormatBool},
		{RegisteredFunctionDefinitionName: "gostrconv.FormatFloat", RegisteredFunctionDefinitionInputs: "f64 ui8 i32 i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvFormatFloat},
		{RegisteredFunctionDefinitionName: "gostrconv.FormatInt", RegisteredFunctionDefinitionInputs: "i64 i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvFormatInt},
		{RegisteredFunctionDefinitionName: "gostrconv.FormatUint", RegisteredFunctionDefinitionInputs: "ui64 i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvFormatUint},
		{RegisteredFunctionDefinitionName: "gostrconv.IsGraphic", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGostrconvIsGraphic, RegisteredFunctionDefinitionVmRun: vmGostrconvIsGraphic},
		{RegisteredFunctionDefinitionName: "gostrconv.IsPrint", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGostrconvIsPrint, RegisteredFunctionDefinitionVmRun: vmGostrconvIsPrint},
		{RegisteredFunctionDefinitionName: "gostrconv.Itoa", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvItoa},
		{RegisteredFunctionDefinitionName: "gostrconv.ParseBool", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "bool str", RegisteredFunctionDefinitionRun: opGostrconvParseBool},
		{RegisteredFunctionDefinitionName: "gostrconv.ParseFloat", RegisteredFunctionDefinitionInputs: "str i32", RegisteredFunctionDefinitionOutputs: "f64 str", RegisteredFunctionDefinitionRun: opGostrconvParseFloat},
		{RegisteredFunctionDefinitionName: "gostrconv.ParseInt", RegisteredFunctionDefinitionInputs: "str i32 i32", RegisteredFunctionDefinitionOutputs: "i64 str", RegisteredFunctionDefinitionRun: opGostrconvParseInt},
		{RegisteredFunctionDefinitionName: "gostrconv.ParseUint", RegisteredFunctionDefinitionInputs: "str i32 i32", RegisteredFunctionDefinitionOutputs: "ui64 str", RegisteredFunctionDefinitionRun: opGostrconvParseUint},
		{RegisteredFunctionDefinitionName: "gostrconv.Quote", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuote},
		{RegisteredFunctionDefinitionName: "gostrconv.QuoteRune", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuoteRune},
		{RegisteredFunctionDefinitionName: "gostrconv.QuoteRuneToASCII", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuoteRuneToASCII},
		{RegisteredFunctionDefinitionName: "gostrconv.QuoteRuneToGraphic", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuoteRuneToGraphic},
		{RegisteredFunctionDefinitionName: "gostrconv.QuoteToASCII", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuoteToASCII},
		{RegisteredFunctionDefinitionName: "gostrconv.QuoteToGraphic", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGostrconvQuoteToGraphic},
		{RegisteredFunctionDefinitionName: "gostrconv.QuotedPrefix", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str str", RegisteredFunctionDefinitionRun: opGostrconvQuotedPrefix},
		{RegisteredFunctionDefinitionName: "gostrconv.Unquote", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str str", RegisteredFunctionDefinitionRun: opGostrconvUnquote},
		{RegisteredFunctionDefinitionName: "gostrconv.UnquoteChar", RegisteredFunctionDefinitionInputs: "str ui8", RegisteredFunctionDefinitionOutputs: "i32 bool str str", RegisteredFunctionDefinitionRun: opGostrconvUnquoteChar},
	}
}

// opGostrconvAppendBool is strconv.AppendBool, func(dst []byte, b bool) []byte.
func opGostrconvAppendBool(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].BoolGet(prgrm)
	output0 := strconv.AppendBool(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendFloat is strconv.AppendFloat, func(dst []byte, f float64, fmt byte, prec int, bitSize int) []byte.
func opGostrconvAppendFloat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].F64Get(prgrm)
	input2 := byte(inputs[2].UI8Get(prgrm))
	input3 := int(inputs[3].I32Get(prgrm))
	input4 := int(inputs[4].I32Get(prgrm))
	output0 := strconv.AppendFloat(input0, input1, input2, input3, input4)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendInt is strconv.AppendInt, func(dst []byte, i int64, base int) []byte.
func opGostrconvAppendInt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].I64Get(prgrm)
	input2 := int(inputs[2].I32Get(prgrm))
	output0 := strconv.AppendInt(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuote is strconv.AppendQuote, func(dst []byte, s string) []byte.
func opGostrconvAppendQuote(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := strconv.AppendQuote(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuoteRune is strconv.AppendQuoteRune, func(dst []byte, r rune) []byte.
func opGostrconvAppendQuoteRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := strconv.AppendQuoteRune(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuoteRuneToASCII is strconv.AppendQuoteRuneToASCII, func(dst []byte, r rune) []byte.
func opGostrconvAppendQuoteRuneToASCII(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := strconv.AppendQuoteRuneToASCII(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuoteRuneToGraphic is strconv.AppendQuoteRuneToGraphic, func(dst []byte, r rune) []byte.
func opGostrconvAppendQuoteRuneToGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := strconv.AppendQuoteRuneToGraphic(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuoteToASCII is strconv.AppendQuoteToASCII, func(dst []byte, s string) []byte.
func opGostrconvAppendQuoteToASCII(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := strconv.AppendQuoteToASCII(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendQuoteToGraphic is strconv.AppendQuoteToGraphic, func(dst []byte, s string) []byte.
func opGostrconvAppendQuoteToGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := string(inputs[1].StrBytesGet(prgrm))
	output0 := strconv.AppendQuoteToGraphic(input0, input1)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAppendUint is strconv.AppendUint, func(dst []byte, i uint64, base int) []byte.
func opGostrconvAppendUint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := sliceUI8Read(prgrm, &inputs[0])
	input1 := inputs[1].UI64Get(prgrm)
	input2 := int(inputs[2].I32Get(prgrm))
	output0 := strconv.AppendUint(input0, input1, input2)
	sliceUI8WriteBack(prgrm, &inputs[0], input0)
	sliceUI8Output(prgrm, &outputs[0], output0)
}

// opGostrconvAtoi is strconv.Atoi, func(s string) (int, error).
func opGostrconvAtoi(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := strconvAtoiInI32RangeFof(input0)
	outputs[0].I32Set(prgrm, int32(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvCanBackquote is strconv.CanBackquote, func(s string) bool.
func opGostrconvCanBackquote(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := strconv.CanBackquote(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// opGostrconvErrRangeError is strconv.ErrRange.Error, func() string.
func opGostrconvErrRangeError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := strconv.ErrRange.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvErrSyntaxError is strconv.ErrSyntax.Error, func() string.
func opGostrconvErrSyntaxError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := strconv.ErrSyntax.Error()
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvFormatBool is strconv.FormatBool, func(b bool) string.
func opGostrconvFormatBool(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].BoolGet(prgrm)
	output0 := strconv.FormatBool(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvFormatFloat is strconv.FormatFloat, func(f float64, fmt byte, prec int, bitSize int) string.
func opGostrconvFormatFloat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].F64Get(prgrm)
	input1 := byte(inputs[1].UI8Get(prgrm))
	input2 := int(inputs[2].I32Get(prgrm))
	input3 := int(inputs[3].I32Get(prgrm))
	output0 := strconv.FormatFloat(input0, input1, input2, input3)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvFormatInt is strconv.FormatInt, func(i int64, base int) string.
func opGostrconvFormatInt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].I64Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := strconv.FormatInt(input0, input1)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvFormatUint is strconv.FormatUint, func(i uint64, base int) string.
func opGostrconvFormatUint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := inputs[0].UI64Get(prgrm)
	input1 := int(inputs[1].I32Get(prgrm))
	output0 := strconv.FormatUint(input0, input1)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvIsGraphic is strconv.IsGraphic, func(r rune) bool.
func opGostrconvIsGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := strconv.IsGraphic(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGostrconvIsGraphic is the vm form of opGostrconvIsGraphic.
func vmGostrconvIsGraphic(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := strconv.IsGraphic(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGostrconvIsPrint is strconv.IsPrint, func(r rune) bool.
func opGostrconvIsPrint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := strconv.IsPrint(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGostrconvIsPrint is the vm form of opGostrconvIsPrint.
func vmGostrconvIsPrint(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := strconv.IsPrint(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGostrconvItoa is strconv.Itoa, func(i int) string.
func opGostrconvItoa(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	output0 := strconv.Itoa(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvParseBool is strconv.ParseBool, func(str string) (bool, error).
func opGostrconvParseBool(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := strconv.ParseBool(input0)
	outputs[0].BoolSet(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvParseFloat is strconv.ParseFloat, func(s string, bitSize int) (float64, error).
func opGostrconvParseFloat(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := int(inputs[1].I32Get(prgrm))
	output0, output1 := strconv.ParseFloat(input0, input1)
	outputs[0].F64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvParseInt is strconv.ParseInt, func(s string, base int, bitSize int) (i int64, err error).
func opGostrconvParseInt(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := int(inputs[1].I32Get(prgrm))
	input2 := int(inputs[2].I32Get(prgrm))
	output0, output1 := strconv.ParseInt(input0, input1, input2)
	outputs[0].I64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvParseUint is strconv.ParseUint, func(s string, base int, bitSize int) (uint64, error).
func opGostrconvParseUint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := int(inputs[1].I32Get(prgrm))
	input2 := int(inputs[2].I32Get(prgrm))
	output0, output1 := strconv.ParseUint(input0, input1, input2)
	outputs[0].UI64Set(prgrm, output0)
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvQuote is strconv.Quote, func(s string) string.
func opGostrconvQuote(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := strconv.Quote(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuoteRune is strconv.QuoteRune, func(r rune) string.
func opGostrconvQuoteRune(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := strconv.QuoteRune(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuoteRuneToASCII is strconv.QuoteRuneToASCII, func(r rune) string.
func opGostrconvQuoteRuneToASCII(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := strconv.QuoteRuneToASCII(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuoteRuneToGraphic is strconv.QuoteRuneToGraphic, func(r rune) string.
func opGostrconvQuoteRuneToGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := strconv.QuoteRuneToGraphic(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuoteToASCII is strconv.QuoteToASCII, func(s string) string.
func opGostrconvQuoteToASCII(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := strconv.QuoteToASCII(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuoteToGraphic is strconv.QuoteToGraphic, func(s string) string.
func opGostrconvQuoteToGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := strconv.QuoteToGraphic(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGostrconvQuotedPrefix is strconv.QuotedPrefix, func(s string) (string, error).
func opGostrconvQuotedPrefix(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := strconv.QuotedPrefix(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvUnquote is strconv.Unquote, func(s string) (string, error).
func opGostrconvUnquote(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0, output1 := strconv.Unquote(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
	errorOutput(prgrm, &outputs[1], output1)
}

// opGostrconvUnquoteChar is strconv.UnquoteChar, func(s string, quote byte) (value rune, multibyte bool, tail string, err error).
func opGostrconvUnquoteChar(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	input1 := byte(inputs[1].UI8Get(prgrm))
	output0, output1, output2, output3 := strconv.UnquoteChar(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
	outputs[1].BoolSet(prgrm, output1)
	outputs[2].StrBytesSet(prgrm, []byte(output2))
	errorOutput(prgrm, &outputs[3], output3)
}
