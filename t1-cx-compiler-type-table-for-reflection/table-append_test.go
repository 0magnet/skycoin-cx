package reflecttable

import (
	"testing"
)

// compilerSourceTable is the table the compiler builds for the declarations
// of another program: struct Point {X i32, Next *Point} and func move(p
// Point) (q Point).
func compilerSourceTable() []byte {
	var builder ReflectTableBuilder
	i32 := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindScalar, ReflectTableTypeSizeBytes: 4, ReflectTableTypeAlignment: 4, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("i32"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	point := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindStruct, ReflectTableTypeSizeBytes: 12, ReflectTableTypeAlignment: 8, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("Point"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	pointer := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindPointer, ReflectTableTypeSizeBytes: 8, ReflectTableTypeAlignment: 8, ReflectTableTypeName: -1, ReflectTableTypeElement: point, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	builder.ReflectTableBuilderTypes[point].ReflectTableTypeFields = []ReflectTableField{
		{ReflectTableFieldName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("X"), ReflectTableFieldType: i32, ReflectTableFieldOffset: 0},
		{ReflectTableFieldName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("Next"), ReflectTableFieldType: pointer, ReflectTableFieldOffset: 4},
	}
	builder.ReflectTableBuilderFunctionAddFon(ReflectTableFunction{ReflectTableFunctionName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("move"), ReflectTableFunctionInputs: []int32{point}, ReflectTableFunctionOutputs: []int32{point}})
	return builder.ReflectTableBuilderEncodeFof()
}

// TableAppend refuses maps shorter than the source, which no caller passes,
// as the compiler library sizes them from the source.
func TestUnreachableAssertTableAppendShortMap(t *testing.T) {
	table, _, _ := metaTestTable()
	if TableAppend(table, compilerSourceTable(), make([]int32, 2), make([]int32, 1)) {
		t.Errorf("a short type map was accepted")
	}
}
