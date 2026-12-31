package gostd

import (
	"unicode"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gounicodeFunctions are the functions of unicode that CX calls as sys/gounicode.
func gounicodeFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gounicode.AzeriCaseToLower", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeAzeriCaseToLower, RegisteredFunctionDefinitionVmRun: vmGounicodeAzeriCaseToLower},
		{RegisteredFunctionDefinitionName: "gounicode.AzeriCaseToTitle", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeAzeriCaseToTitle, RegisteredFunctionDefinitionVmRun: vmGounicodeAzeriCaseToTitle},
		{RegisteredFunctionDefinitionName: "gounicode.AzeriCaseToUpper", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeAzeriCaseToUpper, RegisteredFunctionDefinitionVmRun: vmGounicodeAzeriCaseToUpper},
		{RegisteredFunctionDefinitionName: "gounicode.IsControl", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsControl, RegisteredFunctionDefinitionVmRun: vmGounicodeIsControl},
		{RegisteredFunctionDefinitionName: "gounicode.IsDigit", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsDigit, RegisteredFunctionDefinitionVmRun: vmGounicodeIsDigit},
		{RegisteredFunctionDefinitionName: "gounicode.IsGraphic", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsGraphic, RegisteredFunctionDefinitionVmRun: vmGounicodeIsGraphic},
		{RegisteredFunctionDefinitionName: "gounicode.IsLetter", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsLetter, RegisteredFunctionDefinitionVmRun: vmGounicodeIsLetter},
		{RegisteredFunctionDefinitionName: "gounicode.IsLower", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsLower, RegisteredFunctionDefinitionVmRun: vmGounicodeIsLower},
		{RegisteredFunctionDefinitionName: "gounicode.IsMark", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsMark, RegisteredFunctionDefinitionVmRun: vmGounicodeIsMark},
		{RegisteredFunctionDefinitionName: "gounicode.IsNumber", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsNumber, RegisteredFunctionDefinitionVmRun: vmGounicodeIsNumber},
		{RegisteredFunctionDefinitionName: "gounicode.IsPrint", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsPrint, RegisteredFunctionDefinitionVmRun: vmGounicodeIsPrint},
		{RegisteredFunctionDefinitionName: "gounicode.IsPunct", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsPunct, RegisteredFunctionDefinitionVmRun: vmGounicodeIsPunct},
		{RegisteredFunctionDefinitionName: "gounicode.IsSpace", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsSpace, RegisteredFunctionDefinitionVmRun: vmGounicodeIsSpace},
		{RegisteredFunctionDefinitionName: "gounicode.IsSymbol", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsSymbol, RegisteredFunctionDefinitionVmRun: vmGounicodeIsSymbol},
		{RegisteredFunctionDefinitionName: "gounicode.IsTitle", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsTitle, RegisteredFunctionDefinitionVmRun: vmGounicodeIsTitle},
		{RegisteredFunctionDefinitionName: "gounicode.IsUpper", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opGounicodeIsUpper, RegisteredFunctionDefinitionVmRun: vmGounicodeIsUpper},
		{RegisteredFunctionDefinitionName: "gounicode.SimpleFold", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeSimpleFold, RegisteredFunctionDefinitionVmRun: vmGounicodeSimpleFold},
		{RegisteredFunctionDefinitionName: "gounicode.To", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeTo, RegisteredFunctionDefinitionVmRun: vmGounicodeTo},
		{RegisteredFunctionDefinitionName: "gounicode.ToLower", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeToLower, RegisteredFunctionDefinitionVmRun: vmGounicodeToLower},
		{RegisteredFunctionDefinitionName: "gounicode.ToTitle", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeToTitle, RegisteredFunctionDefinitionVmRun: vmGounicodeToTitle},
		{RegisteredFunctionDefinitionName: "gounicode.ToUpper", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeToUpper, RegisteredFunctionDefinitionVmRun: vmGounicodeToUpper},
		{RegisteredFunctionDefinitionName: "gounicode.TurkishCaseToLower", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeTurkishCaseToLower, RegisteredFunctionDefinitionVmRun: vmGounicodeTurkishCaseToLower},
		{RegisteredFunctionDefinitionName: "gounicode.TurkishCaseToTitle", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeTurkishCaseToTitle, RegisteredFunctionDefinitionVmRun: vmGounicodeTurkishCaseToTitle},
		{RegisteredFunctionDefinitionName: "gounicode.TurkishCaseToUpper", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGounicodeTurkishCaseToUpper, RegisteredFunctionDefinitionVmRun: vmGounicodeTurkishCaseToUpper},
	}
}

// opGounicodeAzeriCaseToLower is unicode.AzeriCase.ToLower, func(r rune) rune.
func opGounicodeAzeriCaseToLower(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.AzeriCase.ToLower(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeAzeriCaseToLower is the vm form of opGounicodeAzeriCaseToLower.
func vmGounicodeAzeriCaseToLower(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.AzeriCase.ToLower(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeAzeriCaseToTitle is unicode.AzeriCase.ToTitle, func(r rune) rune.
func opGounicodeAzeriCaseToTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.AzeriCase.ToTitle(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeAzeriCaseToTitle is the vm form of opGounicodeAzeriCaseToTitle.
func vmGounicodeAzeriCaseToTitle(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.AzeriCase.ToTitle(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeAzeriCaseToUpper is unicode.AzeriCase.ToUpper, func(r rune) rune.
func opGounicodeAzeriCaseToUpper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.AzeriCase.ToUpper(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeAzeriCaseToUpper is the vm form of opGounicodeAzeriCaseToUpper.
func vmGounicodeAzeriCaseToUpper(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.AzeriCase.ToUpper(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeIsControl is unicode.IsControl, func(r rune) bool.
func opGounicodeIsControl(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsControl(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsControl is the vm form of opGounicodeIsControl.
func vmGounicodeIsControl(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsControl(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsDigit is unicode.IsDigit, func(r rune) bool.
func opGounicodeIsDigit(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsDigit(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsDigit is the vm form of opGounicodeIsDigit.
func vmGounicodeIsDigit(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsDigit(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsGraphic is unicode.IsGraphic, func(r rune) bool.
func opGounicodeIsGraphic(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsGraphic(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsGraphic is the vm form of opGounicodeIsGraphic.
func vmGounicodeIsGraphic(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsGraphic(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsLetter is unicode.IsLetter, func(r rune) bool.
func opGounicodeIsLetter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsLetter(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsLetter is the vm form of opGounicodeIsLetter.
func vmGounicodeIsLetter(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsLetter(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsLower is unicode.IsLower, func(r rune) bool.
func opGounicodeIsLower(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsLower(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsLower is the vm form of opGounicodeIsLower.
func vmGounicodeIsLower(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsLower(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsMark is unicode.IsMark, func(r rune) bool.
func opGounicodeIsMark(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsMark(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsMark is the vm form of opGounicodeIsMark.
func vmGounicodeIsMark(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsMark(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsNumber is unicode.IsNumber, func(r rune) bool.
func opGounicodeIsNumber(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsNumber(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsNumber is the vm form of opGounicodeIsNumber.
func vmGounicodeIsNumber(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsNumber(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsPrint is unicode.IsPrint, func(r rune) bool.
func opGounicodeIsPrint(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsPrint(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsPrint is the vm form of opGounicodeIsPrint.
func vmGounicodeIsPrint(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsPrint(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsPunct is unicode.IsPunct, func(r rune) bool.
func opGounicodeIsPunct(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsPunct(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsPunct is the vm form of opGounicodeIsPunct.
func vmGounicodeIsPunct(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsPunct(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsSpace is unicode.IsSpace, func(r rune) bool.
func opGounicodeIsSpace(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsSpace(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsSpace is the vm form of opGounicodeIsSpace.
func vmGounicodeIsSpace(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsSpace(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsSymbol is unicode.IsSymbol, func(r rune) bool.
func opGounicodeIsSymbol(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsSymbol(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsSymbol is the vm form of opGounicodeIsSymbol.
func vmGounicodeIsSymbol(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsSymbol(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsTitle is unicode.IsTitle, func(r rune) bool.
func opGounicodeIsTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsTitle(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsTitle is the vm form of opGounicodeIsTitle.
func vmGounicodeIsTitle(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsTitle(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeIsUpper is unicode.IsUpper, func(r rune) bool.
func opGounicodeIsUpper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.IsUpper(input0)
	outputs[0].BoolSet(prgrm, output0)
}

// vmGounicodeIsUpper is the vm form of opGounicodeIsUpper.
func vmGounicodeIsUpper(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.IsUpper(input0)
	valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(block+4), output0)
}

// opGounicodeSimpleFold is unicode.SimpleFold, func(r rune) rune.
func opGounicodeSimpleFold(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.SimpleFold(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeSimpleFold is the vm form of opGounicodeSimpleFold.
func vmGounicodeSimpleFold(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.SimpleFold(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeTo is unicode.To, func(_case int, r rune) rune.
func opGounicodeTo(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := int(inputs[0].I32Get(prgrm))
	input1 := rune(inputs[1].I32Get(prgrm))
	output0 := unicode.To(input0, input1)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeTo is the vm form of opGounicodeTo.
func vmGounicodeTo(memory []byte, block uint32) {
	input0 := int(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	input1 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+4)))
	output0 := unicode.To(input0, input1)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+8), int32(output0))
}

// opGounicodeToLower is unicode.ToLower, func(r rune) rune.
func opGounicodeToLower(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.ToLower(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeToLower is the vm form of opGounicodeToLower.
func vmGounicodeToLower(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.ToLower(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeToTitle is unicode.ToTitle, func(r rune) rune.
func opGounicodeToTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.ToTitle(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeToTitle is the vm form of opGounicodeToTitle.
func vmGounicodeToTitle(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.ToTitle(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeToUpper is unicode.ToUpper, func(r rune) rune.
func opGounicodeToUpper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.ToUpper(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeToUpper is the vm form of opGounicodeToUpper.
func vmGounicodeToUpper(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.ToUpper(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeTurkishCaseToLower is unicode.TurkishCase.ToLower, func(r rune) rune.
func opGounicodeTurkishCaseToLower(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.TurkishCase.ToLower(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeTurkishCaseToLower is the vm form of opGounicodeTurkishCaseToLower.
func vmGounicodeTurkishCaseToLower(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.TurkishCase.ToLower(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeTurkishCaseToTitle is unicode.TurkishCase.ToTitle, func(r rune) rune.
func opGounicodeTurkishCaseToTitle(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.TurkishCase.ToTitle(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeTurkishCaseToTitle is the vm form of opGounicodeTurkishCaseToTitle.
func vmGounicodeTurkishCaseToTitle(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.TurkishCase.ToTitle(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}

// opGounicodeTurkishCaseToUpper is unicode.TurkishCase.ToUpper, func(r rune) rune.
func opGounicodeTurkishCaseToUpper(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := rune(inputs[0].I32Get(prgrm))
	output0 := unicode.TurkishCase.ToUpper(input0)
	outputs[0].I32Set(prgrm, int32(output0))
}

// vmGounicodeTurkishCaseToUpper is the vm form of opGounicodeTurkishCaseToUpper.
func vmGounicodeTurkishCaseToUpper(memory []byte, block uint32) {
	input0 := rune(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(block+0)))
	output0 := unicode.TurkishCase.ToUpper(input0)
	valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(block+4), int32(output0))
}
