package gostd

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// GoStandardLibraryMakeFof is the bound Go packages as one library with no --enable name,
// as each function reads only its inputs. The object references of a run
// are dropped when it ends.
func GoStandardLibraryMakeFof() extension.RegisteredLibraryDefinition {
	var functions []extension.RegisteredFunctionDefinition
	functions = append(functions, goadler32Functions()...)
	functions = append(functions, gobase64Functions()...)
	functions = append(functions, gobinaryFunctions()...)
	functions = append(functions, gobitsFunctions()...)
	functions = append(functions, gobufioFunctions()...)
	functions = append(functions, gobytesFunctions()...)
	functions = append(functions, gocrc32Functions()...)
	functions = append(functions, gocrc64Functions()...)
	functions = append(functions, goflateFunctions()...)
	functions = append(functions, gofnvFunctions()...)
	functions = append(functions, gogzipFunctions()...)
	functions = append(functions, gohexFunctions()...)
	functions = append(functions, gohtmlFunctions()...)
	functions = append(functions, goioFunctions()...)
	functions = append(functions, golistFunctions()...)
	functions = append(functions, gomathFunctions()...)
	functions = append(functions, gomd5Functions()...)
	functions = append(functions, gopathFunctions()...)
	functions = append(functions, gosha1Functions()...)
	functions = append(functions, gosha256Functions()...)
	functions = append(functions, gosha512Functions()...)
	functions = append(functions, gosortFunctions()...)
	functions = append(functions, gostrconvFunctions()...)
	functions = append(functions, gostringsFunctions()...)
	functions = append(functions, gotimeFunctions()...)
	functions = append(functions, gounicodeFunctions()...)
	functions = append(functions, goutf16Functions()...)
	functions = append(functions, goutf8Functions()...)
	return extension.RegisteredLibraryDefinition{RegisteredLibraryDefinitionProgramsConcurrent: true, RegisteredLibraryDefinitionProgramRunEnd: objectReferenceTableDrop, RegisteredLibraryDefinitionFunctions: functions}
}

// sliceF64Read returns a copy of the elements of a CX slice input.
func sliceF64Read(prgrm *ast.CXProgram, input *ast.CXValue) []float64 {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 8)
	values := make([]float64, len(elements)/8)
	for index := range values {
		values[index] = valuetypes.F64Read(elements, valuetypes.IntToPtrCast(index*8))
	}
	return values
}

// sliceF64WriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func sliceF64WriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []float64) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 8)
	for index := 0; index < len(values) && (index+1)*8 <= len(elements); index++ {
		valuetypes.F64Write(elements, valuetypes.IntToPtrCast(index*8), values[index])
	}
}

// sliceI32Read returns a copy of the elements of a CX slice input.
func sliceI32Read(prgrm *ast.CXProgram, input *ast.CXValue) []int32 {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 4)
	values := make([]int32, len(elements)/4)
	for index := range values {
		values[index] = valuetypes.I32Read(elements, valuetypes.IntToPtrCast(index*4))
	}
	return values
}

// sliceI32WriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func sliceI32WriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []int32) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 4)
	for index := 0; index < len(values) && (index+1)*4 <= len(elements); index++ {
		valuetypes.I32Write(elements, valuetypes.IntToPtrCast(index*4), values[index])
	}
}

// sliceI32Output writes a new CX slice holding values to output.
// GCREACH: allocates the output slice, which adds to the GC pressure, see
// docs/GarbageCollector.md.
func sliceI32Output(prgrm *ast.CXProgram, output *ast.CXValue, values []int32) {
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(len(values)), 4)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	elements := ast.SliceElementsGet(prgrm, slice, 4)
	for index := range values {
		valuetypes.I32Write(elements, valuetypes.IntToPtrCast(index*4), values[index])
	}
	output.PtrSet(prgrm, slice)
}

// sliceIntRead returns a copy of the elements of a CX slice input.
func sliceIntRead(prgrm *ast.CXProgram, input *ast.CXValue) []int {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 4)
	values := make([]int, len(elements)/4)
	for index := range values {
		values[index] = int(valuetypes.I32Read(elements, valuetypes.IntToPtrCast(index*4)))
	}
	return values
}

// sliceIntWriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func sliceIntWriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []int) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 4)
	for index := 0; index < len(values) && (index+1)*4 <= len(elements); index++ {
		valuetypes.I32Write(elements, valuetypes.IntToPtrCast(index*4), int32(values[index]))
	}
}

// sliceUI16Read returns a copy of the elements of a CX slice input.
func sliceUI16Read(prgrm *ast.CXProgram, input *ast.CXValue) []uint16 {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 2)
	values := make([]uint16, len(elements)/2)
	for index := range values {
		values[index] = valuetypes.UI16Read(elements, valuetypes.IntToPtrCast(index*2))
	}
	return values
}

// sliceUI16WriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func sliceUI16WriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []uint16) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 2)
	for index := 0; index < len(values) && (index+1)*2 <= len(elements); index++ {
		valuetypes.UI16Write(elements, valuetypes.IntToPtrCast(index*2), values[index])
	}
}

// sliceUI16Output writes a new CX slice holding values to output.
// GCREACH: allocates the output slice, which adds to the GC pressure, see
// docs/GarbageCollector.md.
func sliceUI16Output(prgrm *ast.CXProgram, output *ast.CXValue, values []uint16) {
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(len(values)), 2)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	elements := ast.SliceElementsGet(prgrm, slice, 2)
	for index := range values {
		valuetypes.UI16Write(elements, valuetypes.IntToPtrCast(index*2), values[index])
	}
	output.PtrSet(prgrm, slice)
}

// sliceUI8Read returns a copy of the elements of a CX slice input.
func sliceUI8Read(prgrm *ast.CXProgram, input *ast.CXValue) []uint8 {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 1)
	values := make([]uint8, len(elements)/1)
	for index := range values {
		values[index] = valuetypes.UI8Read(elements, valuetypes.IntToPtrCast(index*1))
	}
	return values
}

// sliceUI8WriteBack writes values back into the elements of a CX slice
// input, as a Go function that sorts or fills its slice changes it.
func sliceUI8WriteBack(prgrm *ast.CXProgram, input *ast.CXValue, values []uint8) {
	elements := ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), 1)
	for index := 0; index < len(values) && (index+1)*1 <= len(elements); index++ {
		valuetypes.UI8Write(elements, valuetypes.IntToPtrCast(index*1), values[index])
	}
}

// sliceUI8Output writes a new CX slice holding values to output.
// GCREACH: allocates the output slice, which adds to the GC pressure, see
// docs/GarbageCollector.md.
func sliceUI8Output(prgrm *ast.CXProgram, output *ast.CXValue, values []uint8) {
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(len(values)), 1)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	elements := ast.SliceElementsGet(prgrm, slice, 1)
	for index := range values {
		valuetypes.UI8Write(elements, valuetypes.IntToPtrCast(index*1), values[index])
	}
	output.PtrSet(prgrm, slice)
}
