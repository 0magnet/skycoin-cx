package reflecttable

import "encoding/binary"

// ReflectTableBuilder collects the records of a table. The compiler fills it before the
// run, so nothing here runs in the run loop.
type ReflectTableBuilder struct {
	ReflectTableBuilderTypes       []ReflectTableType
	ReflectTableBuilderFunctions   []ReflectTableFunction
	ReflectTableBuilderTypeNames   NamePool
	ReflectTableBuilderMemberNames NamePool
	// ReflectTableBuilderMetaRoom keeps room for the records the meta library adds at run
	// time, set when the program calls it (decision D151).
	ReflectTableBuilderMetaRoom bool
}

// ReflectTableBuilderTypeAddFon appends record and returns its type number.
func (builder *ReflectTableBuilder) ReflectTableBuilderTypeAddFon(record ReflectTableType) int32 {
	builder.ReflectTableBuilderTypes = append(builder.ReflectTableBuilderTypes, record)
	return int32(len(builder.ReflectTableBuilderTypes) - 1)
}

// ReflectTableBuilderFunctionAddFon appends record and returns its function number.
func (builder *ReflectTableBuilder) ReflectTableBuilderFunctionAddFon(record ReflectTableFunction) int32 {
	builder.ReflectTableBuilderFunctions = append(builder.ReflectTableBuilderFunctions, record)
	return int32(len(builder.ReflectTableBuilderFunctions) - 1)
}

// ReflectTableBuilderEncodeFof returns the table as the bytes every form reads. With
// ReflectTableBuilderMetaRoom each section keeps the room of MetaRoom after its records.
func (builder *ReflectTableBuilder) ReflectTableBuilderEncodeFof() []byte {
	room := MetaRoom{}
	if builder.ReflectTableBuilderMetaRoom {
		room = MetaRoomDefault
	}
	var fields []ReflectTableField
	var methods []ReflectTableMethod
	var parameters []int32
	types := make([]int32, 0, len(builder.ReflectTableBuilderTypes)*ReflectTableTypeWordCount)
	for _, record := range builder.ReflectTableBuilderTypes {
		types = append(types, record.ReflectTableTypeKind, record.ReflectTableTypeSizeBytes, record.ReflectTableTypeAlignment, record.ReflectTableTypeName,
			record.ReflectTableTypeElement, record.ReflectTableTypeElementCount, int32(len(fields)), int32(len(record.ReflectTableTypeFields)),
			int32(len(methods)), int32(len(record.ReflectTableTypeMethods)), record.ReflectTableTypeFunction)
		fields = append(fields, record.ReflectTableTypeFields...)
		methods = append(methods, record.ReflectTableTypeMethods...)
	}
	functions := make([]int32, 0, len(builder.ReflectTableBuilderFunctions)*ReflectTableFunctionWordCount)
	for _, record := range builder.ReflectTableBuilderFunctions {
		functions = append(functions, record.ReflectTableFunctionName, int32(len(record.ReflectTableFunctionInputs)), int32(len(record.ReflectTableFunctionOutputs)), int32(len(parameters)))
		parameters = append(parameters, record.ReflectTableFunctionInputs...)
		parameters = append(parameters, record.ReflectTableFunctionOutputs...)
	}

	var words []int32
	header := make([]int32, HeaderWordCount)
	section := func(headerWord int, values []int32, spare int) {
		header[headerWord] = int32(4 * (HeaderWordCount + len(words)))
		words = append(words, values...)
		words = append(words, make([]int32, spare)...)
	}
	header[HeaderTypeCount] = int32(len(builder.ReflectTableBuilderTypes))
	header[HeaderTypeCapacity] = int32(len(builder.ReflectTableBuilderTypes) + room.MetaRoomTypes)
	section(HeaderTypesOffset, types, room.MetaRoomTypes*ReflectTableTypeWordCount)
	fieldWords := make([]int32, 0, len(fields)*ReflectTableFieldWordCount)
	for _, field := range fields {
		fieldWords = append(fieldWords, field.ReflectTableFieldName, field.ReflectTableFieldType, field.ReflectTableFieldOffset)
	}
	header[HeaderFieldCount] = int32(len(fields))
	header[HeaderFieldCapacity] = int32(len(fields) + room.MetaRoomFields)
	section(HeaderFieldsOffset, fieldWords, room.MetaRoomFields*ReflectTableFieldWordCount)
	methodWords := make([]int32, 0, len(methods)*ReflectTableMethodWordCount)
	for _, method := range methods {
		methodWords = append(methodWords, method.ReflectTableMethodName, method.ReflectTableMethodFunction)
	}
	header[HeaderMethodCount] = int32(len(methods))
	header[HeaderMethodCapacity] = int32(len(methods) + room.MetaRoomMethods)
	section(HeaderMethodsOffset, methodWords, room.MetaRoomMethods*ReflectTableMethodWordCount)
	header[HeaderFunctionCount] = int32(len(builder.ReflectTableBuilderFunctions))
	header[HeaderFunctionCapacity] = int32(len(builder.ReflectTableBuilderFunctions) + room.MetaRoomFunctions)
	section(HeaderFunctionsOffset, functions, room.MetaRoomFunctions*ReflectTableFunctionWordCount)
	header[HeaderParameterCount] = int32(len(parameters))
	header[HeaderParameterCapacity] = int32(len(parameters) + room.MetaRoomParameters)
	section(HeaderParametersOffset, parameters, room.MetaRoomParameters)

	var nameSectionBytes []byte
	entries := func(pool *NamePool) []int32 {
		values := make([]int32, 0, len(pool.NamePoolTexts)*NameWordCount)
		for _, text := range pool.NamePoolTexts {
			values = append(values, int32(len(nameSectionBytes)), int32(len(text)))
			nameSectionBytes = append(nameSectionBytes, text...)
		}
		return values
	}
	header[HeaderTypeNameCount] = int32(len(builder.ReflectTableBuilderTypeNames.NamePoolTexts))
	header[HeaderTypeNameCapacity] = header[HeaderTypeNameCount] + int32(room.MetaRoomTypeNames)
	section(HeaderTypeNamesOffset, entries(&builder.ReflectTableBuilderTypeNames), room.MetaRoomTypeNames*NameWordCount)
	header[HeaderMemberNameCount] = int32(len(builder.ReflectTableBuilderMemberNames.NamePoolTexts))
	header[HeaderMemberNameCapacity] = header[HeaderMemberNameCount] + int32(room.MetaRoomMemberNames)
	section(HeaderMemberNamesOffset, entries(&builder.ReflectTableBuilderMemberNames), room.MetaRoomMemberNames*NameWordCount)
	header[HeaderPackageCapacity] = int32(room.MetaRoomPackages)
	section(HeaderPackagesOffset, nil, room.MetaRoomPackages*PackageWordCount)
	header[HeaderNameBytesOffset] = int32(4 * (HeaderWordCount + len(words)))
	header[HeaderNameByteCount] = int32(len(nameSectionBytes))
	header[HeaderNameByteCapacity] = int32(len(nameSectionBytes) + room.MetaRoomNameBytes)
	header[HeaderStructOpen], header[HeaderFunctionOpen], header[HeaderPackageOpen] = -1, -1, -1

	table := make([]byte, 0, 4*(HeaderWordCount+len(words))+len(nameSectionBytes)+room.MetaRoomNameBytes)
	for _, headerWord := range header {
		table = binary.LittleEndian.AppendUint32(table, uint32(headerWord))
	}
	for _, tableWord := range words {
		table = binary.LittleEndian.AppendUint32(table, uint32(tableWord))
	}
	table = append(table, nameSectionBytes...)
	return append(table, make([]byte, room.MetaRoomNameBytes)...)
}
