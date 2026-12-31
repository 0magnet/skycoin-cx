package lower

import (
	"bytes"
	"sort"
	"strconv"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"

	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. The side tables read only
	// type signatures and names, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// The side tables of the image, decision D8: the extent, name and type of
// every frame variable, and the literals of the data segment.

// localAdd records the variable of signatureIndex, sizeBytes bytes at offset in
// the frame of the current function.
func (s *state) localAdd(signatureIndex ast.CXTypeSignatureIndex, offset uint32, sizeBytes uint32) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	signatureName := signature.NameGid
	code := valuetypes.CxTypeCodeUndefined
	var typeName valuetypes.CXTypeName
	switch signature.Type {
	case ast.TypeAtomic:
		code = valuetypes.CxTypeCode(signature.Meta)
		typeName = code.TypeName()
	case ast.TypeCXArgumentDeprecate:
		arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta))
		signatureName = arg.NameGid
		typeName = localArgumentTypeName(prgrm, arg)
		if arg.StructType == nil && len(arg.Lengths) == 0 {
			code = arg.Type
		}
	default:
		typeName = signature.TypeStringGet(prgrm)
		if signature.Type == ast.TypePointerAtomic || signature.Type == ast.TypePointerArrayAtomic ||
			signature.Type == ast.TypePointerSliceAtomic || signature.Type == ast.TypePointerStruct {
			typeName = "*" + typeName
		}
	}
	if !localScalar(code) {
		code = valuetypes.CxTypeCodeUndefined
	}
	s.stateLocals = append(s.stateLocals, ir.CxIrLocalVariable{
		CxIrLocalVariableOffset:    offset,
		CxIrLocalVariableSizeBytes: sizeBytes,
		CxIrLocalVariableName:      s.localName(prgrm, signatureName),
		CxIrLocalVariableTypeName:  s.localNameText(ir.CxIrImageNameText(typeName)),
		CxIrLocalVariableType:      code,
	})
}

// localArgumentTypeName spells the type of arg, its lengths, a * for a
// pointer, then the struct or element type.
func localArgumentTypeName(prgrm *ast.CXProgram, arg *ast.CXArgument) valuetypes.CXTypeName {
	var text valuetypes.CXTypeName
	for _, elementCount := range arg.Lengths {
		text += "[" + valuetypes.CXTypeName(strconv.FormatUint(uint64(elementCount), 10)) + "]"
	}
	element := arg.Type
	if arg.Type == valuetypes.CxTypeCodePointer {
		text += "*"
		element = arg.PointerTargetType
	}
	if arg.StructType != nil {
		return text + valuetypes.CXTypeName(prgrm.CXProgramNameText(arg.StructType.NameGid))
	}
	return text + element.TypeName()
}

// localScalar reports whether code is a bool, integer or float type.
func localScalar(code valuetypes.CxTypeCode) bool {
	switch code {
	case valuetypes.CxTypeCodeBool, valuetypes.CxTypeCodeI8, valuetypes.CxTypeCodeI16, valuetypes.CxTypeCodeI32, valuetypes.CxTypeCodeI64,
		valuetypes.CxTypeCodeUi8, valuetypes.CxTypeCodeUi16, valuetypes.CxTypeCodeUi32, valuetypes.CxTypeCodeUi64, valuetypes.CxTypeCodeF32, valuetypes.CxTypeCodeF64:
		return true
	}
	return false
}

func (s *state) localName(prgrm *ast.CXProgram, nameGid stringpool.StringGid) uint32 {
	if nameGid == stringpool.StringGidNil {
		return s.localNameText("")
	}
	// A local variable is n:name, see actions.StripNameNumber.
	text := ir.CxIrImageNameText(prgrm.CXProgramNameText(nameGid))
	if index := bytes.IndexByte(prgrm.CXProgramNameBytes(nameGid), ':'); index >= 0 {
		text = text[index+1:]
	}
	return s.localNameText(text)
}

// localNameText returns the index of text in CxIrImageLocalVariableNames, adding it when
// new.
func (s *state) localNameText(text ir.CxIrImageNameText) uint32 {
	if index, found := s.stateLocalNames[text]; found {
		return index
	}
	index := uint32(len(s.stateImage.CxIrImageLocalVariableNames))
	s.stateImage.CxIrImageLocalVariableNames = append(s.stateImage.CxIrImageLocalVariableNames, text)
	s.stateLocalNames[text] = index
	return index
}

// localsEnd adds the variables of the current function to the image, sorted
// by offset with repeats of one variable left out, and empties the list.
func (s *state) localsEnd(lowered *ir.CxIrFunction) {
	locals := s.stateLocals
	sort.SliceStable(locals, func(i, j int) bool {
		if locals[i].CxIrLocalVariableOffset != locals[j].CxIrLocalVariableOffset {
			return locals[i].CxIrLocalVariableOffset < locals[j].CxIrLocalVariableOffset
		}
		return locals[i].CxIrLocalVariableSizeBytes < locals[j].CxIrLocalVariableSizeBytes
	})
	lowered.CxIrFunctionLocalVariableFirst = uint32(len(s.stateImage.CxIrImageLocalVariables))
	for i, local := range locals {
		if i > 0 && local == locals[i-1] {
			continue
		}
		s.stateImage.CxIrImageLocalVariables = append(s.stateImage.CxIrImageLocalVariables, local)
	}
	lowered.CxIrFunctionLocalVariableCount = uint32(len(s.stateImage.CxIrImageLocalVariables)) - lowered.CxIrFunctionLocalVariableFirst
	s.stateLocals = s.stateLocals[:0]
}

// readOnlyAdd records a literal read from signatureIndex at the static
// place p. A literal is a type signature or argument without a name.
func (s *state) readOnlyAdd(signatureIndex ast.CXTypeSignatureIndex, p place) {
	if p.placeComputed || p.placeFrame || p.placeSizeBytes == 0 {
		return
	}
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	signatureName := signature.NameGid
	if signature.Type == ast.TypeCXArgumentDeprecate {
		arg := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta))
		if len(arg.Indexes) > 0 || len(arg.Fields) > 0 || len(arg.DereferenceOperations) > 0 {
			return
		}
		signatureName = arg.NameGid
	} else if signature.Type != ast.TypeAtomic {
		return
	}
	if signatureName != stringpool.StringGidNil {
		return
	}
	s.stateReadOnly = append(s.stateReadOnly, ir.CxIrAddressRange{CxIrAddressRangeStart: p.placeOffset, CxIrAddressRangeEnd: p.placeOffset + p.placeSizeBytes})
}

// readOnlyEnd sorts and joins the literal spans into CxIrImageReadOnly. It takes
// out every byte an instruction writes at an absolute address and every run
// of literals whose address an instruction takes, so the table holds only
// data no instruction changes.
func (s *state) readOnlyEnd() {
	start, end := s.stateDataStart, s.stateDataEnd
	marks := make([]bool, end-start)
	for _, span := range s.stateReadOnly {
		for address := max(span.CxIrAddressRangeStart, start); address < span.CxIrAddressRangeEnd && address < end; address++ {
			marks[address-start] = true
		}
	}
	for functionIndex := range s.stateImage.CxIrImageFunctions {
		code := s.stateImage.CxIrImageFunctions[functionIndex].CxIrFunctionCode
		for pc := range code {
			if address, found := instrAbsoluteAddress(&code[pc]); found && address >= start && address < end {
				for low := address - start; low < uint32(len(marks)) && marks[low]; low-- {
					marks[low] = false
					if low == 0 {
						break
					}
				}
				for high := address - start + 1; high < uint32(len(marks)) && marks[high]; high++ {
					marks[high] = false
				}
			}
			offset, sizeBytes, writes := instrAbsoluteWrite(&code[pc])
			if !writes {
				continue
			}
			for address := uint64(offset); address < uint64(offset)+uint64(sizeBytes) && address < uint64(end); address++ {
				if address >= uint64(start) {
					marks[address-uint64(start)] = false
				}
			}
		}
	}
	var spans []ir.CxIrAddressRange
	for i := 0; i < len(marks); i++ {
		if !marks[i] {
			continue
		}
		j := i
		for j < len(marks) && marks[j] {
			j++
		}
		spans = append(spans, ir.CxIrAddressRange{CxIrAddressRangeStart: start + uint32(i), CxIrAddressRangeEnd: start + uint32(j)})
		i = j
	}
	s.stateImage.CxIrImageReadOnly = spans
}

// instrAbsoluteWriteMax is the most bytes a scalar opcode writes, an i64,
// ui64 or f64.
const instrAbsoluteWriteMax = 8

// instrAbsoluteWrite returns the operand in writes at an absolute address
// and an upper bound of its size. A write through a computed address is not
// one, the lowering only computes addresses of variables.
func instrAbsoluteWrite(in *ir.CxIrInstruction) (uint32, uint32, bool) {
	if ir.OpcodeLibrary(in.CxIrInstructionOpcode) {
		return 0, 0, false
	}
	switch in.CxIrInstructionOpcode {
	case ir.OpcodeZero:
		return in.CxIrInstructionA, in.CxIrInstructionN, in.CxIrInstructionMode&ir.CxIrInstructionModeFrameA == 0
	case ir.OpcodeReturn, ir.OpcodeJump, ir.OpcodeJumpIf, ir.OpcodeCallFrame, ir.OpcodeCallArg, ir.OpcodeCall,
		ir.OpcodeTestEqual, ir.OpcodeAddressStore, ir.OpcodePrintText, ir.OpcodePrintValue, ir.OpcodePrintStr:
		return 0, 0, false
	}
	sizeBytes := uint32(instrAbsoluteWriteMax)
	switch in.CxIrInstructionOpcode {
	case ir.OpcodeMove, ir.OpcodeCallResult, ir.OpcodeAddressLoad:
		sizeBytes = in.CxIrInstructionN
	}
	return in.CxIrInstructionC, sizeBytes, in.CxIrInstructionMode&ir.CxIrInstructionModeFrameC == 0
}

// instrAbsoluteAddress returns the absolute address whose value in takes as
// a pointer or as the base of an index.
func instrAbsoluteAddress(in *ir.CxIrInstruction) (uint32, bool) {
	switch in.CxIrInstructionOpcode {
	case ir.OpcodeAddressOf, ir.OpcodeAddressIndexStatic:
		return in.CxIrInstructionA, in.CxIrInstructionMode&ir.CxIrInstructionModeFrameA == 0
	}
	return 0, false
}
