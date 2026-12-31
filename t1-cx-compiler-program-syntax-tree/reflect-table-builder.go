package ast

import (
	"sort"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	reflecttable "github.com/skycoin/skycoin-cx/t1-cx-compiler-type-table-for-reflection"
)

// reflectTableBuilder holds the type numbers given so far, so each type has
// one record.
type reflectTableBuilder struct {
	program    *CXProgram
	builder    reflecttable.ReflectTableBuilder
	scalars    map[valuetypes.CxTypeCode]int32
	structs    map[*CXStruct]int32
	composites map[reflectTableComposite]int32
	functions  map[*CXFunction]int32
}

// valueType returns the type of the value an expression operand names,
// after its field access, indexing and dereferences.
func (rb *reflectTableBuilder) valueType(signature *CXTypeSignature) int32 {
	prgrm := rb.program
	if signature.Type == TypeCXArgumentDeprecate {
		arg := prgrm.CXArgFromArrayGet(CXArgumentIndex(signature.Meta)).AssignmentElementGet(prgrm)
		var specs []int
		lengths := arg.Lengths
		for _, spec := range arg.DeclarationSpecifiers {
			switch spec {
			case opcodetable.DeclarationDeref, opcodetable.DeclarationIndexing:
				if len(specs) == 0 {
					continue
				}
				top := specs[len(specs)-1]
				specs = specs[:len(specs)-1]
				if top == opcodetable.DeclarationArray && len(lengths) > 0 {
					lengths = lengths[1:]
				} else if top == opcodetable.DeclarationSlice && len(lengths) > reflectArrayCount(specs) {
					lengths = lengths[1:]
				}
			default:
				specs = append(specs, spec)
			}
		}
		typ := arg.Type
		if typ == valuetypes.CxTypeCodePointer {
			typ = arg.PointerTargetType
		}
		return rb.declarationType(specs, typ, arg.StructType, lengths)
	}
	if signature.Type == TypeStruct || signature.Type == TypePointerStruct {
		if fields := prgrm.CXTypeSignatureStructFromArrayGet(signature.Meta).Fields; len(fields) > 0 {
			return rb.valueType(&CXTypeSignature{Type: TypeCXArgumentDeprecate, Meta: int(fields[len(fields)-1])})
		}
	}
	specs, typ, strct, lengths := SignatureGCDeclaration(prgrm, signature)
	switch signature.Type {
	case TypePointerAtomic, TypePointerStruct:
		if signature.Deref && len(specs) > 0 {
			specs = specs[:len(specs)-1]
		}
	case TypeArrayAtomic, TypeSliceAtomic:
		if indexes := len(prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta).Indexes); indexes > 0 && indexes <= len(lengths) {
			specs = specs[:len(specs)-indexes]
			lengths = lengths[indexes:]
		}
	}
	return rb.declarationType(specs, typ, strct, lengths)
}

// declarationType returns the type of declaration specifiers specs,
// innermost first, as GCTypeOf reads them.
func (rb *reflectTableBuilder) declarationType(specs []int, typ valuetypes.CxTypeCode, strct *CXStruct, lengths []valuetypes.CxMemoryAddress) int32 {
	if len(specs) == 0 {
		return rb.baseType(typ, strct)
	}
	inner := specs[:len(specs)-1]
	switch specs[len(specs)-1] {
	case opcodetable.DeclarationPointer:
		return rb.compositeType(reflecttable.CxTypeKindPointer, rb.declarationType(inner, typ, strct, lengths), 0)
	case opcodetable.DeclarationSlice:
		if len(lengths) > reflectArrayCount(inner) {
			lengths = lengths[1:]
		}
		return rb.compositeType(reflecttable.CxTypeKindSlice, rb.declarationType(inner, typ, strct, lengths), 0)
	case opcodetable.DeclarationArray:
		if len(lengths) == 0 {
			return rb.declarationType(inner, typ, strct, lengths)
		}
		return rb.compositeType(reflecttable.CxTypeKindArray, rb.declarationType(inner, typ, strct, lengths[1:]), int32(lengths[0]))
	}
	return rb.baseType(typ, strct)
}

func (rb *reflectTableBuilder) baseType(typ valuetypes.CxTypeCode, strct *CXStruct) int32 {
	if strct != nil {
		return rb.structType(strct)
	}
	return rb.scalarType(typ)
}

// scalarType returns the type of an atomic value. A str is a pointer to its
// bytes, and a func value names no function.
func (rb *reflectTableBuilder) scalarType(typ valuetypes.CxTypeCode) int32 {
	if index, found := rb.scalars[typ]; found {
		return index
	}
	kind, sizeBytes := reflecttable.CxTypeKindScalar, int32(0)
	if typ > valuetypes.CxTypeCodeUnused && typ < valuetypes.CxTypeCodeCount && typ.CxTypeCodeSizeInBytesReadFof() != valuetypes.InvalidPointer {
		sizeBytes = int32(typ.CxTypeCodeSizeInBytesReadFof())
	}
	if typ == valuetypes.CxTypeCodeFunction {
		kind = reflecttable.CxTypeKindFunction
	}
	typeNameIndex := int32(-1)
	if typ > valuetypes.CxTypeCodeUnused && typ < valuetypes.CxTypeCodeCount {
		typeNameIndex = rb.builder.ReflectTableBuilderTypeNames.NamePoolIntern(reflecttable.CXReflectionName(typ.TypeName()))
	}
	index := rb.builder.ReflectTableBuilderTypeAddFon(reflecttable.ReflectTableType{
		ReflectTableTypeKind: kind, ReflectTableTypeSizeBytes: sizeBytes, ReflectTableTypeAlignment: max(sizeBytes, 1), ReflectTableTypeName: typeNameIndex,
		ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1,
	})
	rb.scalars[typ] = index
	return index
}

func (rb *reflectTableBuilder) compositeType(kind int32, element int32, elementCount int32) int32 {
	key := reflectTableComposite{kind, element, elementCount}
	if index, found := rb.composites[key]; found {
		return index
	}
	elementRecord := rb.builder.ReflectTableBuilderTypes[element]
	sizeBytes, alignment := int32(valuetypes.PointerSizeBytes), int32(valuetypes.PointerSizeBytes)
	if kind == reflecttable.CxTypeKindArray {
		sizeBytes, alignment = elementCount*elementRecord.ReflectTableTypeSizeBytes, elementRecord.ReflectTableTypeAlignment
	} else {
		elementCount = -1
	}
	index := rb.builder.ReflectTableBuilderTypeAddFon(reflecttable.ReflectTableType{
		ReflectTableTypeKind: kind, ReflectTableTypeSizeBytes: sizeBytes, ReflectTableTypeAlignment: alignment, ReflectTableTypeName: -1,
		ReflectTableTypeElement: element, ReflectTableTypeElementCount: elementCount, ReflectTableTypeFunction: -1,
	})
	rb.composites[key] = index
	return index
}

// structType returns the type of strct. Its number is given before its
// fields, so a field that points back to strct finds it.
func (rb *reflectTableBuilder) structType(strct *CXStruct) int32 {
	if index, found := rb.structs[strct]; found {
		return index
	}
	prgrm := rb.program
	index := rb.builder.ReflectTableBuilderTypeAddFon(reflecttable.ReflectTableType{
		ReflectTableTypeKind: reflecttable.CxTypeKindStruct, ReflectTableTypeSizeBytes: int32(strct.StructSizeGet(prgrm)), ReflectTableTypeAlignment: 1,
		ReflectTableTypeName:    rb.builder.ReflectTableBuilderTypeNames.NamePoolIntern(reflecttable.CXReflectionName(prgrm.CXProgramNameText(strct.NameGid))),
		ReflectTableTypeElement: -1, ReflectTableTypeElementCount: -1, ReflectTableTypeFunction: -1,
	})
	rb.structs[strct] = index
	fields := make([]reflecttable.ReflectTableField, len(strct.Fields))
	alignment := int32(1)
	for ordinal, fieldIndex := range strct.Fields {
		signature := prgrm.CXTypeSignatureFromArrayGet(fieldIndex)
		specs, typ, fieldStruct, lengths := SignatureGCDeclaration(prgrm, signature)
		fieldType := rb.declarationType(specs, typ, fieldStruct, lengths)
		alignment = max(alignment, rb.builder.ReflectTableBuilderTypes[fieldType].ReflectTableTypeAlignment)
		fields[ordinal] = reflecttable.ReflectTableField{
			ReflectTableFieldName:   rb.builder.ReflectTableBuilderMemberNames.NamePoolIntern(reflecttable.CXReflectionName(prgrm.CXProgramNameText(signature.NameGid))),
			ReflectTableFieldType:   fieldType,
			ReflectTableFieldOffset: int32(StructFieldOffset(prgrm, strct, ordinal)),
		}
	}
	methods := rb.structMethods(strct)
	record := &rb.builder.ReflectTableBuilderTypes[index]
	record.ReflectTableTypeAlignment = alignment
	record.ReflectTableTypeFields = fields
	record.ReflectTableTypeMethods = methods
	return index
}

// structMethods returns the methods of strct in name order.
func (rb *reflectTableBuilder) structMethods(strct *CXStruct) []reflecttable.ReflectTableMethod {
	prgrm := rb.program
	pkg, err := prgrm.PackageFromArrayGet(strct.Package)
	if err != nil {
		return nil
	}
	type namedMethod struct {
		methodName reflecttable.CXReflectionName
		function   *CXFunction
	}
	var named []namedMethod
	for key, gid := range pkg.Methods {
		if key.CXPackageMethodKeyStruct != strct.NameGid {
			continue
		}
		if fn := prgrm.CxIrState.CxIrStateFunctionGetOrNil(gid); fn != nil {
			named = append(named, namedMethod{reflecttable.CXReflectionName(prgrm.CXProgramNameText(key.CXPackageMethodKeyMethod)), fn})
		}
	}
	sort.Slice(named, func(i, j int) bool { return named[i].methodName < named[j].methodName })
	methods := make([]reflecttable.ReflectTableMethod, len(named))
	for i, method := range named {
		methods[i] = reflecttable.ReflectTableMethod{
			ReflectTableMethodName:     rb.builder.ReflectTableBuilderMemberNames.NamePoolIntern(method.methodName),
			ReflectTableMethodFunction: rb.functionRecord(method.function),
		}
	}
	return methods
}

// functionRecord returns the function record of fn, its inputs with the
// receiver of a method first.
func (rb *reflectTableBuilder) functionRecord(fn *CXFunction) int32 {
	if index, found := rb.functions[fn]; found {
		return index
	}
	prgrm := rb.program
	index := rb.builder.ReflectTableBuilderFunctionAddFon(reflecttable.ReflectTableFunction{
		ReflectTableFunctionName: rb.builder.ReflectTableBuilderMemberNames.NamePoolIntern(reflecttable.CXReflectionName(prgrm.CXProgramNameText(fn.NameGid))),
	})
	rb.functions[fn] = index
	parameters := func(signatures []CXTypeSignatureIndex) []int32 {
		types := make([]int32, len(signatures))
		for i, signatureIndex := range signatures {
			specs, typ, strct, lengths := SignatureGCDeclaration(prgrm, prgrm.CXTypeSignatureFromArrayGet(signatureIndex))
			types[i] = rb.declarationType(specs, typ, strct, lengths)
		}
		return types
	}
	inputs := parameters(fn.InputsGet(prgrm))
	outputs := parameters(fn.OutputsGet(prgrm))
	rb.builder.ReflectTableBuilderFunctions[index].ReflectTableFunctionInputs = inputs
	rb.builder.ReflectTableBuilderFunctions[index].ReflectTableFunctionOutputs = outputs
	return index
}
