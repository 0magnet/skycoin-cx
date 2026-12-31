package ir

// CxIrPrintPlanNodeTypeCode is the kind of a node of a print plan, how OpcodePrintPlan
// and OpcodeFormatPlan print a whole value with printf %v, as
// PrintableValueAppend does. A plan lies in CxIrImageText: a byte that is 1 when
// operand A holds the address of the value rather than being it, a uint32
// added to that address, then one node. Every node is its kind byte, the
// uint32 offset after the header where the node ends, then its fields, all
// little endian. See docs/IR.md "Strings and print plans".
type CxIrPrintPlanNodeTypeCode uint8

const (
	// CxIrPrintPlanNodeTypeCodeAtomic prints the value of the types.Code byte that follows.
	CxIrPrintPlanNodeTypeCodeAtomic CxIrPrintPlanNodeTypeCode = iota + 1
	// CxIrPrintPlanNodeTypeCodePointer prints the pointer at the address, or <nil>.
	CxIrPrintPlanNodeTypeCodePointer
	// CxIrPrintPlanNodeTypeCodeAddress prints the address itself, &v of a value.
	CxIrPrintPlanNodeTypeCodeAddress
	// CxIrPrintPlanNodeTypeCodeAmpersand prints & and then its child node.
	CxIrPrintPlanNodeTypeCodeAmpersand
	// CxIrPrintPlanNodeTypeCodeArray prints uint32 count elements of the child node,
	// uint32 stride bytes apart, then a separator byte, 1 for a space.
	CxIrPrintPlanNodeTypeCodeArray
	// CxIrPrintPlanNodeTypeCodeSlice is CxIrPrintPlanNodeTypeCodeArray for the slice whose pointer
	// is at the address, its stride and separator byte before the child.
	CxIrPrintPlanNodeTypeCodeSlice
	// CxIrPrintPlanNodeTypeCodeStruct prints uint32 count fields as {name: value, ...},
	// each a uint32 name length, the name, a uint32 offset and its node.
	CxIrPrintPlanNodeTypeCodeStruct
	// CxIrPrintPlanNodeTypeCodeStructPointer prints the struct of uint32 size bytes the
	// pointer at the address points to as &{...}, or <nil>.
	CxIrPrintPlanNodeTypeCodeStructPointer
	// CxIrPrintPlanNodeTypeCodeReference prints the node at the uint32 offset that
	// follows, a struct a field points back to.
	CxIrPrintPlanNodeTypeCodeReference
)
