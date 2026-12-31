// Package metaopcodes holds the old loop form of the meta library, the
// opcodes of opcodetable.OpcodeGroupMeta (decision D151). They add types,
// function signatures and packages to the type table of the reflect
// library in place, in the room it keeps, so reflect and serialize read
// them. The vm and the native runtime write the same table in the data
// segment.
package metaopcodes

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	reflecttable "github.com/skycoin/skycoin-cx/t1-cx-compiler-type-table-for-reflection"
)

func table(prgrm *ast.CXProgram) []byte {
	return prgrm.ProgramReflectTableOf().ReflectTableBytes
}

func OpCxStructDefinitionStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.StructDefinitionBegin(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxStructDefinitionAppendField(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructDefinitionFieldAppend(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm), inputs[2].I64Get(prgrm)))
}

func OpCxStructDefinitionAppendMethod(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructDefinitionMethodAppend(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm), inputs[2].I64Get(prgrm)))
}

func OpCxStructDefinitionFinish(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.StructDefinitionFinish(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxArrayTypeCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ArrayTypeCreate(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I32Get(prgrm)))
}

func OpCxSliceTypeCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.SliceTypeCreate(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxPointerTypeCreate(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.PointerTypeCreate(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxFunctionDefinitionStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.ReflectTableFunctionDefinitionStartFon(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxFunctionDefinitionAppendInput(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableFunctionDefinitionInputAppendFon(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm), inputs[2].I64Get(prgrm)))
}

func OpCxFunctionDefinitionAppendOutput(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableFunctionDefinitionOutputAppendFon(table(prgrm), inputs[0].I64Get(prgrm), inputs[1].I64Get(prgrm), inputs[2].I64Get(prgrm)))
}

func OpCxFunctionDefinitionFinish(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.ReflectTableFunctionDefinitionEndFon(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxPackageDefinitionStart(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.PackageDefinitionBegin(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxPackageDefinitionFinish(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I32Set(prgrm, reflecttable.PackageDefinitionFinish(table(prgrm), inputs[0].I64Get(prgrm)))
}

func OpCxPackageDefinitionReadNameGid(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	outputs[0].I64Set(prgrm, reflecttable.PackageDefinitionNameGet(table(prgrm), inputs[0].I64Get(prgrm)))
}

// OpCxStringPoolAppendText adds the first bufferUsedBytes bytes of the buffer as a
// member name, 0 when bufferUsedBytes is outside the buffer.
func OpCxStringPoolAppendText(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	bufferUsedBytes := inputs[1].I32Get(prgrm)
	end := uint64(inputs[0].Offset) + uint64(bufferUsedBytes)
	if bufferUsedBytes < 0 || uint32(bufferUsedBytes) > uint32(inputs[0].SizeBytes) || end > uint64(len(prgrm.Memory)) {
		outputs[0].I64Set(prgrm, 0)
		return
	}
	outputs[0].I64Set(prgrm, reflecttable.StringPoolTextAppend(table(prgrm), prgrm.Memory[inputs[0].Offset:end]))
}
