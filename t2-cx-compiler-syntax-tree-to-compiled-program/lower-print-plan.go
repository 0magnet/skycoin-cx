package lower

import (
	"encoding/binary"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the types. Lowering reads them and
	// allocates nothing at run time, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// printPlan builds the print plan of one value, the nodes of
// ir.CxIrPrintPlanNodeTypeCode that PrintableValueAppend in t1-cx-compiler-program-syntax-tree/printable-value-append.go
// would walk for its type. printPlanStructs holds the offset of the node of
// each struct already in the plan, which a pointer back to it reuses.
type printPlan struct {
	printPlanProgram *ast.CXProgram
	printPlanBytes   []byte
	printPlanStructs map[*ast.CXStruct]uint32
}

// printPlanOf returns the plan of the value of signatureIndex, false when
// PrintableValueAppend does not know its type.
func printPlanOf(prgrm *ast.CXProgram, signatureIndex ast.CXTypeSignatureIndex) ([]byte, bool) {
	plan := printPlan{printPlanProgram: prgrm, printPlanStructs: map[*ast.CXStruct]uint32{}}
	if !plan.signature(prgrm.CXTypeSignatureFromArrayGet(signatureIndex)) {
		return nil, false
	}
	return plan.printPlanBytes, true
}

// begin starts a node of kind and returns where its end goes.
func (plan *printPlan) begin(kind ir.CxIrPrintPlanNodeTypeCode) int {
	plan.printPlanBytes = append(plan.printPlanBytes, byte(kind), 0, 0, 0, 0)
	return len(plan.printPlanBytes) - 4
}

// end writes the end of the node whose end goes at at.
func (plan *printPlan) end(at int) {
	binary.LittleEndian.PutUint32(plan.printPlanBytes[at:], uint32(len(plan.printPlanBytes)))
}

func (plan *printPlan) word(encoded uint32) {
	plan.printPlanBytes = binary.LittleEndian.AppendUint32(plan.printPlanBytes, encoded)
}

// leaf appends a node of kind with no child.
func (plan *printPlan) leaf(kind ir.CxIrPrintPlanNodeTypeCode) {
	plan.end(plan.begin(kind))
}

func (plan *printPlan) atomic(typ valuetypes.CxTypeCode) {
	at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeAtomic)
	plan.printPlanBytes = append(plan.printPlanBytes, byte(typ))
	plan.end(at)
}

// signature is PrintableValueAppend.
func (plan *printPlan) signature(signature *ast.CXTypeSignature) bool {
	prgrm := plan.printPlanProgram
	switch signature.Type {
	case ast.TypeCXArgumentDeprecate:
		arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta))
		element := arg.AssignmentElementGet(prgrm)
		if arg.PassBy == opcodetable.PassByReference {
			if element.StructType != nil && len(element.Lengths) <= len(element.Indexes) {
				at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeAmpersand)
				plan.structNode(element.StructType)
				plan.end(at)
				return true
			}
			plan.leaf(ir.CxIrPrintPlanNodeTypeCodeAddress)
			return true
		}
		return plan.argument(element)
	case ast.TypeAtomic:
		if signature.PassBy == opcodetable.PassByReference {
			plan.leaf(ir.CxIrPrintPlanNodeTypeCodeAddress)
		} else {
			plan.atomic(valuetypes.CxTypeCode(signature.Meta))
		}
		return true
	case ast.TypePointerAtomic:
		if signature.Deref {
			plan.atomic(valuetypes.CxTypeCode(signature.Meta))
		} else {
			plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
		}
		return true
	case ast.TypeArrayAtomic, ast.TypePointerArrayAtomic, ast.TypeSliceAtomic, ast.TypePointerSliceAtomic:
		details := prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta)
		elementType := valuetypes.CxTypeCode(details.Meta)
		dimensions := details.Lengths
		if len(details.Indexes) <= len(dimensions) {
			dimensions = dimensions[len(details.Indexes):]
		}
		pointer := signature.Type == ast.TypePointerArrayAtomic || signature.Type == ast.TypePointerSliceAtomic
		if pointer && !signature.Deref {
			plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
			return true
		}
		return plan.typeNodeAdd(elementType, elementType.CxTypeCodeSizeInBytesReadFof(), nil, dimensions, len(dimensions) > 1)
	case ast.TypeStruct, ast.TypePointerStruct:
		details := prgrm.CXTypeSignatureStructFromArrayGet(signature.Meta)
		if signature.Type == ast.TypePointerStruct && !signature.Deref && len(details.Fields) == 0 {
			return plan.structPointer(details.StructType)
		}
		if signature.Type == ast.TypeStruct && signature.PassBy == opcodetable.PassByReference && len(details.Fields) == 0 {
			at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeAmpersand)
			ok := plan.structNode(details.StructType)
			plan.end(at)
			return ok
		}
		if n := len(details.Fields); n > 0 {
			return plan.argument(prgrm.CXArgFromArrayGet(details.Fields[n-1]))
		}
		return plan.structNode(details.StructType)
	}
	return false
}

// typeNodeAdd is appendValueAt. A zero dimension is a slice.
func (plan *printPlan) typeNodeAdd(typ valuetypes.CxTypeCode, sizeBytes valuetypes.CxMemoryAddress, structType *ast.CXStruct, dimensions []valuetypes.CxMemoryAddress, spaced bool) bool {
	if len(dimensions) == 0 {
		switch {
		case typ == valuetypes.CxTypeCodePointer:
			plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
		case structType != nil:
			return plan.structNode(structType)
		default:
			plan.atomic(typ)
		}
		return true
	}
	stride := sizeBytes
	for i := len(dimensions) - 1; i > 0; i-- {
		if dimensions[i] == 0 {
			stride = valuetypes.PointerSizeBytes
		} else {
			stride *= dimensions[i]
		}
	}
	if uint64(stride) > uint64(^uint32(0)) || uint64(dimensions[0]) > uint64(^uint32(0)) {
		return false
	}
	var at int
	if dimensions[0] == 0 {
		at = plan.begin(ir.CxIrPrintPlanNodeTypeCodeSlice)
	} else {
		at = plan.begin(ir.CxIrPrintPlanNodeTypeCodeArray)
		plan.word(uint32(dimensions[0]))
	}
	plan.word(uint32(stride))
	separator := byte(0)
	if spaced {
		separator = 1
	}
	plan.printPlanBytes = append(plan.printPlanBytes, separator)
	ok := plan.typeNodeAdd(typ, sizeBytes, structType, dimensions[1:], spaced)
	plan.end(at)
	return ok
}

// structNode is appendStructAt.
func (plan *printPlan) structNode(strct *ast.CXStruct) bool {
	prgrm := plan.printPlanProgram
	if offset, found := plan.printPlanStructs[strct]; found {
		at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeReference)
		plan.word(offset)
		plan.end(at)
		return true
	}
	at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeStruct)
	plan.printPlanStructs[strct] = uint32(at - 1)
	plan.word(uint32(len(strct.Fields)))
	offset := valuetypes.CxMemoryAddress(0)
	for _, fieldIndex := range strct.Fields {
		field := prgrm.CXTypeSignatureFromArrayGet(fieldIndex)
		fieldName := prgrm.CXProgramNameBytes(field.NameGid)
		plan.word(uint32(len(fieldName)))
		plan.printPlanBytes = append(plan.printPlanBytes, fieldName...)
		plan.word(uint32(offset))
		if !plan.field(field) {
			return false
		}
		offset += field.SizeGet(prgrm, false)
	}
	plan.end(at)
	return true
}

// field is appendTypeSignatureAt.
func (plan *printPlan) field(signature *ast.CXTypeSignature) bool {
	prgrm := plan.printPlanProgram
	switch signature.Type {
	case ast.TypeAtomic:
		plan.atomic(valuetypes.CxTypeCode(signature.Meta))
		return true
	case ast.TypeArrayAtomic, ast.TypeSliceAtomic:
		details := prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta)
		elementType := valuetypes.CxTypeCode(details.Meta)
		return plan.typeNodeAdd(elementType, elementType.CxTypeCodeSizeInBytesReadFof(), nil, details.Lengths, len(details.Lengths) > 1)
	case ast.TypeStruct:
		return plan.structNode(prgrm.CXTypeSignatureStructFromArrayGet(signature.Meta).StructType)
	case ast.TypeCXArgumentDeprecate:
		return plan.argument(prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta)))
	}
	plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
	return true
}

// structPointer is appendStructPointerAt.
func (plan *printPlan) structPointer(strct *ast.CXStruct) bool {
	if strct == nil {
		plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
		return true
	}
	at := plan.begin(ir.CxIrPrintPlanNodeTypeCodeStructPointer)
	plan.word(uint32(strct.StructSizeGet(plan.printPlanProgram)))
	ok := plan.structNode(strct)
	plan.end(at)
	return ok
}

// argument is appendArgValueAt for element, the last element of an
// argument's field path.
func (plan *printPlan) argument(element *ast.CXArgument) bool {
	typ := element.Type
	if element.PointerTyped() {
		for _, operation := range element.DereferenceOperations {
			if operation == opcodetable.DerefPointer {
				typ = element.PointerTargetType
				break
			}
		}
	}
	dimensions := element.Lengths
	if len(element.Indexes) <= len(dimensions) {
		dimensions = dimensions[len(element.Indexes):]
	}
	specifiers := printPlanSpecifiers(element)
	if direct, behind := element.DirectDimensions(); behind && len(element.Indexes) <= direct {
		dimensions = element.Lengths[len(element.Indexes):direct]
		return plan.typeNodeAdd(valuetypes.CxTypeCodePointer, valuetypes.PointerSizeBytes, nil, dimensions, len(dimensions) > 1)
	}
	if len(specifiers) > 1 && specifiers[1] == opcodetable.DeclarationPointer && (len(dimensions) > 0 || len(specifiers) == 2) {
		if len(dimensions) == 0 && element.StructType != nil {
			return plan.structPointer(element.StructType)
		}
		return plan.typeNodeAdd(valuetypes.CxTypeCodePointer, valuetypes.PointerSizeBytes, nil, dimensions, len(dimensions) > 1)
	}
	if len(dimensions) == 0 && len(specifiers) > 2 && specifiers[len(specifiers)-1] == opcodetable.DeclarationPointer {
		plan.leaf(ir.CxIrPrintPlanNodeTypeCodePointer)
		return true
	}
	return plan.typeNodeAdd(typ, element.SizeBytes, element.StructType, dimensions, len(dimensions) > 1)
}

// printPlanSpecifiers is printSpecifiers of t1-cx-compiler-program-syntax-tree: the specifiers
// of the value element reads, without those its dereferences and indexes
// remove.
func printPlanSpecifiers(element *ast.CXArgument) []int {
	var specifiers []int
	for _, specifier := range element.DeclarationSpecifiers {
		switch specifier {
		case opcodetable.DeclarationDeref, opcodetable.DeclarationIndexing:
			if len(specifiers) > 0 {
				specifiers = specifiers[:len(specifiers)-1]
			}
		default:
			specifiers = append(specifiers, specifier)
		}
	}
	return specifiers
}

// printPlanAtomicType returns the type of a plan that is one atomic node,
// and 0 for any other plan.
func printPlanAtomicType(plan []byte) valuetypes.CxTypeCode {
	if len(plan) != 6 || ir.CxIrPrintPlanNodeTypeCode(plan[0]) != ir.CxIrPrintPlanNodeTypeCodeAtomic {
		return 0
	}
	return valuetypes.CxTypeCode(plan[5])
}
