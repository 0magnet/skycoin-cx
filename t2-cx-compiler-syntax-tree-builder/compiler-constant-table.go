package astbuild

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CompilerConstantTable holds the constants of the built-in packages.
// The host fills it once, and any number of compiles read it.
type CompilerConstantTable struct {
	CompilerConstantTableNames  ast.NativeNameIndex
	CompilerConstantTableByCode map[int]CompilerConstant
}

// constPointerSizeCode is the code of cx.PointerSize, after the exit codes.
const constPointerSizeCode = valuetypes.CXRuntimeNotImplemented + 1

// CompilerConstantTableMakeFof returns a table with the cx.* constants.
func CompilerConstantTableMakeFof() *CompilerConstantTable {
	table := &CompilerConstantTable{CompilerConstantTableByCode: map[int]CompilerConstant{}}
	table.CompilerConstantTableI32AddFon(valuetypes.CXSuccess, "cx.SUCCESS", valuetypes.CXSuccess)
	table.CompilerConstantTableI32AddFon(valuetypes.CXCompilationError, "cx.COMPILATION_ERROR", valuetypes.CXCompilationError)
	table.CompilerConstantTableI32AddFon(valuetypes.CXPanic, "cx.PANIC", valuetypes.CXPanic)
	table.CompilerConstantTableI32AddFon(valuetypes.CXInternalError, "cx.INTERNAL_ERROR", valuetypes.CXInternalError)
	table.CompilerConstantTableI32AddFon(valuetypes.CXAssert, "cx.ASSERT", valuetypes.CXAssert)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeError, "cx.RUNTIME_ERROR", valuetypes.CXRuntimeError)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeStackOverflowError, "cx.RUNTIME_STACK_OVERFLOW_ERROR", valuetypes.CXRuntimeStackOverflowError)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeHeapExhaustedError, "cx.RUNTIME_HEAP_EXHAUSTED_ERROR", valuetypes.CXRuntimeHeapExhaustedError)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeInvalidArgument, "cx.RUNTIME_INVALID_ARGUMENT", valuetypes.CXRuntimeInvalidArgument)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeSliceIndexOutOfRange, "cx.RUNTIME_SLICE_INDEX_OUT_OF_RANGE", valuetypes.CXRuntimeSliceIndexOutOfRange)
	table.CompilerConstantTableI32AddFon(valuetypes.CXRuntimeNotImplemented, "cx.RUNTIME_NOT_IMPLEMENTED", valuetypes.CXRuntimeNotImplemented)
	table.CompilerConstantTableI32AddFon(constPointerSizeCode, "cx.POINTER_SIZE", int32(valuetypes.PointerSizeBytes))
	return table
}

// CompilerConstantTableI32AddFon adds the i32 constant constantName with its code.
func (table *CompilerConstantTable) CompilerConstantTableI32AddFon(code int, constantName opcodetable.CXBuiltinName, constantI32 int32) {
	var memory [4]byte
	valuetypes.I32Write(memory[:], 0, constantI32)
	table.CompilerConstantTableNames.NativeNameIndexAdd(code, constantName)
	table.CompilerConstantTableByCode[code] = CompilerConstant{CompilerConstantBytes: memory[:], CompilerConstantTypeCode: valuetypes.CxTypeCodeI32}
}
