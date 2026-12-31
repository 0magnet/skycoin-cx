package reflecttable

import (
	"testing"
)

// testTable is a struct Node with a field value i32 and a field next *Node,
// a method Visit(Node, i32) bool, and an array [3]i32.
func testTable() []byte {
	var builder ReflectTableBuilder
	i32 := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindScalar, ReflectTableTypeSizeBytes: 4, ReflectTableTypeAlignment: 4, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("i32"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	boolean := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindScalar, ReflectTableTypeSizeBytes: 1, ReflectTableTypeAlignment: 1, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("bool"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	node := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindStruct, ReflectTableTypeSizeBytes: 8, ReflectTableTypeAlignment: 4, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("Node"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	pointer := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindPointer, ReflectTableTypeSizeBytes: 4, ReflectTableTypeAlignment: 4, ReflectTableTypeName: -1, ReflectTableTypeElement: node, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindArray, ReflectTableTypeSizeBytes: 12, ReflectTableTypeAlignment: 4, ReflectTableTypeName: -1, ReflectTableTypeElement: i32, ReflectTableTypeElementCount: 3, ReflectTableTypeFunction: -1})
	visit := builder.ReflectTableBuilderFunctionAddFon(ReflectTableFunction{ReflectTableFunctionName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("Node.Visit"), ReflectTableFunctionInputs: []int32{node, i32}, ReflectTableFunctionOutputs: []int32{boolean}})
	builder.ReflectTableBuilderTypes[node].ReflectTableTypeFields = []ReflectTableField{
		{ReflectTableFieldName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("value"), ReflectTableFieldType: i32, ReflectTableFieldOffset: 0},
		{ReflectTableFieldName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("next"), ReflectTableFieldType: pointer, ReflectTableFieldOffset: 4},
	}
	builder.ReflectTableBuilderTypes[node].ReflectTableTypeMethods = []ReflectTableMethod{{ReflectTableMethodName: builder.ReflectTableBuilderMemberNames.NamePoolIntern("Visit"), ReflectTableMethodFunction: visit}}
	return builder.ReflectTableBuilderEncodeFof()
}

// A table cut short reads as no type and no name. Every table a program
// reads is built whole.
func TestUnreachableAssertTableTruncated(t *testing.T) {
	table := testTable()
	node := ReflectTableTypeByIndexReadFof(table, 2)
	if CxTypeKindReadFof(table[:20], node) != CxTypeKindInvalid || NameTextRead(table[:20], ReflectTableTypeNameGidReadFof(table, node), make([]byte, 8)) != -1 {
		t.Errorf("a truncated table reads past its end")
	}
}
