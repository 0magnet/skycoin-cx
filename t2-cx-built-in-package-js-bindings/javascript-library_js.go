// VIOLATION HOST-134: P, runs JavaScript of the page without a limit once enabled. It needs the new command
// cx-host-abi.javascript_function-call.

package javascript

import (
	"math"
	"syscall/js"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// LibraryName is the name --enable takes for sys/js.
const LibraryName = "js"

// BrowserJavascriptLibraryMakeFof is sys/js for a js/wasm host to register with
// extension.LibraryRegisterFon or cx.CommandWithLibrariesExecuteFon.
func BrowserJavascriptLibraryMakeFof() extension.RegisteredLibraryDefinition {
	return extension.RegisteredLibraryDefinition{
		RegisteredLibraryDefinitionName:   LibraryName,
		RegisteredLibraryDefinitionRunEnd: valueReferenceTableReset,
		RegisteredLibraryDefinitionFunctions: []extension.RegisteredFunctionDefinition{
			{RegisteredFunctionDefinitionName: "js.Global", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGlobal},
			{RegisteredFunctionDefinitionName: "js.PropertyGet", RegisteredFunctionDefinitionInputs: "i32 str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opPropertyGet},
			{RegisteredFunctionDefinitionName: "js.PropertySet", RegisteredFunctionDefinitionInputs: "i32 str i32", RegisteredFunctionDefinitionRun: opPropertySet},
			{RegisteredFunctionDefinitionName: "js.IndexGet", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opIndexGet},
			{RegisteredFunctionDefinitionName: "js.IndexSet", RegisteredFunctionDefinitionInputs: "i32 i32 i32", RegisteredFunctionDefinitionRun: opIndexSet},
			{RegisteredFunctionDefinitionName: "js.MethodCall", RegisteredFunctionDefinitionInputs: "i32 str []i32", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opMethodCall},
			{RegisteredFunctionDefinitionName: "js.FunctionInvoke", RegisteredFunctionDefinitionInputs: "i32 []i32", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opFunctionInvoke},
			{RegisteredFunctionDefinitionName: "js.ConstructorNew", RegisteredFunctionDefinitionInputs: "i32 []i32", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opConstructorNew},
			{RegisteredFunctionDefinitionName: "js.ValueRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opValueRelease},
			{RegisteredFunctionDefinitionName: "js.ValueOfF64", RegisteredFunctionDefinitionInputs: "f64", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfF64},
			{RegisteredFunctionDefinitionName: "js.ValueOfI32", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfI32},
			{RegisteredFunctionDefinitionName: "js.ValueOfStr", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfStr},
			{RegisteredFunctionDefinitionName: "js.ValueOfBool", RegisteredFunctionDefinitionInputs: "bool", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfBool},
			{RegisteredFunctionDefinitionName: "js.ValueOfF32Slice", RegisteredFunctionDefinitionInputs: "[]f32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfF32Slice},
			{RegisteredFunctionDefinitionName: "js.ValueOfUI8Slice", RegisteredFunctionDefinitionInputs: "[]ui8", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueOfUI8Slice},
			{RegisteredFunctionDefinitionName: "js.ValueF64", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opValueF64},
			{RegisteredFunctionDefinitionName: "js.ValueI32", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueI32},
			{RegisteredFunctionDefinitionName: "js.ValueStr", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opValueStr},
			{RegisteredFunctionDefinitionName: "js.ValueBool", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opValueBool},
			{RegisteredFunctionDefinitionName: "js.ValueTypeCode", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueTypeCode},
			{RegisteredFunctionDefinitionName: "js.ValueLengthCount", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opValueLengthCount},
			{RegisteredFunctionDefinitionName: "js.ValueF32Slice", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]f32", RegisteredFunctionDefinitionRun: opValueF32Slice},
			{RegisteredFunctionDefinitionName: "js.ValueUI8Slice", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "[]ui8", RegisteredFunctionDefinitionRun: opValueUI8Slice},
			{RegisteredFunctionDefinitionName: "js.ValueEqual", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "bool", RegisteredFunctionDefinitionRun: opValueEqual},
			{RegisteredFunctionDefinitionName: "js.FunctionMake", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opFunctionMake},
			{RegisteredFunctionDefinitionName: "js.FunctionCallNext", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opFunctionCallNext},
			{RegisteredFunctionDefinitionName: "js.PromiseAwait", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32 bool", RegisteredFunctionDefinitionRun: opPromiseAwait},
			{RegisteredFunctionDefinitionName: "js.FrameWait", RegisteredFunctionDefinitionOutputs: "f64", RegisteredFunctionDefinitionRun: opFrameWait},
			{RegisteredFunctionDefinitionName: "js.WebglContext", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opWebglContext},
			{RegisteredFunctionDefinitionName: "js.WebglTexture", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opWebglTexture},
		},
	}
}

func opGlobal(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, ValueReferenceGlobal)
}

func opPropertyGet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	targetObject := valueOfReference(inputs[0].I32Get(prgrm))
	if !objectUsable(targetObject) {
		outputs[0].I32Set(prgrm, ValueReferenceUndefined)
		return
	}
	outputs[0].I32Set(prgrm, valueReferenceAdd(targetObject.Get(string(inputs[1].StrBytesGet(prgrm)))))
}

func opPropertySet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if targetObject := valueOfReference(inputs[0].I32Get(prgrm)); objectUsable(targetObject) {
		targetObject.Set(string(inputs[1].StrBytesGet(prgrm)), valueOfReference(inputs[2].I32Get(prgrm)))
	}
}

func opIndexGet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	targetObject := valueOfReference(inputs[0].I32Get(prgrm))
	if !objectUsable(targetObject) {
		outputs[0].I32Set(prgrm, ValueReferenceUndefined)
		return
	}
	outputs[0].I32Set(prgrm, valueReferenceAdd(targetObject.Index(int(inputs[1].I32Get(prgrm)))))
}

func opIndexSet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if targetObject := valueOfReference(inputs[0].I32Get(prgrm)); objectUsable(targetObject) {
		targetObject.SetIndex(int(inputs[1].I32Get(prgrm)), valueOfReference(inputs[2].I32Get(prgrm)))
	}
}

// argumentsArray returns a JavaScript array of the values of references.
func argumentsArray(references []int32) js.Value {
	values := make([]any, len(references))
	for index, reference := range references {
		values[index] = valueOfReference(reference)
	}
	return js.Global().Get("Array").Call("of", values...)
}

// VIOLATION: state outside a value passed in. Owner: t2-cx-built-in-package-js-bindings;
// made once, the JavaScript function that turns an exception into a result.
var exceptionCatchingApply js.Value

// callCatching runs kind 0, a call of function with thisValue, or kind 1, a
// new of function, and returns the result, or the exception and false. A Go
// panic from an exception would end the run, so the try is in JavaScript.
func callCatching(kind int, function, thisValue js.Value, arguments js.Value) (js.Value, bool) {
	if exceptionCatchingApply.IsUndefined() {
		exceptionCatchingApply = js.Global().Get("Function").New("kind", "callee", "self", "args",
			"try { return [true, kind === 1 ? Reflect.construct(callee, args) : Reflect.apply(callee, self, args)]; } catch (e) { return [false, e]; }")
	}
	outcome := exceptionCatchingApply.Invoke(kind, function, thisValue, arguments)
	return outcome.Index(1), outcome.Index(0).Bool()
}

func outcomeSet(prgrm *ast.CXProgram, outputs []ast.CXValue, callResult js.Value, completed bool) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(callResult))
	outputs[1].BoolSet(prgrm, !completed)
}

// opMethodCall calls the method of an object. Its second output is true when
// the call threw, and the first is then the exception.
func opMethodCall(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	targetObject := valueOfReference(inputs[0].I32Get(prgrm))
	var method js.Value
	if objectUsable(targetObject) {
		method = targetObject.Get(string(inputs[1].StrBytesGet(prgrm)))
	}
	callResult, completed := callCatching(0, method, targetObject, argumentsArray(inputs[2].SliceI32Get(prgrm)))
	outcomeSet(prgrm, outputs, callResult, completed)
}

func opFunctionInvoke(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	callResult, completed := callCatching(0, valueOfReference(inputs[0].I32Get(prgrm)), js.Undefined(), argumentsArray(inputs[1].SliceI32Get(prgrm)))
	outcomeSet(prgrm, outputs, callResult, completed)
}

func opConstructorNew(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	callResult, completed := callCatching(1, valueOfReference(inputs[0].I32Get(prgrm)), js.Undefined(), argumentsArray(inputs[1].SliceI32Get(prgrm)))
	outcomeSet(prgrm, outputs, callResult, completed)
}

func opValueRelease(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	valueReferenceRelease(inputs[0].I32Get(prgrm))
}

func opValueOfF64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(js.ValueOf(inputs[0].F64Get(prgrm))))
}

func opValueOfI32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(js.ValueOf(int(inputs[0].I32Get(prgrm)))))
}

func opValueOfStr(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(js.ValueOf(string(inputs[0].StrBytesGet(prgrm)))))
}

func opValueOfBool(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(js.ValueOf(inputs[0].BoolGet(prgrm))))
}

// sliceBytesInput returns the bytes of the elements of a slice input.
func sliceBytesInput(prgrm *ast.CXProgram, input *ast.CXValue, elementSizeBytes valuetypes.CxMemoryAddress) []byte {
	return ast.SliceElementsGet(prgrm, input.PtrGet(prgrm), elementSizeBytes)
}

// typedArrayOfBytes returns a new typed array of the constructor named
// arrayName holding a copy of content, little endian as wasm memory is.
func typedArrayOfBytes(arrayName string, content []byte) js.Value {
	bytesArray := js.Global().Get("Uint8Array").New(len(content))
	js.CopyBytesToJS(bytesArray, content)
	if arrayName == "Uint8Array" {
		return bytesArray
	}
	return js.Global().Get(arrayName).New(bytesArray.Get("buffer"))
}

func opValueOfF32Slice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(typedArrayOfBytes("Float32Array", sliceBytesInput(prgrm, &inputs[0], 4))))
}

func opValueOfUI8Slice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, valueReferenceAdd(typedArrayOfBytes("Uint8Array", sliceBytesInput(prgrm, &inputs[0], 1))))
}

func opValueF64(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	javascriptValue := valueOfReference(inputs[0].I32Get(prgrm))
	numberRead := math.NaN()
	if javascriptValue.Type() == js.TypeNumber {
		numberRead = javascriptValue.Float()
	}
	outputs[0].F64Set(prgrm, numberRead)
}

// opValueI32 is the number truncated toward zero, 0 for a value that is not
// a number.
func opValueI32(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	javascriptValue := valueOfReference(inputs[0].I32Get(prgrm))
	var numberRead int32
	if javascriptValue.Type() == js.TypeNumber {
		numberRead = int32(javascriptValue.Float())
	}
	outputs[0].I32Set(prgrm, numberRead)
}

// opValueStr is String(value) of JavaScript.
func opValueStr(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	javascriptValue := valueOfReference(inputs[0].I32Get(prgrm))
	text := ""
	if javascriptValue.Type() == js.TypeString {
		text = javascriptValue.String()
	} else {
		text = js.Global().Call("String", javascriptValue).String()
	}
	outputs[0].StrBytesSet(prgrm, []byte(text))
}

func opValueBool(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, valueOfReference(inputs[0].I32Get(prgrm)).Truthy())
}

// opValueTypeCode is the js.Type of Go: 0 undefined, 1 null, 2 boolean,
// 3 number, 4 string, 5 symbol, 6 object and 7 function.
func opValueTypeCode(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, int32(valueOfReference(inputs[0].I32Get(prgrm)).Type()))
}

// opValueLengthCount is the length property, 0 when there is none.
func opValueLengthCount(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	javascriptValue := valueOfReference(inputs[0].I32Get(prgrm))
	var count int32
	if objectUsable(javascriptValue) {
		if lengthProperty := javascriptValue.Get("length"); lengthProperty.Type() == js.TypeNumber {
			count = int32(lengthProperty.Int())
		}
	}
	outputs[0].I32Set(prgrm, count)
}

// sliceOutputOfTypedArray writes a new CX slice with a copy of the elements
// of a typed array or array buffer view, elementSizeBytes each.
// GCREACH: allocates the output slice, which adds to the GC pressure, see
// docs/GarbageCollector.md.
func sliceOutputOfTypedArray(prgrm *ast.CXProgram, output *ast.CXValue, javascriptValue js.Value, elementSizeBytes int) {
	var count int
	var bytesView js.Value
	if objectUsable(javascriptValue) && javascriptValue.Get("buffer").Truthy() {
		byteCount := javascriptValue.Get("byteLength").Int()
		count = byteCount / elementSizeBytes
		bytesView = js.Global().Get("Uint8Array").New(javascriptValue.Get("buffer"), javascriptValue.Get("byteOffset"), count*elementSizeBytes)
	}
	slice := ast.SliceResizeEx(prgrm, 0, valuetypes.IntToPtrCast(count), valuetypes.IntToPtrCast(elementSizeBytes))
	if prgrm.RuntimeFaultRaised() {
		return
	}
	if count > 0 {
		js.CopyBytesToGo(ast.SliceElementsGet(prgrm, slice, valuetypes.IntToPtrCast(elementSizeBytes)), bytesView)
	}
	output.PtrSet(prgrm, slice)
}

func opValueF32Slice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	sliceOutputOfTypedArray(prgrm, &outputs[0], valueOfReference(inputs[0].I32Get(prgrm)), 4)
}

func opValueUI8Slice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	sliceOutputOfTypedArray(prgrm, &outputs[0], valueOfReference(inputs[0].I32Get(prgrm)), 1)
}

// opValueEqual is the === of JavaScript.
func opValueEqual(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].BoolSet(prgrm, valueOfReference(inputs[0].I32Get(prgrm)).Equal(valueOfReference(inputs[1].I32Get(prgrm))))
}

// opFunctionMake returns a JavaScript function that keeps the arguments of
// each call for FunctionCallNext and returns undefined. A CX program runs on
// one goroutine, so a call from the page waits until the program asks for
// it instead of running CX code in the middle of another call.
func opFunctionMake(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var reference int32
	function := js.FuncOf(func(this js.Value, arguments []js.Value) any {
		values := make([]any, len(arguments))
		for index, argument := range arguments {
			values[index] = argument
		}
		queue := append(valueReferences.ValueReferenceCallQueues[reference], js.Global().Get("Array").Call("of", values...))
		if len(queue) > functionCallQueueLimit {
			queue = queue[1:]
		}
		valueReferences.ValueReferenceCallQueues[reference] = queue
		return nil
	})
	reference = valueReferenceAdd(function.Value)
	valueReferences.ValueReferenceFunctions[reference] = function
	outputs[0].I32Set(prgrm, reference)
}

// opFunctionCallNext takes the oldest call of a function of FunctionMake and
// returns the array of its arguments and true, or undefined and false.
func opFunctionCallNext(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	reference := inputs[0].I32Get(prgrm)
	queue := valueReferences.ValueReferenceCallQueues[reference]
	if len(queue) == 0 {
		outputs[0].I32Set(prgrm, ValueReferenceUndefined)
		outputs[1].BoolSet(prgrm, false)
		return
	}
	valueReferences.ValueReferenceCallQueues[reference] = queue[1:]
	outputs[0].I32Set(prgrm, valueReferenceAdd(queue[0]))
	outputs[1].BoolSet(prgrm, true)
}

// opPromiseAwait waits for a promise, or any value as Promise.resolve takes
// it, and returns its value and true, or the reason it was rejected and
// false. The page runs while the program waits.
func opPromiseAwait(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	settled := make(chan struct{})
	var callResult js.Value
	var fulfilled bool
	onFulfilled := js.FuncOf(func(this js.Value, arguments []js.Value) any {
		callResult, fulfilled = arguments[0], true
		close(settled)
		return nil
	})
	onRejected := js.FuncOf(func(this js.Value, arguments []js.Value) any {
		callResult = arguments[0]
		close(settled)
		return nil
	})
	js.Global().Get("Promise").Call("resolve", valueOfReference(inputs[0].I32Get(prgrm))).Call("then", onFulfilled, onRejected)
	previous := prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHostAnswerWait)
	<-settled
	prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
	onFulfilled.Release()
	onRejected.Release()
	outputs[0].I32Set(prgrm, valueReferenceAdd(callResult))
	outputs[1].BoolSet(prgrm, fulfilled)
}

// opFrameWait waits for the next animation frame, or 16 ms where there is
// none as in Node, so the page draws and runs its events, and returns the
// time of the frame in milliseconds.
func opFrameWait(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	frame := make(chan float64, 1)
	callback := js.FuncOf(func(this js.Value, arguments []js.Value) any {
		milliseconds := js.Global().Get("performance").Call("now").Float()
		if len(arguments) > 0 && arguments[0].Type() == js.TypeNumber {
			milliseconds = arguments[0].Float()
		}
		frame <- milliseconds
		return nil
	})
	if requestFrame := js.Global().Get("requestAnimationFrame"); requestFrame.Type() == js.TypeFunction {
		requestFrame.Invoke(callback)
	} else {
		js.Global().Call("setTimeout", callback, 16)
	}
	previous := prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(runstate.CxRunStateCodeScreenFrameWait)
	milliseconds := <-frame
	prgrm.ProgramRun.CxIrRunState.CxRunStateCodeSet(previous)
	callback.Release()
	outputs[0].F64Set(prgrm, milliseconds)
}
