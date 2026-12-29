// Package reflecttable is the type table of the reflect library, sys/reflect
// (decision D150). The compiler builds it once from the program, and every
// form reads the same little endian bytes: the old loop from the library
// state, vm, an image and a native program from the data segment.
package reflecttable

import (
	"encoding/binary"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	objmodel "github.com/skycoin/skycoin-cx/t1-cx-core-objmodel"
)

// The kinds CxTypeKindReadFof returns. CxTypeKindInvalid is the kind of no type.
const (
	CxTypeKindInvalid  int32 = 0
	CxTypeKindScalar   int32 = 1
	CxTypeKindStruct   int32 = 2
	CxTypeKindArray    int32 = 3
	CxTypeKindSlice    int32 = 4
	CxTypeKindPointer  int32 = 5
	CxTypeKindFunction int32 = 6
)

// The type tags of the handles, see docs/GidVariants.md. MemberNameTag is
// the StringGid tag, though member names have their own pool in the table.
const (
	ReflectTableTypeTag     objmodel.TypeTag = gidtag.ReflectType
	ReflectTableFunctionTag objmodel.TypeTag = gidtag.ReflectFunction
	ReflectTableTypeNameTag objmodel.TypeTag = gidtag.ReflectTypeName
	MemberNameTag           objmodel.TypeTag = gidtag.String
)

// The words of the table header, each an int32 at four times its number.
// The words from HeaderFieldCount on are for the meta library (D151): the
// records in use, the room of each section, and the struct, function and
// package being defined, -1 when there is none.
const (
	HeaderTypeCount = iota
	HeaderTypesOffset
	HeaderFieldsOffset
	HeaderMethodsOffset
	HeaderFunctionCount
	HeaderFunctionsOffset
	HeaderParametersOffset
	HeaderTypeNameCount
	HeaderTypeNamesOffset
	HeaderMemberNameCount
	HeaderMemberNamesOffset
	HeaderNameBytesOffset
	HeaderFieldCount
	HeaderMethodCount
	HeaderParameterCount
	HeaderNameByteCount
	HeaderTypeCapacity
	HeaderFieldCapacity
	HeaderMethodCapacity
	HeaderFunctionCapacity
	HeaderParameterCapacity
	HeaderTypeNameCapacity
	HeaderMemberNameCapacity
	HeaderNameByteCapacity
	HeaderPackageCount
	HeaderPackagesOffset
	HeaderPackageCapacity
	HeaderStructOpen
	HeaderFunctionOpen
	HeaderPackageOpen
	HeaderWordCount
)

// The words of a type record. ReflectTableTypeElement is the element of an array, a
// slice or a pointer, ReflectTableTypeElementCount the length of an array and ReflectTableTypeFunction the
// function record of a function type, each -1 when there is none.
const (
	ReflectTableTypeKind = iota
	ReflectTableTypeSizeBytes
	ReflectTableTypeAlignment
	ReflectTableTypeName
	ReflectTableTypeElement
	ReflectTableTypeElementCount
	ReflectTableTypeFieldFirst
	ReflectTableTypeFieldCount
	ReflectTableTypeMethodFirst
	ReflectTableTypeMethodCount
	ReflectTableTypeFunction
	ReflectTableTypeWordCount
)

// The words of a field record.
const (
	ReflectTableFieldName = iota
	ReflectTableFieldType
	ReflectTableFieldOffset
	ReflectTableFieldWordCount
)

// The words of a method record, its name and its function record.
const (
	ReflectTableMethodName = iota
	ReflectTableMethodFunction
	ReflectTableMethodWordCount
)

// The words of a function record. Its parameter types are the inputs and
// then the outputs from ReflectTableFunctionParameterFirst on.
const (
	ReflectTableFunctionName = iota
	ReflectTableFunctionInputCount
	ReflectTableFunctionOutputCount
	ReflectTableFunctionParameterFirst
	ReflectTableFunctionWordCount
)

// NameWordCount is the size of a name entry in words, its offset from the
// name bytes and its length.
const NameWordCount = 2

// generation is the generation of every handle, since nothing in the table
// is ever released.
const generation = 1

// word returns the int32 at word index of table, 0 outside it, so a table a
// program overwrote reads as empty rather than out of range.
func word(table []byte, index int64) int32 {
	offset := index * 4
	if index < 0 || offset+4 > int64(len(table)) {
		return 0
	}
	return int32(binary.LittleEndian.Uint32(table[offset:]))
}

// record returns word field of record recordIndex of the section whose header
// word is section, records of recordWordCount words each.
func record(table []byte, section int, recordIndex int32, recordWordCount int, field int) int32 {
	return word(table, int64(word(table, int64(section)))/4+int64(recordIndex)*int64(recordWordCount)+int64(field))
}

// TypeHandle returns the handle of type number index of kind, bits 0 to 31
// the index, 32 to 39 the kind, 40 to 55 the generation and 56 to 63 the tag
// (D153).
func ReflectTableTypeGidMakeFof(index int32, kind int32) int64 {
	return int64(uint64(ReflectTableTypeTag)<<56 | uint64(generation)<<40 | uint64(uint8(kind))<<32 | uint64(uint32(index)))
}

// interned returns the Gid of slot index of the pool with tag, generation 1.
func interned(tag objmodel.TypeTag, index int32) int64 {
	return int64(uint64(tag)<<56 | uint64(generation)<<32 | uint64(uint32(index)))
}

// ReflectTableTypeIndexReadFof returns the type number of handle, false when handle is no type
// of table. The kind bits must match the record.
func ReflectTableTypeIndexReadFof(table []byte, typeGid int64) (int32, bool) {
	if objmodel.GidTypeTag(typeGid) != ReflectTableTypeTag || uint64(typeGid)>>40&0xFFFF != generation {
		return 0, false
	}
	index := int64(objmodel.GidIndex(typeGid))
	if index >= int64(word(table, HeaderTypeCount)) {
		return 0, false
	}
	if record(table, HeaderTypesOffset, int32(index), ReflectTableTypeWordCount, ReflectTableTypeKind) != int32(uint64(typeGid)>>32&0xFF) {
		return 0, false
	}
	return int32(index), true
}

// typeWord returns word field of the type of handle, and false when handle
// is no type or not of kind, any kind when kind is CxTypeKindInvalid.
func typeWord(table []byte, typeGid int64, kind int32, field int) (int32, bool) {
	index, found := ReflectTableTypeIndexReadFof(table, typeGid)
	if !found {
		return 0, false
	}
	if kind != CxTypeKindInvalid && record(table, HeaderTypesOffset, index, ReflectTableTypeWordCount, ReflectTableTypeKind) != kind {
		return 0, false
	}
	return record(table, HeaderTypesOffset, index, ReflectTableTypeWordCount, field), true
}

// typeGidOf returns the handle of type number index, 0 for -1 and for a
// struct meta has not finished.
func typeGidOf(table []byte, index int32) int64 {
	if index < 0 || index >= word(table, HeaderTypeCount) {
		return 0
	}
	kind := record(table, HeaderTypesOffset, index, ReflectTableTypeWordCount, ReflectTableTypeKind)
	if kind == CxTypeKindInvalid {
		return 0
	}
	return ReflectTableTypeGidMakeFof(index, kind)
}

// ReflectTableTypeByIndexReadFof returns the handle of type number index, which the compiler
// gives CxValueTypeReadFof.
func ReflectTableTypeByIndexReadFof(table []byte, index int32) int64 {
	return typeGidOf(table, index)
}

// CxTypeKindReadFof returns the kind of type, CxTypeKindInvalid for no type.
func CxTypeKindReadFof(table []byte, typeGid int64) int32 {
	kind, _ := typeWord(table, typeGid, CxTypeKindInvalid, ReflectTableTypeKind)
	return kind
}

// ReflectTableTypeNameGidReadFof returns the type name Gid of type, 0 when it has no name.
func ReflectTableTypeNameGidReadFof(table []byte, typeGid int64) int64 {
	nameIndex, found := typeWord(table, typeGid, CxTypeKindInvalid, ReflectTableTypeName)
	if !found || nameIndex < 0 {
		return 0
	}
	return interned(ReflectTableTypeNameTag, nameIndex)
}

// ReflectTableTypeSizeInBytesReadFof returns the size of a value of type, -1 for no type.
func ReflectTableTypeSizeInBytesReadFof(table []byte, typeGid int64) int32 {
	return typeWordOrMinus(table, typeGid, CxTypeKindInvalid, ReflectTableTypeSizeBytes)
}

// ReflectTableTypeAlignmentInBytesReadFof returns the natural alignment of type, -1 for no
// type. CX packs struct fields, so a field offset need not be a multiple.
func ReflectTableTypeAlignmentInBytesReadFof(table []byte, typeGid int64) int32 {
	return typeWordOrMinus(table, typeGid, CxTypeKindInvalid, ReflectTableTypeAlignment)
}

func typeWordOrMinus(table []byte, typeGid int64, kind int32, field int) int32 {
	fieldWord, found := typeWord(table, typeGid, kind, field)
	if !found {
		return -1
	}
	return fieldWord
}

// StructFieldCountGet returns the field count of a struct type, -1 for any
// other handle.
func StructFieldCountGet(table []byte, structType int64) int32 {
	return typeWordOrMinus(table, structType, CxTypeKindStruct, ReflectTableTypeFieldCount)
}

// structField returns word field of field ordinal of a struct type.
func structField(table []byte, structType int64, ordinal int32, field int) (int32, bool) {
	first, found := typeWord(table, structType, CxTypeKindStruct, ReflectTableTypeFieldFirst)
	if !found {
		return 0, false
	}
	count, _ := typeWord(table, structType, CxTypeKindStruct, ReflectTableTypeFieldCount)
	if ordinal < 0 || ordinal >= count {
		return 0, false
	}
	return record(table, HeaderFieldsOffset, first+ordinal, ReflectTableFieldWordCount, field), true
}

// StructFieldNameGet returns the name Gid of field ordinal, 0 when there is
// no such field.
func StructFieldNameGet(table []byte, structType int64, ordinal int32) int64 {
	nameIndex, found := structField(table, structType, ordinal, ReflectTableFieldName)
	if !found {
		return 0
	}
	return interned(MemberNameTag, nameIndex)
}

// StructFieldTypeGet returns the type of field ordinal, 0 when there is no
// such field.
func StructFieldTypeGet(table []byte, structType int64, ordinal int32) int64 {
	index, found := structField(table, structType, ordinal, ReflectTableFieldType)
	if !found {
		return 0
	}
	return typeGidOf(table, index)
}

// StructFieldOffsetInBytesGet returns the offset of field ordinal in the
// struct, -1 when there is no such field.
func StructFieldOffsetInBytesGet(table []byte, structType int64, ordinal int32) int32 {
	offset, found := structField(table, structType, ordinal, ReflectTableFieldOffset)
	if !found {
		return -1
	}
	return offset
}

// StructFieldOrdinalByNameGet returns the ordinal of the field whose name
// Gid is nameGid, -1 when the struct has none.
func StructFieldOrdinalByNameGet(table []byte, structType int64, nameGid int64) int32 {
	count := StructFieldCountGet(table, structType)
	for ordinal := int32(0); ordinal < count; ordinal++ {
		if StructFieldNameGet(table, structType, ordinal) == nameGid {
			return ordinal
		}
	}
	return -1
}

// structFieldSpan returns the offset and size of field ordinal, false when
// it does not fit in a value of valueSizeBytes bytes.
func structFieldSpan(table []byte, structType int64, ordinal int32, valueSizeBytes int) (int, int, bool) {
	offset, found := structField(table, structType, ordinal, ReflectTableFieldOffset)
	if !found {
		return 0, 0, false
	}
	fieldSizeBytes := ReflectTableTypeSizeInBytesReadFof(table, StructFieldTypeGet(table, structType, ordinal))
	if offset < 0 || fieldSizeBytes < 0 || int64(offset)+int64(fieldSizeBytes) > int64(valueSizeBytes) {
		return 0, 0, false
	}
	return int(offset), int(fieldSizeBytes), true
}

// StructFieldValueRead copies field ordinal of the struct in valueMemory into buffer
// and returns its size, -1 when there is no such field or buffer is short.
func StructFieldValueRead(table []byte, valueMemory []byte, structType int64, ordinal int32, buffer []byte) int32 {
	offset, fieldSizeBytes, found := structFieldSpan(table, structType, ordinal, len(valueMemory))
	if !found || fieldSizeBytes > len(buffer) {
		return -1
	}
	return int32(copy(buffer, valueMemory[offset:offset+fieldSizeBytes]))
}

// StructFieldValueWrite copies the first bytes of buffer into field ordinal
// of the struct in valueMemory and returns the field size, -1 when there is no such
// field or buffer is short.
func StructFieldValueWrite(table []byte, valueMemory []byte, structType int64, ordinal int32, buffer []byte) int32 {
	offset, fieldSizeBytes, found := structFieldSpan(table, structType, ordinal, len(valueMemory))
	if !found || fieldSizeBytes > len(buffer) {
		return -1
	}
	return int32(copy(valueMemory[offset:offset+fieldSizeBytes], buffer))
}

// StructMethodCountGet returns the method count of a struct type, -1 for
// any other handle.
func StructMethodCountGet(table []byte, structType int64) int32 {
	return typeWordOrMinus(table, structType, CxTypeKindStruct, ReflectTableTypeMethodCount)
}

// structMethod returns word field of method ordinal of a struct type.
func structMethod(table []byte, structType int64, ordinal int32, field int) (int32, bool) {
	first, found := typeWord(table, structType, CxTypeKindStruct, ReflectTableTypeMethodFirst)
	if !found {
		return 0, false
	}
	count, _ := typeWord(table, structType, CxTypeKindStruct, ReflectTableTypeMethodCount)
	if ordinal < 0 || ordinal >= count {
		return 0, false
	}
	return record(table, HeaderMethodsOffset, first+ordinal, ReflectTableMethodWordCount, field), true
}

// StructMethodNameGet returns the name Gid of method ordinal, 0 when there
// is no such method. The methods are in name order.
func StructMethodNameGet(table []byte, structType int64, ordinal int32) int64 {
	nameIndex, found := structMethod(table, structType, ordinal, ReflectTableMethodName)
	if !found {
		return 0
	}
	return interned(MemberNameTag, nameIndex)
}

// StructMethodFunctionGet returns the function handle of method ordinal, 0
// when there is no such method.
func StructMethodFunctionGet(table []byte, structType int64, ordinal int32) int64 {
	function, found := structMethod(table, structType, ordinal, ReflectTableMethodFunction)
	if !found {
		return 0
	}
	return interned(ReflectTableFunctionTag, function)
}

// ArrayLengthGet returns the length of an array type, -1 for any other
// handle.
func ArrayLengthGet(table []byte, arrayType int64) int32 {
	return typeWordOrMinus(table, arrayType, CxTypeKindArray, ReflectTableTypeElementCount)
}

func elementGet(table []byte, typeGid int64, kind int32) int64 {
	element, found := typeWord(table, typeGid, kind, ReflectTableTypeElement)
	if !found {
		return 0
	}
	return typeGidOf(table, element)
}

// ArrayElementTypeGet returns the element type of an array type, 0 for any
// other handle.
func ArrayElementTypeGet(table []byte, arrayType int64) int64 {
	return elementGet(table, arrayType, CxTypeKindArray)
}

// SliceElementTypeGet returns the element type of a slice type, 0 for any
// other handle.
func SliceElementTypeGet(table []byte, sliceType int64) int64 {
	return elementGet(table, sliceType, CxTypeKindSlice)
}

// PointerElementTypeGet returns the type a pointer type points to, 0 for
// any other handle.
func PointerElementTypeGet(table []byte, pointerType int64) int64 {
	return elementGet(table, pointerType, CxTypeKindPointer)
}

// functionIndex returns the function record of a function handle or of a
// function type, false for any other handle.
func functionIndex(table []byte, function int64) (int32, bool) {
	if objmodel.GidTypeTag(function) == ReflectTableTypeTag {
		index, found := typeWord(table, function, CxTypeKindFunction, ReflectTableTypeFunction)
		return index, found && index >= 0
	}
	if objmodel.GidTypeTag(function) != ReflectTableFunctionTag || objmodel.GidGeneration(function) != generation {
		return 0, false
	}
	index := int64(objmodel.GidIndex(function))
	if index >= int64(word(table, HeaderFunctionCount)) {
		return 0, false
	}
	return int32(index), true
}

// ReflectTableFunctionNameGidReadFof returns the name Gid of function, 0 when it has none.
func ReflectTableFunctionNameGidReadFof(table []byte, function int64) int64 {
	index, found := functionIndex(table, function)
	if !found {
		return 0
	}
	nameIndex := record(table, HeaderFunctionsOffset, index, ReflectTableFunctionWordCount, ReflectTableFunctionName)
	if nameIndex < 0 {
		return 0
	}
	return interned(MemberNameTag, nameIndex)
}

func functionWordOrMinus(table []byte, function int64, field int) int32 {
	index, found := functionIndex(table, function)
	if !found {
		return -1
	}
	return record(table, HeaderFunctionsOffset, index, ReflectTableFunctionWordCount, field)
}

// ReflectTableFunctionInputCountReadFof returns the input count of function, the receiver
// of a method first, -1 for no function.
func ReflectTableFunctionInputCountReadFof(table []byte, function int64) int32 {
	return functionWordOrMinus(table, function, ReflectTableFunctionInputCount)
}

// ReflectTableFunctionOutputCountReadFof returns the output count of function, -1 for no
// function.
func ReflectTableFunctionOutputCountReadFof(table []byte, function int64) int32 {
	return functionWordOrMinus(table, function, ReflectTableFunctionOutputCount)
}

// functionParameterGet returns the type of parameter ordinal after skip
// parameters, of count.
func functionParameterGet(table []byte, function int64, ordinal int32, outputs bool) int64 {
	index, found := functionIndex(table, function)
	if !found {
		return 0
	}
	inputCount := record(table, HeaderFunctionsOffset, index, ReflectTableFunctionWordCount, ReflectTableFunctionInputCount)
	count, skip := inputCount, int32(0)
	if outputs {
		count, skip = record(table, HeaderFunctionsOffset, index, ReflectTableFunctionWordCount, ReflectTableFunctionOutputCount), inputCount
	}
	if ordinal < 0 || ordinal >= count {
		return 0
	}
	first := record(table, HeaderFunctionsOffset, index, ReflectTableFunctionWordCount, ReflectTableFunctionParameterFirst)
	return typeGidOf(table, record(table, HeaderParametersOffset, first+skip+ordinal, 1, 0))
}

// ReflectTableFunctionInputTypeReadFof returns the type of input ordinal of function, 0 when
// there is no such input.
func ReflectTableFunctionInputTypeReadFof(table []byte, function int64, ordinal int32) int64 {
	return functionParameterGet(table, function, ordinal, false)
}

// ReflectTableFunctionOutputTypeReadFof returns the type of output ordinal of function, 0
// when there is no such output.
func ReflectTableFunctionOutputTypeReadFof(table []byte, function int64, ordinal int32) int64 {
	return functionParameterGet(table, function, ordinal, true)
}

// NameTextRead copies the text of a type name or member name Gid into
// buffer and returns the bytes copied, -1 for no name of table. A longer
// name is cut at the size of buffer.
func NameTextRead(table []byte, nameGid int64, buffer []byte) int32 {
	countWord, entriesWord := HeaderMemberNameCount, HeaderMemberNamesOffset
	switch objmodel.GidTypeTag(nameGid) {
	case ReflectTableTypeNameTag:
		countWord, entriesWord = HeaderTypeNameCount, HeaderTypeNamesOffset
	case MemberNameTag:
	default:
		return -1
	}
	index := int64(objmodel.GidIndex(nameGid))
	if objmodel.GidGeneration(nameGid) != generation || index >= int64(word(table, int64(countWord))) {
		return -1
	}
	offset := int64(word(table, HeaderNameBytesOffset)) + int64(record(table, entriesWord, int32(index), NameWordCount, 0))
	nameSizeBytes := int64(record(table, entriesWord, int32(index), NameWordCount, 1))
	if offset < 0 || nameSizeBytes < 0 || offset+nameSizeBytes > int64(len(table)) {
		return -1
	}
	return int32(copy(buffer, table[offset:offset+nameSizeBytes]))
}
