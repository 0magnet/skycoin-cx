// Package reflectopcodes holds the old loop form of the reflect library,
// the opcodes of opcodetable.OpcodeGroupReflect (decision D150). The vm and
// the native runtime read the same table from the data segment.
package reflectopcodes

import (
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	reflecttable "github.com/skycoin/skycoin-cx/t2-cx-core-reflecttable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// LibraryPrepare builds the type table of prgrm when it calls the reflect,
// the serialize or the meta library, before the old loop runs it, so no opcode builds anything.
func LibraryPrepare(prgrm *ast.CXProgram) {
	prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeReflect] = nil
	if ast.ReflectTableUsed(prgrm) {
		prgrm.ProgramReflectTableSet(ast.ReflectTableBuild(prgrm))
	}
}

// cxValueBytes returns the bytes of value in place in program memory, so a
// write reaches the variable.
func cxValueBytes(prgrm *ast.CXProgram, cxValue *ast.CXValue) []byte {
	end := uint64(cxValue.Offset) + uint64(cxValue.SizeBytes)
	if end > uint64(len(prgrm.Memory)) {
		return nil
	}
	return prgrm.Memory[cxValue.Offset:end]
}

func table(prgrm *ast.CXProgram) []byte {
	return prgrm.ProgramReflectTableOf().ReflectTableBytes
}

// OpCxValueTypeReadFof writes the type the compiler found for the value.
func OpCxValueTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	index, found := prgrm.ProgramReflectTableOf().ReflectTableTypes[inputs[0].TypeSignature.Index]
	if !found {
		outputs[0].I64Set(prgrm, 0)
		return
	}
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableTypeByIndexReadFof(table(prgrm), index))
}

func OpCxStructFieldBytesReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructFieldValueRead(table(prgrm), cxValueBytes(prgrm, &inputs[0]), inputs[1].I64Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxStructFieldBytesWriteFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructFieldValueWrite(table(prgrm), cxValueBytes(prgrm, &inputs[0]), inputs[1].I64Get(prgrm), inputs[2].I32Get(prgrm), cxValueBytes(prgrm, &inputs[3])))
}

func OpCxStringPoolTextReadFon(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.NameTextRead(table(prgrm), inputs[0].I64Get(prgrm), cxValueBytes(prgrm, &inputs[1])))
}

func OpCxTypeKindReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.CxTypeKindReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxTypeNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableTypeNameGidReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxTypeSizeInBytesReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableTypeSizeInBytesReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxTypeAlignmentInBytesReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableTypeAlignmentInBytesReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxStructFieldCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructFieldCountGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxStructMethodCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructMethodCountGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxArrayElementCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ArrayLengthGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxArrayElementTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ArrayElementTypeGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxSliceElementTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.SliceElementTypeGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxPointerTargetTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.PointerElementTypeGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxFunctionNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableFunctionNameGidReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxFunctionInputCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableFunctionInputCountReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxFunctionOutputCountReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableFunctionOutputCountReadFof(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxStructFieldNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.StructFieldNameGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxStructFieldTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.StructFieldTypeGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxStructFieldOffsetInBytesFromStructStartReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructFieldOffsetInBytesGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxStructMethodNameGidReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.StructMethodNameGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxStructMethodFunctionReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.StructMethodFunctionGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxFunctionInputTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableFunctionInputTypeReadFof(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxFunctionOutputTypeReadFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableFunctionOutputTypeReadFof(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxStructFieldOrdinalByNameFindFof(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructFieldOrdinalByNameGet(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm)))
}
