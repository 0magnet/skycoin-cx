package reflecttable

import (
	"testing"
)

// metaTestTable is a table with the scalars i32 and i64 and the room of a
// program that calls the meta library.
func metaTestTable() ([]byte, int64, int64) {
	var builder ReflectTableBuilder
	builder.ReflectTableBuilderMetaRoom = true
	i32 := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindScalar, ReflectTableTypeSizeBytes: 4, ReflectTableTypeAlignment: 4, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("i32"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	i64 := builder.ReflectTableBuilderTypeAddFon(ReflectTableType{ReflectTableTypeKind: CxTypeKindScalar, ReflectTableTypeSizeBytes: 8, ReflectTableTypeAlignment: 8, ReflectTableTypeName: builder.ReflectTableBuilderTypeNames.NamePoolIntern("i64"), ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1})
	table := builder.ReflectTableBuilderEncodeFof()
	return table, ReflectTableTypeByIndexReadFof(table, i32), ReflectTableTypeByIndexReadFof(table, i64)
}

// A table without room takes no record. Only a program that calls the meta
// library gets room, so no program calls meta on a table without it.
func TestUnreachableAssertMetaRoomMissing(t *testing.T) {
	table := testTable()
	i32 := ReflectTableTypeByIndexReadFof(table, 0)
	if StringPoolTextAppend(table, []byte("new")) != 0 || ArrayTypeCreate(table, i32, 7) != 0 || ReflectTableFunctionDefinitionStartFon(table, StructFieldNameGet(table, ReflectTableTypeByIndexReadFof(table, 2), 0)) != 0 {
		t.Error("a table without room took a record")
	}
}
