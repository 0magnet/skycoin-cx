package lower

import (
	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Lowering reads them and emits
	// the vm heap opcodes, whose collector the host runs, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// state is one Program call. stateScratchUsed is the scratch the current
// expression uses, stateFrameSizeBytes the frame of the current function.
// All programs share stateTable, so nobody writes it.
type state struct {
	stateProgram              *ast.CXProgram
	stateTable                *opcodeTable
	stateStackSizeBytes       uint32
	stateDataStart            uint32
	stateDataEnd              uint32
	stateScratchUsed          uint32
	stateFrameSizeBytes       uint32
	statePrintfCode           int
	statePrintLineCode        int
	stateLengthCode           int
	stateTimeSleepCode        int
	stateSprintfCode          int
	stateStrConcatenationCode int
	stateStrSubstringCode     int
	stateBytesOfStringCode    int
	stateI32StrCode           int
	stateI64StrCode           int
	stateOsprocRunCode        int
	stateHandOff              bool
	stateImage                ir.CxIrImage
	stateFiles                map[ast.SourceFileGid]uint32
	stateLocals               []ir.CxIrLocalVariable
	stateLocalNames           map[ir.CxIrImageNameText]uint32
	stateReadOnly             []ir.CxIrAddressRange
	// stateReflectTable is the address of the type table of the reflect
	// library, see reflectTablePlace, and stateReflectTypes the type number
	// of each reflect.CxValueReadType input (decision D150).
	stateReflectTable uint32
	stateReflectTypes map[ast.CXTypeSignatureIndex]int32
	// stateHeapSizeBytes is the heap the scratch starts after, 0 until a function
	// uses the heap. stateHeapUsed is set when one does.
	stateHeapSizeBytes uint32
	stateHeapUsed      bool
	// stateOldLoopOperatorsAllowed lowers an operator outside the subset that
	// oldLoopOperatorRunnable accepts to OpcodeOldLoopOperatorRun, for a run in
	// this process. stateAtomicOperatorIndex is the operator being lowered and
	// stateExpressionIndex its expression in the function.
	stateOldLoopOperatorsAllowed bool
	stateAtomicOperatorIndex     int
	stateExpressionIndex         int
}

// function lowers fn into stateImage.CxIrImageFunctions[functionIndex].
func (s *state) function(functionIndex uint32, fn *ast.CXFunction) (CxIrFunctionLowerFailure, bool) {
	s.stateLocals = s.stateLocals[:0]
	failure := CxIrFunctionLowerFailure{CxIrFunctionLowerFailureFunction: functionIndex}
	lowered := ir.CxIrFunction{CxIrFunctionFrameSizeBytes: pointerToUint32(s.stateProgram, fn.FrameSizeBytes)}
	s.stateFrameSizeBytes = lowered.CxIrFunctionFrameSizeBytes

	var reason ReasonCode
	if lowered.CxIrFunctionInputs, reason = s.slots(fn.InputsGet(s.stateProgram), lowered.CxIrFunctionFrameSizeBytes); reason != ReasonNone {
		failure.CxIrFunctionLowerFailureReason = ReasonParameterLayout
		return failure, true
	}
	if lowered.CxIrFunctionOutputs, reason = s.slots(fn.OutputsGet(s.stateProgram), lowered.CxIrFunctionFrameSizeBytes); reason != ReasonNone {
		failure.CxIrFunctionLowerFailureReason = ReasonParameterLayout
		return failure, true
	}
	for i, signatureIndex := range fn.InputsGet(s.stateProgram) {
		s.localAdd(signatureIndex, lowered.CxIrFunctionInputs[i].CxIrFunctionSlotOffset, lowered.CxIrFunctionInputs[i].CxIrFunctionSlotSizeBytes)
	}
	for i, signatureIndex := range fn.OutputsGet(s.stateProgram) {
		s.localAdd(signatureIndex, lowered.CxIrFunctionOutputs[i].CxIrFunctionSlotOffset, lowered.CxIrFunctionOutputs[i].CxIrFunctionSlotSizeBytes)
	}

	lineCount := fn.ExpressionCount
	if lineCount < 0 || lineCount > len(fn.Expressions) {
		assert.RunInvariantTrue(&s.stateProgram.CxIrState.CxIrStateRunInvariant, false, assert.ViolationText("lower: ExpressionCount outside the expressions of "+s.stateProgram.CXProgramNameText(fn.NameGid)))
	}
	expressionPc := make([]uint32, lineCount+1)
	var code []ir.CxIrInstruction
	var fixups []jumpFixup
	var lines []ir.CxIrSourceLine

	for line := 0; line < lineCount; line++ {
		expressionPc[line] = uint32(len(code))
		failure.CxIrFunctionLowerFailureExpression = uint32(line)
		s.stateScratchUsed = 0
		expr := &fn.Expressions[line]

		switch expr.Type {
		case ast.CXOperationTypeLine:
			cxLine, err := s.stateProgram.CXLineReadFof(expr.Index)
			assert.RunInvariantTrue(&s.stateProgram.CxIrState.CxIrStateRunInvariant, err == nil, "lower: CX_LINE index out of range")
			lines = append(lines, ir.CxIrSourceLine{
				CxIrSourceLineProgramCounter: uint32(len(code)),
				CxIrSourceLineFile:           s.file(cxLine.FileName),
				CxIrSourceLineSourceIndex:    uint32(cxLine.LineSourceIndex),
			})
			continue
		case ast.CXOperationTypeAtomicOperator:
		default:
			failure.CxIrFunctionLowerFailureReason = ReasonExpressionType
			return failure, true
		}

		cxAtomicOp, err := s.stateProgram.CXAtomicOpGet(expr.Index)
		assert.RunInvariantTrue(&s.stateProgram.CxIrState.CxIrStateRunInvariant, err == nil, "lower: atomic operator index out of range")
		operator := s.stateProgram.CxIrState.CxIrStateFunctionGetOrNil(cxAtomicOp.Callee)

		switch {
		case operator == nil:
			code, reason = s.declaration(code, cxAtomicOp)
		case operator.BuiltIn() && operator.Opcode == opcodetable.OpFunctionValueCall:
			code, reason = s.functionValueCall(code, cxAtomicOp, operator)
		case operator.BuiltIn():
			var fixup jumpFixup
			var jump bool
			s.stateAtomicOperatorIndex, s.stateExpressionIndex = expr.Index, line
			code, fixup, jump, reason, failure.CxIrFunctionLowerFailureOpcode = s.builtIn(code, line, cxAtomicOp, operator)
			if jump {
				fixups = append(fixups, fixup)
			}
			if reason == ReasonNone && s.stateHandOff && s.opcodePrints(operator.Opcode) {
				code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeOutputHandOff})
			}
		default:
			code, reason = s.call(code, cxAtomicOp, operator)
		}
		if reason != ReasonNone {
			failure.CxIrFunctionLowerFailureReason = reason
			return failure, true
		}
	}

	expressionPc[lineCount] = uint32(len(code))
	code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeReturn})

	for _, fixup := range fixups {
		in := &code[fixup.jumpFixupPc]
		in.CxIrInstructionM = expressionPc[jumpTarget(s.stateProgram, fixup.jumpFixupTrue, lineCount)]
		if fixup.jumpFixupConditional {
			in.CxIrInstructionN = expressionPc[jumpTarget(s.stateProgram, fixup.jumpFixupFalse, lineCount)]
		}
	}

	lowered.CxIrFunctionCode = code
	lowered.CxIrFunctionLineFirst = uint32(len(s.stateImage.CxIrImageLines))
	lowered.CxIrFunctionLineCount = uint32(len(lines))
	s.localsEnd(&lowered)
	s.stateImage.CxIrImageLines = append(s.stateImage.CxIrImageLines, lines...)
	s.stateImage.CxIrImageFunctions[functionIndex] = lowered
	return CxIrFunctionLowerFailure{}, false
}

// declaration zeroes a declared variable, as stepDeclarationRun does. It
// always adds the frame pointer, also for an offset outside the stack.
func (s *state) declaration(code []ir.CxIrInstruction, cxAtomicOp *ast.CXAtomicOperator) ([]ir.CxIrInstruction, ReasonCode) {
	outputs := cxAtomicOp.OutputsGet(s.stateProgram)
	if len(outputs) == 0 {
		return code, ReasonOperandCount
	}
	signature := s.stateProgram.CXTypeSignatureFromArrayGet(outputs[0])
	var offset valuetypes.CxMemoryAddress
	switch signature.Type {
	case ast.TypeCXArgumentDeprecate:
		offset = s.stateProgram.CXArgGet(ast.CXArgumentIndex(signature.Meta)).Offset
	case ast.TypeAtomic, ast.TypePointerAtomic, ast.TypeArrayAtomic, ast.TypePointerArrayAtomic,
		ast.TypeSliceAtomic, ast.TypePointerSliceAtomic, ast.TypeStruct, ast.TypePointerStruct:
		offset = signature.Offset
	default:
		return code, ReasonDeclarationType
	}
	if ast.OffsetEscaped(offset) {
		// escapedSize of the old loop gives the object the size its frame slot
		// would have had.
		objectSizeBytes := signature.SizeGet(s.stateProgram, true)
		if signature.Type == ast.TypeCXArgumentDeprecate {
			objectSizeBytes = ast.ArgSizeGet(s.stateProgram, s.stateProgram.CXArgGet(ast.CXArgumentIndex(signature.Meta)))
		}
		s.stateHeapUsed = true
		return append(code,
			ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHeapEscapedAllocate, CxIrInstructionMode: ir.CxIrInstructionModeFrameA, CxIrInstructionA: pointerToUint32(s.stateProgram, ast.OffsetEscapedSlot(offset)), CxIrInstructionN: pointerToUint32(s.stateProgram, objectSizeBytes)},
			ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHeapCollect}), ReasonNone
	}
	sizeBytes := pointerToUint32(s.stateProgram, signature.SizeGet(s.stateProgram, false))
	if uint64(offset)+uint64(sizeBytes) <= uint64(s.stateFrameSizeBytes) {
		s.localAdd(outputs[0], pointerToUint32(s.stateProgram, offset), sizeBytes)
	}
	return append(code, ir.CxIrInstruction{
		CxIrInstructionOpcode: ir.OpcodeZero,
		CxIrInstructionMode:   ir.CxIrInstructionModeFrameA,
		CxIrInstructionA:      pointerToUint32(s.stateProgram, offset),
		CxIrInstructionN:      sizeBytes,
	}), ReasonNone
}

// builtIn lowers a built-in operator. A jump returns its fixup. The old loop
// computes every operand address before it runs the operator, and so does
// the lowered code.
func (s *state) builtIn(code []ir.CxIrInstruction, line int, cxAtomicOp *ast.CXAtomicOperator, operator *ast.CXFunction) ([]ir.CxIrInstruction, jumpFixup, bool, ReasonCode, uint32) {
	inputs := cxAtomicOp.InputsGet(s.stateProgram)
	outputs := cxAtomicOp.OutputsGet(s.stateProgram)
	opcode := operator.Opcode
	noFixup := jumpFixup{}

	switch opcode {
	case opcodetable.OpNop:
		return code, noFixup, false, ReasonNone, 0
	case opcodetable.OpGoto, opcodetable.OpBreak, opcodetable.OpContinue:
		pc := uint32(len(code))
		code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeJump})
		return code, jumpFixup{jumpFixupPc: pc, jumpFixupTrue: line + cxAtomicOp.ThenDelta + 1}, true, ReasonNone, 0
	case opcodetable.OpJmp, opcodetable.OpAbsJmp:
		if len(inputs) != 1 {
			return code, noFixup, false, ReasonOperandCount, 0
		}
		code, condition, reason := s.read(code, inputs[0])
		if reason != ReasonNone {
			return code, noFixup, false, reason, 0
		}
		pc := uint32(len(code))
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeJumpIf}
		operandSet(s.stateProgram, &in, 0, condition)
		fixup := jumpFixup{
			jumpFixupPc:          pc,
			jumpFixupTrue:        line + cxAtomicOp.ThenDelta + 1,
			jumpFixupFalse:       line + cxAtomicOp.ElseDelta + 1,
			jumpFixupConditional: true,
		}
		if opcode == opcodetable.OpAbsJmp {
			fixup.jumpFixupTrue = cxAtomicOp.ThenDelta + 1
			fixup.jumpFixupFalse = cxAtomicOp.ElseDelta + 1
		}
		return append(code, in), fixup, true, ReasonNone, 0
	case opcodetable.OpIdentity:
		code, reason := s.identity(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case opcodetable.OpTest:
		code, reason := s.test(code, inputs)
		return code, noFixup, false, reason, 0
	case s.statePrintLineCode:
		if len(inputs) != 1 || len(outputs) != 0 {
			return code, noFixup, false, ReasonOperandCount, 0
		}
		code, textOperand, reason := s.read(code, inputs[0])
		if reason != ReasonNone {
			return code, noFixup, false, reason, 0
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintStr, CxIrInstructionN: uint32(ir.PrintStrModeLine)}
		operandSet(s.stateProgram, &in, 0, textOperand)
		return append(code, in), noFixup, false, ReasonNone, 0
	case opcodetable.OpcodeOutputFlush:
		return append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeOutputFlush}), noFixup, false, ReasonNone, 0
	case s.statePrintfCode:
		code, reason := s.printf(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case s.stateSprintfCode:
		code, reason := s.sprintf(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case s.stateStrConcatenationCode:
		code, reason := s.strConcatenation(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case s.stateStrSubstringCode:
		code, reason := s.strSubstring(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case s.stateBytesOfStringCode:
		code, reason := s.sliceOfStr(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case s.stateI32StrCode:
		code, reason := s.strOfInteger(code, inputs, outputs, valuetypes.CxTypeCodeI32)
		return code, noFixup, false, reason, 0
	case s.stateI64StrCode:
		code, reason := s.strOfInteger(code, inputs, outputs, valuetypes.CxTypeCodeI64)
		return code, noFixup, false, reason, 0
	case s.stateLengthCode:
		code, reason := s.sliceLength(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case opcodetable.OpAppend:
		code, reason := s.sliceAppend(code, inputs, outputs)
		return code, noFixup, false, reason, 0
	case opcodetable.OpLibraryCall:
		// osproc.CommandExecuteWithJoinedOutput, the one function still called through LibraryCall, runs
		// on the host through MachineProgramRun.
		if operator.LibraryCode != opcodetable.LibraryCodeOsproc || operator.LibraryFunctionCode != s.stateOsprocRunCode || !s.stateProgram.ProgramLibrariesEnabled[opcodetable.LibraryCodeOsproc] {
			return code, noFixup, false, ReasonLibraryFunctionOutsideSubset, 0
		}
		code, reason := s.libraryCall(code, cxAtomicOp, operator, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeOsprocRun})
		return code, noFixup, false, reason, 0
	}
	if s.oldLoopOperatorRunnable(opcode) {
		if opcodetable.OpcodeLibraryOf(opcode) == opcodetable.LibraryCodeRandom {
			if lowered, direct := s.randomNumber(code, opcode, inputs, outputs); direct {
				return lowered, noFixup, false, ReasonNone, 0
			}
		}
		if opcode == s.stateTimeSleepCode {
			if lowered, direct := s.timeSleep(code, inputs); direct {
				return lowered, noFixup, false, ReasonNone, 0
			}
		}
		return s.oldLoopOperatorRun(code), noFixup, false, ReasonNone, 0
	}
	if function := ast.ExtensionFunctionOf(opcode); function != nil {
		// A registered function runs on vm only through its vm form.
		if function.ExtensionFunctionVmRun == nil {
			return code, noFixup, false, ReasonOpcodeOutsideSubset, uint32(opcode)
		}
		code, reason := s.libraryCall(code, cxAtomicOp, operator, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeExtensionCall, CxIrInstructionN: uint32(opcode - ast.ExtensionFunctionCodeFirst)})
		return code, noFixup, false, reason, 0
	}
	if libraryOpcode := libraryOpcodeOf(opcode); libraryOpcode != ir.OpcodeInvalid {
		if hostAbiCommandFixedSize(libraryOpcode) {
			code, reason := s.hostAbiCommand(code, cxAtomicOp, operator, libraryOpcode)
			return code, noFixup, false, reason, 0
		}
		call, reason := s.reflectCall(ir.CxIrInstruction{CxIrInstructionOpcode: libraryOpcode}, inputs)
		if reason != ReasonNone {
			return code, noFixup, false, reason, 0
		}
		code, reason = s.libraryCall(code, cxAtomicOp, operator, call)
		return code, noFixup, false, reason, 0
	}

	entry := opcodeEntry{}
	if opcode > 0 && opcode < opcodeTableCount {
		entry = s.stateTable[opcode]
	}
	if entry.opcodeEntryOpcode == ir.OpcodeInvalid {
		return code, noFixup, false, ReasonOpcodeOutsideSubset, uint32(opcode)
	}
	if len(inputs) != entry.opcodeEntryInputs || len(outputs) != entry.opcodeEntryOutputs {
		return code, noFixup, false, ReasonOperandCount, 0
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: entry.opcodeEntryOpcode}
	for i, signatureIndex := range inputs {
		var lowered operand
		var reason ReasonCode
		code, lowered, reason = s.read(code, signatureIndex)
		if reason != ReasonNone {
			return code, noFixup, false, reason, 0
		}
		operandSet(s.stateProgram, &in, i, lowered)
	}
	var store pendingStore
	if len(outputs) == 1 {
		var lowered operand
		var reason ReasonCode
		code, lowered, store, reason = s.writeBegin(code, outputs[0], 0)
		if reason != ReasonNone {
			return code, noFixup, false, reason, 0
		}
		operandSet(s.stateProgram, &in, 2, lowered)
	}
	code = append(code, in)
	return writeEnd(code, store), noFixup, false, ReasonNone, 0
}

// identity lowers opIdentity. It either copies the input by value or writes
// its address as a pointer, by the same type tests opIdentity makes.
func (s *state) identity(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 1 || len(outputs) != 1 {
		return code, ReasonOperandCount
	}
	prgrm := s.stateProgram
	input := prgrm.CXTypeSignatureFromArrayGet(inputs[0])
	output := prgrm.CXTypeSignatureFromArrayGet(outputs[0])
	var address bool
	switch output.Type {
	case ast.TypeCXArgumentDeprecate:
		element := prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(output.Meta)).AssignmentElementGet(prgrm)
		address = ast.CXArgumentTakesAddress(prgrm, element, input)
		if ast.CXArgumentStringSlicePointer(element) {
			address = ast.CXTypeSignaturePassBy(prgrm, input) == opcodetable.PassByReference
		}
	case ast.TypeAtomic, ast.TypeSliceAtomic:
		address = output.PassBy == opcodetable.PassByReference
	case ast.TypePointerAtomic:
		address = !ast.CXTypeSignaturePointerValue(prgrm, input)
	case ast.TypeArrayAtomic:
	case ast.TypePointerArrayAtomic, ast.TypePointerSliceAtomic:
		address = input.PassBy == opcodetable.PassByReference
	case ast.TypeStruct, ast.TypePointerStruct:
		address = ast.CXTypeSignatureStructTakesAddress(prgrm, output, input)
	default:
		return code, ReasonOperandNotScalar
	}

	var source place
	var reason ReasonCode
	if code, source, reason = s.placeOf(code, inputs[0]); reason != ReasonNone {
		return code, reason
	}
	if address {
		code, in, reason := s.addressOf(code, source, true)
		if reason != ReasonNone {
			return code, reason
		}
		code, destination, store, reason := s.writeBegin(code, outputs[0], machinePointerSizeBytes)
		if reason != ReasonNone {
			return code, reason
		}
		operandSet(s.stateProgram, &in, 2, destination)
		return writeEnd(append(code, in), store), ReasonNone
	}
	code, sourceOperand, reason := s.placeRead(code, source)
	if reason != ReasonNone {
		return code, reason
	}
	code, destination, store, reason := s.writeBegin(code, outputs[0], sourceOperand.operandSizeBytes)
	if reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeMove, CxIrInstructionN: sourceOperand.operandSizeBytes}
	operandSet(s.stateProgram, &in, 0, sourceOperand)
	operandSet(s.stateProgram, &in, 2, destination)
	return writeEnd(append(code, in), store), ReasonNone
}

// addressOf returns an instruction that writes the address of p as a
// pointer, its output operand still to set. A pointer value of the program
// to a heap object points to its header, as PointerOfAddress makes it.
func (s *state) addressOf(code []ir.CxIrInstruction, p place, pointer bool) ([]ir.CxIrInstruction, ir.CxIrInstruction, ReasonCode) {
	if p.placeComputed {
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressPointer, CxIrInstructionA: p.placeOffset, CxIrInstructionM: p.placeConstant}
		if pointer {
			in.CxIrInstructionN = 1
		}
		return code, in, ReasonNone
	}
	lowered, reason := s.placeStatic(p)
	if reason != ReasonNone {
		return code, ir.CxIrInstruction{}, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressOf}
	operandSet(s.stateProgram, &in, 0, lowered)
	return code, in, ReasonNone
}

// test lowers opTest. assert compares two strs by their bytes, chosen by the
// type of the first input, and any other values by their memory.
func (s *state) test(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) != 3 {
		return code, ReasonOperandCount
	}
	prgrm := s.stateProgram
	first := prgrm.CXTypeSignatureFromArrayGet(inputs[0])
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeTestEqual}
	switch first.Type {
	case ast.TypeCXArgumentDeprecate:
		if prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(first.Meta)).StringTyped() {
			in.CxIrInstructionOpcode = ir.OpcodeTestStrEqual
		}
	case ast.TypeStruct, ast.TypePointerStruct:
		fields := prgrm.CXTypeSignatureStructFromArrayGet(first.Meta).Fields
		if len(fields) > 0 && prgrm.CXArgFromArrayGet(fields[len(fields)-1]).StringTyped() {
			in.CxIrInstructionOpcode = ir.OpcodeTestStrEqual
		}
	case ast.TypeAtomic, ast.TypePointerAtomic, ast.TypeArrayAtomic, ast.TypePointerArrayAtomic, ast.TypeSliceAtomic:
	default:
		return code, ReasonOperandNotScalar
	}
	for i, signatureIndex := range inputs {
		var lowered operand
		var reason ReasonCode
		code, lowered, reason = s.read(code, signatureIndex)
		if reason != ReasonNone {
			return code, reason
		}
		operandSet(s.stateProgram, &in, i, lowered)
		switch i {
		case 0:
			in.CxIrInstructionN = lowered.operandSizeBytes
		case 1:
			in.CxIrInstructionM = lowered.operandSizeBytes
		}
	}
	return append(code, in), ReasonNone
}

// call lowers a call of a function, as stepCallRun and
// stepReturnRun do: wipe the callee frame, copy the inputs or their addresses,
// call, then copy the outputs the caller receives. The addresses of the
// outputs are computed after the call, as stepReturnRun computes them.
func (s *state) call(code []ir.CxIrInstruction, cxAtomicOp *ast.CXAtomicOperator, callee *ast.CXFunction) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	inputs := cxAtomicOp.InputsGet(prgrm)
	outputs := cxAtomicOp.OutputsGet(prgrm)
	calleeInputs := callee.InputsGet(prgrm)
	calleeOutputs := callee.OutputsGet(prgrm)
	if len(inputs) > len(calleeInputs) {
		return code, ReasonOperandCount
	}

	calleeFrameSizeBytes := pointerToUint32(s.stateProgram, callee.FrameSizeBytes)
	code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallFrame, CxIrInstructionN: calleeFrameSizeBytes})
	for i, signatureIndex := range inputs {
		destination, reason := s.slot(calleeInputs[i], calleeFrameSizeBytes)
		if reason != ReasonNone {
			return code, ReasonCalleeLayout
		}
		if code, reason = s.callArgument(code, signatureIndex, destination); reason != ReasonNone {
			return code, reason
		}
	}

	code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCall, CxIrInstructionM: ast.CXFunctionGidSlot(cxAtomicOp.Callee)})
	var sources []ir.CxIrFunctionSlot
	for i, signatureIndex := range calleeOutputs {
		if i >= len(outputs) {
			continue
		}
		source, reason := s.slot(signatureIndex, calleeFrameSizeBytes)
		if reason != ReasonNone {
			return code, ReasonCalleeLayout
		}
		sources = append(sources, source)
	}
	return s.callResults(code, outputs, sources)
}

// callArgument copies the input signatureIndex of a call, or its address
// when it is passed by reference, to destination in the frame at sp.
func (s *state) callArgument(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex, destination ir.CxIrFunctionSlot) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	byReference := signature.PassBy == opcodetable.PassByReference
	if signature.Type == ast.TypeCXArgumentDeprecate {
		byReference = byReference || prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta)).PassBy == opcodetable.PassByReference
	}
	var source place
	var reason ReasonCode
	if code, source, reason = s.placeOf(code, signatureIndex); reason != ReasonNone {
		return code, reason
	}
	var sourceOperand operand
	if byReference {
		if signature.InnerReference(prgrm) {
			return code, ReasonOperandByReference
		}
		var in ir.CxIrInstruction
		if code, in, reason = s.addressOf(code, source, true); reason != ReasonNone {
			return code, reason
		}
		sourceOperand = operand{operandOffset: s.scratch(machinePointerSizeBytes), operandSizeBytes: machinePointerSizeBytes}
		operandSet(s.stateProgram, &in, 2, sourceOperand)
		code = append(code, in)
	} else if code, sourceOperand, reason = s.placeRead(code, source); reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: destination.CxIrFunctionSlotOffset, CxIrInstructionN: sourceOperand.operandSizeBytes}
	operandSet(s.stateProgram, &in, 0, sourceOperand)
	return append(code, in), ReasonNone
}

// callResults copies the outputs of the call that just returned, from the
// sources in its frame at sp, to the operands outputs. A computed output
// goes through scratch.
func (s *state) callResults(code []ir.CxIrInstruction, outputs []ast.CXTypeSignatureIndex, sources []ir.CxIrFunctionSlot) ([]ir.CxIrInstruction, ReasonCode) {
	for i, source := range sources {
		var reason ReasonCode
		var tail []ir.CxIrInstruction
		var destination place
		if tail, destination, reason = s.placeOf(nil, outputs[i]); reason != ReasonNone {
			return code, reason
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallResult, CxIrInstructionA: source.CxIrFunctionSlotOffset, CxIrInstructionN: source.CxIrFunctionSlotSizeBytes}
		if !destination.placeComputed {
			lowered, reason := s.placeStatic(destination)
			if reason != ReasonNone {
				return code, reason
			}
			operandSet(s.stateProgram, &in, 2, lowered)
			code = append(code, in)
			continue
		}
		scratchOperand := operand{operandOffset: s.scratch(source.CxIrFunctionSlotSizeBytes), operandSizeBytes: source.CxIrFunctionSlotSizeBytes}
		operandSet(s.stateProgram, &in, 2, scratchOperand)
		code = append(code, in)
		code = append(code, tail...)
		code = append(code, ir.CxIrInstruction{
			CxIrInstructionOpcode: ir.OpcodeAddressStore,
			CxIrInstructionD:      1,
			CxIrInstructionA:      scratchOperand.operandOffset,
			CxIrInstructionC:      destination.placeOffset,
			CxIrInstructionM:      destination.placeConstant,
			CxIrInstructionN:      source.CxIrFunctionSlotSizeBytes,
		})
	}
	return code, ReasonNone
}

// slots lowers the inputs or outputs of a function to frame slots.
func (s *state) slots(signatures []ast.CXTypeSignatureIndex, frameSizeBytes uint32) ([]ir.CxIrFunctionSlot, ReasonCode) {
	slots := make([]ir.CxIrFunctionSlot, len(signatures))
	for i, signatureIndex := range signatures {
		slot, reason := s.slot(signatureIndex, frameSizeBytes)
		if reason != ReasonNone {
			return nil, reason
		}
		slots[i] = slot
	}
	return slots, ReasonNone
}

// slot lowers a function input or output, which must be a plain variable
// inside a frame of frameSizeBytes bytes.
func (s *state) slot(signatureIndex ast.CXTypeSignatureIndex, frameSizeBytes uint32) (ir.CxIrFunctionSlot, ReasonCode) {
	code, p, reason := s.placeOf(nil, signatureIndex)
	if reason != ReasonNone {
		return ir.CxIrFunctionSlot{}, reason
	}
	if len(code) > 0 || p.placeComputed || !p.placeFrame || uint64(p.placeOffset)+uint64(p.placeSizeBytes) > uint64(frameSizeBytes) {
		return ir.CxIrFunctionSlot{}, ReasonOperandOutsideData
	}
	return ir.CxIrFunctionSlot{CxIrFunctionSlotOffset: p.placeOffset, CxIrFunctionSlotSizeBytes: p.placeSizeBytes}, ReasonNone
}

// read lowers an input operand. A computed place is loaded into scratch.
func (s *state) read(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, operand, ReasonCode) {
	code, p, reason := s.placeOf(code, signatureIndex)
	if reason != ReasonNone {
		return code, operand{}, reason
	}
	return s.placeRead(code, p)
}

// placeRead returns p as an operand, loading a computed place into scratch.
func (s *state) placeRead(code []ir.CxIrInstruction, p place) ([]ir.CxIrInstruction, operand, ReasonCode) {
	if !p.placeComputed {
		lowered, reason := s.placeStatic(p)
		return code, lowered, reason
	}
	lowered := operand{operandOffset: s.scratch(p.placeSizeBytes), operandSizeBytes: p.placeSizeBytes}
	return append(code, ir.CxIrInstruction{
		CxIrInstructionOpcode: ir.OpcodeAddressLoad,
		CxIrInstructionA:      p.placeOffset,
		CxIrInstructionM:      p.placeConstant,
		CxIrInstructionN:      p.placeSizeBytes,
		CxIrInstructionC:      lowered.operandOffset,
	}), lowered, ReasonNone
}

// writeBegin lowers an output operand that an instruction writes sizeBytes bytes
// to, or as many bytes as the operand has when sizeBytes is 0. A computed place
// is written to scratch and copied to its address by writeEnd.
func (s *state) writeBegin(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex, sizeBytes uint32) ([]ir.CxIrInstruction, operand, pendingStore, ReasonCode) {
	code, p, reason := s.placeOf(code, signatureIndex)
	if reason != ReasonNone {
		return code, operand{}, pendingStore{}, reason
	}
	if sizeBytes != 0 {
		p.placeSizeBytes = sizeBytes
	}
	if !p.placeComputed {
		lowered, reason := s.placeStatic(p)
		return code, lowered, pendingStore{}, reason
	}
	lowered := operand{operandOffset: s.scratch(p.placeSizeBytes), operandSizeBytes: p.placeSizeBytes}
	return code, lowered, pendingStore{
		pendingStoreActive: true,
		pendingStoreInstr: ir.CxIrInstruction{
			CxIrInstructionOpcode: ir.OpcodeAddressStore,
			CxIrInstructionD:      1,
			CxIrInstructionA:      lowered.operandOffset,
			CxIrInstructionC:      p.placeOffset,
			CxIrInstructionM:      p.placeConstant,
			CxIrInstructionN:      p.placeSizeBytes,
		},
	}, ReasonNone
}

// scratch reserves sizeBytes bytes of scratch for the current expression and
// returns their absolute address.
func (s *state) scratch(sizeBytes uint32) uint32 {
	address := s.stateDataEnd + s.stateHeapSizeBytes + uint32(len(s.stateImage.CxIrImageTypeTable)) + s.stateScratchUsed
	s.stateScratchUsed += sizeBytes
	if s.stateScratchUsed > s.stateImage.CxIrImageScratchSizeBytes {
		s.stateImage.CxIrImageScratchSizeBytes = s.stateScratchUsed
	}
	return address
}

// placeStatic checks a static place and returns it as an operand. A stack
// offset is relative to the frame and must be inside the frame of the
// current function. The old loop lets a larger one run into the data
// segment. An absolute place must be inside the data segment.
func (s *state) placeStatic(p place) (operand, ReasonCode) {
	lowered := operand{operandOffset: p.placeOffset, operandFrame: p.placeFrame, operandSizeBytes: p.placeSizeBytes}
	if p.placeFrame && uint64(p.placeOffset)+uint64(p.placeSizeBytes) > uint64(s.stateFrameSizeBytes) {
		return operand{}, ReasonOperandOutsideFrame
	}
	if !p.placeFrame && (p.placeOffset < s.stateDataStart || uint64(p.placeOffset)+uint64(p.placeSizeBytes) > uint64(s.stateDataEnd)) {
		return operand{}, ReasonOperandOutsideData
	}
	return lowered, ReasonNone
}

// placeOf lowers the address computation of an operand, the steps
// FinalOffsetGet takes for its type signature. Each index, dereference and
// field becomes code. A place without index or dereference stays static,
// with its field offsets added.
func (s *state) placeOf(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, place, ReasonCode) {
	code, p, reason := s.placeOfSignature(code, signatureIndex)
	if reason == ReasonNone {
		s.readOnlyAdd(signatureIndex, p)
	}
	return code, p, reason
}

// placeOfSignature is placeOf without recording literals.
func (s *state) placeOfSignature(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, place, ReasonCode) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	sizeBytes := pointerToUint32(s.stateProgram, signature.SizeGet(prgrm, false))
	var p place
	var reason ReasonCode
	switch signature.Type {
	case ast.TypeAtomic:
		return s.placeBase(code, signature.Offset, sizeBytes)
	case ast.TypePointerAtomic:
		if signature.Deref {
			return code, place{}, ReasonOperandIndexed
		}
		return s.placeBase(code, signature.Offset, sizeBytes)
	case ast.TypeArrayAtomic, ast.TypePointerArrayAtomic:
		if code, p, reason = s.placeBase(code, signature.Offset, sizeBytes); reason != ReasonNone {
			return code, p, reason
		}
		if signature.Type == ast.TypePointerArrayAtomic {
			if !signature.Deref {
				return code, p, ReasonNone
			}
			if code, reason = s.placeDeref(code, &p); reason != ReasonNone {
				return code, p, reason
			}
		}
		details := prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta)
		elementSizeBytes := pointerToUint32(s.stateProgram, valuetypes.CxTypeCode(details.Meta).CxTypeCodeSizeInBytesReadFof())
		for i, indexSignature := range details.Indexes {
			if i >= len(details.Lengths) {
				return code, p, ReasonOperandIndexed
			}
			stride := pointerToUint32(s.stateProgram, valuetypes.TotalLength(details.Lengths[i+1:])) * elementSizeBytes
			if code, reason = s.placeIndex(code, &p, indexSignature, stride, pointerToUint32(s.stateProgram, details.Lengths[i])); reason != ReasonNone {
				return code, p, reason
			}
		}
		return code, p, ReasonNone
	case ast.TypeSliceAtomic, ast.TypePointerSliceAtomic:
		if code, p, reason = s.placeBase(code, signature.Offset, sizeBytes); reason != ReasonNone {
			return code, p, reason
		}
		details := prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta)
		if signature.Type == ast.TypePointerSliceAtomic {
			if !signature.Deref {
				return code, p, ReasonNone
			}
			// (*p)[i] indexes the slice p points to.
			if code, reason = s.placeDeref(code, &p); reason != ReasonNone || len(details.Indexes) == 0 {
				return code, p, reason
			}
		}
		// The elements of an outer slice are pointers to the inner slices,
		// as finalOffsetSliceIndexes reads them.
		elementSizeBytes := pointerToUint32(s.stateProgram, valuetypes.CxTypeCode(details.Meta).CxTypeCodeSizeInBytesReadFof())
		for i, indexSignature := range details.Indexes {
			stride := elementSizeBytes
			if i+1 < len(details.Lengths) {
				stride = machinePointerSizeBytes
			}
			if code, reason = s.placeSliceIndex(code, &p, indexSignature, stride); reason != ReasonNone {
				return code, p, reason
			}
		}
		return code, p, ReasonNone
	case ast.TypeStruct, ast.TypePointerStruct:
		if code, p, reason = s.placeBase(code, signature.Offset, sizeBytes); reason != ReasonNone {
			return code, p, reason
		}
		if signature.Type == ast.TypePointerStruct && signature.Deref {
			if code, reason = s.placeDeref(code, &p); reason != ReasonNone {
				return code, p, reason
			}
		}
		for _, fieldIndex := range prgrm.CXTypeSignatureStructFromArrayGet(signature.Meta).Fields {
			field := prgrm.CXArgFromArrayGet(fieldIndex)
			placeAdd(&p, pointerToUint32(s.stateProgram, field.Offset))
			if code, reason = s.placeDereferences(code, &p, field); reason != ReasonNone {
				return code, p, reason
			}
		}
		return code, p, ReasonNone
	case ast.TypeCXArgumentDeprecate:
		arg := prgrm.CXArgGet(ast.CXArgumentIndex(signature.Meta))
		if code, p, reason = s.placeBase(code, arg.Offset, sizeBytes); reason != ReasonNone {
			return code, p, reason
		}
		if code, reason = s.placeDereferences(code, &p, arg); reason != ReasonNone {
			return code, p, reason
		}
		for _, fieldIndex := range arg.Fields {
			field := prgrm.CXArgFromArrayGet(fieldIndex)
			placeAdd(&p, pointerToUint32(s.stateProgram, field.Offset))
			if code, reason = s.placeDereferences(code, &p, field); reason != ReasonNone {
				return code, p, reason
			}
		}
		return code, p, ReasonNone
	}
	return code, place{}, ReasonOperandNotScalar
}

// placeBase is a static place at offset, relative to the frame when offset
// is inside the stack. An escaped local lives in a heap object whose pointer
// is in its frame slot, so its place is computed, as frameAddress reads it.
func (s *state) placeBase(code []ir.CxIrInstruction, offset valuetypes.CxMemoryAddress, sizeBytes uint32) ([]ir.CxIrInstruction, place, ReasonCode) {
	if ast.OffsetEscaped(offset) {
		s.stateHeapUsed = true
		p := place{placeOffset: pointerToUint32(s.stateProgram, ast.OffsetEscapedSlot(offset)), placeFrame: true, placeSizeBytes: sizeBytes}
		code, reason := s.placeDeref(code, &p)
		return code, p, reason
	}
	base := pointerToUint32(s.stateProgram, offset)
	return code, place{placeOffset: base, placeFrame: base < s.stateStackSizeBytes, placeSizeBytes: sizeBytes}, ReasonNone
}

// placeSliceIndex replaces p, the place of a slice variable, by the place of
// its element at the i32 at indexSignature, of stride bytes, as
// DereferenceSliceCalculate and finalOffsetSliceIndexes compute it. The
// index is checked against the length of the slice, which the language
// requires (docs/RuntimeChecks.md).
func (s *state) placeSliceIndex(code []ir.CxIrInstruction, p *place, indexSignature ast.CXTypeSignatureIndex, stride uint32) ([]ir.CxIrInstruction, ReasonCode) {
	if stride == 0 {
		return code, ReasonOperandIndexed
	}
	s.stateHeapUsed = true
	code, indexPlace, reason := s.placeOf(code, indexSignature)
	if reason != ReasonNone {
		return code, reason
	}
	indexPlace.placeSizeBytes = 4
	code, index, reason := s.placeRead(code, indexPlace)
	if reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionN: stride}
	operandSet(s.stateProgram, &in, 1, index)
	if p.placeComputed {
		in.CxIrInstructionOpcode = ir.OpcodeAddressSliceIndex
		in.CxIrInstructionA = p.placeOffset
		in.CxIrInstructionM = p.placeConstant
		in.CxIrInstructionC = p.placeOffset
	} else {
		slot, reason := s.placeStatic(place{placeOffset: p.placeOffset, placeFrame: p.placeFrame, placeSizeBytes: machinePointerSizeBytes})
		if reason != ReasonNone {
			return code, reason
		}
		in.CxIrInstructionOpcode = ir.OpcodeAddressSliceIndexStatic
		operandSet(s.stateProgram, &in, 0, slot)
		in.CxIrInstructionC = s.scratch(4)
	}
	*p = place{placeOffset: in.CxIrInstructionC, placeComputed: true, placeSizeBytes: p.placeSizeBytes}
	return append(code, in), ReasonNone
}

// placeDereferences follows the DereferenceOperations of arg as
// calculateDereferencesCompute in t3 does. Array and slice steps are skipped
// when arg has no indexes.
func (s *state) placeDereferences(code []ir.CxIrInstruction, p *place, arg *ast.CXArgument) ([]ir.CxIrInstruction, ReasonCode) {
	indexCount := 0
	derefPointer := false
	pointerFollowed, sliceIndexed := false, false
	var reason ReasonCode
	operations := arg.DereferenceOperations
	for i := 0; i < len(operations); i++ {
		operation := operations[i]
		if len(arg.Indexes) == 0 && operation != opcodetable.DerefPointer {
			continue
		}
		if s.sliceFieldIndexed(arg, operations[i:], indexCount) {
			// The slice of a field: DereferenceArrayCalculate indexes it unchecked, then
			// calculateDereferencesCompute moves into the slice object and checks it.
			stride := pointerToUint32(s.stateProgram, ast.DerefSizeGet(s.stateProgram, arg, indexCount, true, true))
			if code, reason = s.placeSliceIndex(code, p, arg.Indexes[indexCount], stride); reason != ReasonNone {
				return code, reason
			}
			sliceIndexed = true
			indexCount++
			i++
			continue
		}
		switch operation {
		case opcodetable.DerefSlice:
			if indexCount >= len(arg.Indexes) {
				return code, ReasonOperandIndexed
			}
			stride := pointerToUint32(s.stateProgram, ast.DerefSizeGet(s.stateProgram, arg, indexCount, derefPointer, false))
			derefPointer = false
			if code, reason = s.placeSliceIndex(code, p, arg.Indexes[indexCount], stride); reason != ReasonNone {
				return code, reason
			}
			sliceIndexed = true
			indexCount++
		case opcodetable.DerefArray:
			if indexCount >= len(arg.Indexes) || indexCount >= len(arg.Lengths) {
				return code, ReasonOperandIndexed
			}
			// The stride of DereferenceArrayCalculate: the lengths after this
			// one up to a slice dimension, whose elements are slice pointers.
			elementSizeBytes := ast.DerefSizeGet(s.stateProgram, arg, indexCount, derefPointer, true)
			lengths := arg.Lengths[indexCount+1:]
			if direct, behind := arg.DirectDimensions(); behind && indexCount < direct {
				lengths = arg.Lengths[indexCount+1 : direct]
			}
			elements := valuetypes.CxMemoryAddress(1)
			for _, elementCount := range lengths {
				if elementCount == 0 {
					elementSizeBytes = valuetypes.PointerSizeBytes
					break
				}
				elements *= elementCount
			}
			stride := pointerToUint32(s.stateProgram, elements*elementSizeBytes)
			derefPointer = false
			if code, reason = s.placeIndex(code, p, arg.Indexes[indexCount], stride, pointerToUint32(s.stateProgram, arg.Lengths[indexCount])); reason != ReasonNone {
				return code, reason
			}
			indexCount++
		case opcodetable.DerefPointer:
			if code, reason = s.placeDeref(code, p); reason != ReasonNone {
				return code, reason
			}
			derefPointer, pointerFollowed = true, true
		}
	}
	if pointerFollowed && !sliceIndexed && arg.SliceTyped() && len(arg.Fields) == 0 {
		// calculateDereferencesCompute moves such a place into the slice
		// object when the pointer is on the heap, which is not lowered.
		return code, ReasonOperandHeap
	}
	return code, ReasonNone
}

// placeIndex adds the i32 at indexSignature times stride to p, which
// becomes computed, and checks it against elementCount. The old loop reads 4
// bytes at the index whatever its type.
func (s *state) placeIndex(code []ir.CxIrInstruction, p *place, indexSignature ast.CXTypeSignatureIndex, stride uint32, elementCount uint32) ([]ir.CxIrInstruction, ReasonCode) {
	if elementCount == 0 {
		// A dimension of length 0 is a slice field, on the heap.
		return code, ReasonOperandHeap
	}
	code, indexPlace, reason := s.placeOf(code, indexSignature)
	if reason != ReasonNone {
		return code, reason
	}
	indexPlace.placeSizeBytes = 4
	code, index, reason := s.placeRead(code, indexPlace)
	if reason != ReasonNone {
		return code, reason
	}
	in := ir.CxIrInstruction{CxIrInstructionN: stride, CxIrInstructionAux: elementCount}
	operandSet(s.stateProgram, &in, 1, index)
	if p.placeComputed {
		in.CxIrInstructionOpcode = ir.OpcodeAddressIndex
		in.CxIrInstructionA = p.placeOffset
		in.CxIrInstructionM = p.placeConstant
		in.CxIrInstructionC = p.placeOffset
	} else {
		base, reason := s.placeStatic(place{placeOffset: p.placeOffset, placeFrame: p.placeFrame})
		if reason != ReasonNone {
			return code, reason
		}
		in.CxIrInstructionOpcode = ir.OpcodeAddressIndexStatic
		operandSet(s.stateProgram, &in, 0, base)
		in.CxIrInstructionC = s.scratch(4)
	}
	*p = place{placeOffset: in.CxIrInstructionC, placeComputed: true, placeSizeBytes: p.placeSizeBytes}
	return append(code, in), ReasonNone
}

// placeDeref replaces p by the pointer stored at p.
func (s *state) placeDeref(code []ir.CxIrInstruction, p *place) ([]ir.CxIrInstruction, ReasonCode) {
	var in ir.CxIrInstruction
	if p.placeComputed {
		in = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressDeref, CxIrInstructionA: p.placeOffset, CxIrInstructionM: p.placeConstant, CxIrInstructionC: p.placeOffset}
	} else {
		pointer, reason := s.placeStatic(place{placeOffset: p.placeOffset, placeFrame: p.placeFrame, placeSizeBytes: machinePointerSizeBytes})
		if reason != ReasonNone {
			return code, reason
		}
		in = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressDerefStatic, CxIrInstructionC: s.scratch(4)}
		operandSet(s.stateProgram, &in, 0, pointer)
	}
	*p = place{placeOffset: in.CxIrInstructionC, placeComputed: true, placeSizeBytes: p.placeSizeBytes}
	return append(code, in), ReasonNone
}

// file returns the index of the path of file in CxIrImageFileNames, adding it
// when new.
func (s *state) file(file ast.SourceFileGid) uint32 {
	if index, found := s.stateFiles[file]; found {
		return index
	}
	index := uint32(len(s.stateImage.CxIrImageFileNames))
	s.stateImage.CxIrImageFileNames = append(s.stateImage.CxIrImageFileNames, ir.CxIrImageNameText(s.stateProgram.CXProgramSourceFileText(file)))
	s.stateFiles[file] = index
	return index
}

// libraryBuffer lowers a byte buffer input as the address and the byte size
// of the ui8 array or slice, each a pointer, at offset of the block. The vm form
// reads or fills memory there, as the old loop does at the array's offset.
// anyType takes a value of any type, the struct value of the reflect library
// and the value of the serialize library, and the structs of the cxir library.
func (s *state) libraryBuffer(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex, offset uint32, anyType bool) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	if !anyType && signature.Type == ast.TypeSliceAtomic && signature.TypeGet(prgrm) == valuetypes.CxTypeCodeUi8 {
		return s.librarySliceBuffer(code, signatureIndex, offset)
	}
	if !anyType && (signature.Type != ast.TypeArrayAtomic || signature.TypeGet(prgrm) != valuetypes.CxTypeCodeUi8) {
		return code, ReasonOperandNotScalar
	}
	code, p, reason := s.placeOf(code, signatureIndex)
	if reason != ReasonNone {
		return code, reason
	}
	code, address, reason := s.addressOf(code, p, false)
	if reason != ReasonNone {
		return code, reason
	}
	addressSlot := operand{operandOffset: s.scratch(machinePointerSizeBytes), operandSizeBytes: machinePointerSizeBytes}
	operandSet(s.stateProgram, &address, 2, addressSlot)
	// OpcodeAddressOf of an absolute A writes A itself, here the size.
	sizeSlot := operand{operandOffset: s.scratch(machinePointerSizeBytes), operandSizeBytes: machinePointerSizeBytes}
	sizeInstr := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressOf, CxIrInstructionA: p.placeSizeBytes}
	operandSet(s.stateProgram, &sizeInstr, 2, sizeSlot)
	return s.libraryBufferArguments(append(code, address, sizeInstr), offset, addressSlot, sizeSlot), ReasonNone
}

// libraryBufferArguments passes the address and the byte size of a byte buffer input.
func (s *state) libraryBufferArguments(code []ir.CxIrInstruction, offset uint32, addressSlot operand, sizeSlot operand) []ir.CxIrInstruction {
	addressArg := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: offset, CxIrInstructionN: machinePointerSizeBytes}
	operandSet(s.stateProgram, &addressArg, 0, addressSlot)
	sizeArg := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: offset + machinePointerSizeBytes, CxIrInstructionN: machinePointerSizeBytes}
	operandSet(s.stateProgram, &sizeArg, 0, sizeSlot)
	return append(code, addressArg, sizeArg)
}

// librarySliceBuffer is libraryBuffer for a []ui8. The elements start after the headers of the
// slice object, and a nil slice has size 0.
func (s *state) librarySliceBuffer(code []ir.CxIrInstruction, signatureIndex ast.CXTypeSignatureIndex, offset uint32) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	if len(prgrm.CXTypeSignatureArrayFromArrayGet(signature.Meta).Indexes) != 0 {
		return code, ReasonOperandNotScalar
	}
	code, p, reason := s.placeOf(code, signatureIndex)
	if reason != ReasonNone {
		return code, reason
	}
	p.placeSizeBytes = machinePointerSizeBytes
	code, slice, reason := s.placeRead(code, p)
	if reason != ReasonNone {
		return code, reason
	}
	s.stateHeapUsed = true
	addressSlot := operand{operandOffset: s.scratch(machinePointerSizeBytes), operandSizeBytes: machinePointerSizeBytes}
	address := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressPointer, CxIrInstructionM: uint32(valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes)}
	operandSet(prgrm, &address, 0, slice)
	operandSet(prgrm, &address, 2, addressSlot)
	// OpcodeSliceLength writes an i32, so a wider pointer is cleared first.
	sizeSlot := operand{operandOffset: s.scratch(machinePointerSizeBytes), operandSizeBytes: machinePointerSizeBytes}
	sizeClear := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeAddressOf}
	operandSet(prgrm, &sizeClear, 2, sizeSlot)
	sliceByteCount := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeSliceLength}
	operandSet(prgrm, &sliceByteCount, 0, slice)
	operandSet(prgrm, &sliceByteCount, 2, sizeSlot)
	return s.libraryBufferArguments(append(code, address, sizeClear, sliceByteCount), offset, addressSlot, sizeSlot), ReasonNone
}

// libraryCall lowers a call of a system library function that runs on vm,
// as call lowers a call: a block at sp holds the inputs and then the
// outputs at the offsets of the native function, call runs the function on
// it, and the outputs are copied out.
func (s *state) libraryCall(code []ir.CxIrInstruction, cxAtomicOp *ast.CXAtomicOperator, callee *ast.CXFunction, call ir.CxIrInstruction) ([]ir.CxIrInstruction, ReasonCode) {
	prgrm := s.stateProgram
	inputs := cxAtomicOp.InputsGet(prgrm)
	outputs := cxAtomicOp.OutputsGet(prgrm)
	calleeInputs := callee.InputsGet(prgrm)
	calleeOutputs := callee.OutputsGet(prgrm)
	if len(inputs) != len(calleeInputs) || len(outputs) > len(calleeOutputs) {
		return code, ReasonOperandCount
	}
	const blockLimit = ^uint32(0)
	// A byte buffer input has no size of its own, so it takes the two
	// pointers libraryBuffer writes.
	inputSlots := make([]ir.CxIrFunctionSlot, len(calleeInputs))
	for i, signatureIndex := range calleeInputs {
		if libraryBufferInput(prgrm, signatureIndex) {
			inputSlots[i].CxIrFunctionSlotSizeBytes = 2 * machinePointerSizeBytes
			continue
		}
		slot, reason := s.slot(signatureIndex, blockLimit)
		if reason != ReasonNone {
			return code, ReasonCalleeLayout
		}
		inputSlots[i] = slot
	}
	outputSlots, reason := s.slots(calleeOutputs, blockLimit)
	if reason != ReasonNone {
		return code, ReasonCalleeLayout
	}
	// The signatures give the sizes. The block packs the inputs and then the
	// outputs in order, the layout the vm form of the function reads.
	blockSizeBytes := uint32(0)
	for _, slots := range [][]ir.CxIrFunctionSlot{inputSlots, outputSlots} {
		for i := range slots {
			slots[i].CxIrFunctionSlotOffset = blockSizeBytes
			blockSizeBytes += slots[i].CxIrFunctionSlotSizeBytes
		}
	}

	code = append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallFrame, CxIrInstructionN: blockSizeBytes})
	for i, signatureIndex := range inputs {
		if libraryBufferInput(prgrm, calleeInputs[i]) {
			if call.CxIrInstructionOpcode == ir.OpcodeReflectCxTypeOfValueGet {
				continue
			}
			if code, reason = s.libraryBuffer(code, signatureIndex, inputSlots[i].CxIrFunctionSlotOffset, ir.OpcodeTypeTableReads(call.CxIrInstructionOpcode) || ir.OpcodeCxir(call.CxIrInstructionOpcode)); reason != ReasonNone {
				return code, reason
			}
			continue
		}
		if ast.CXTypeSignaturePassBy(prgrm, prgrm.CXTypeSignatureFromArrayGet(signatureIndex)) == opcodetable.PassByReference {
			return code, ReasonOperandByReference
		}
		var inputOperand operand
		if code, inputOperand, reason = s.read(code, signatureIndex); reason != ReasonNone {
			return code, reason
		}
		if inputOperand.operandSizeBytes != inputSlots[i].CxIrFunctionSlotSizeBytes {
			return code, ReasonOperandCount
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: inputSlots[i].CxIrFunctionSlotOffset, CxIrInstructionN: inputOperand.operandSizeBytes}
		operandSet(s.stateProgram, &in, 0, inputOperand)
		code = append(code, in)
	}
	if call.CxIrInstructionOpcode == ir.OpcodeFileReadAllText && len(outputs) > 0 {
		// A failed read leaves the str output as it was, so it goes in first.
		var outputOperand operand
		if code, outputOperand, reason = s.read(code, outputs[0]); reason != ReasonNone {
			return code, reason
		}
		in := ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeCallArg, CxIrInstructionC: outputSlots[0].CxIrFunctionSlotOffset, CxIrInstructionN: outputOperand.operandSizeBytes}
		operandSet(s.stateProgram, &in, 0, outputOperand)
		code = append(code, in)
	}
	code = append(code, call)
	if code, reason = s.callResults(code, outputs, outputSlots[:len(outputs)]); reason != ReasonNone || !ir.OpcodeLibraryAllocates(call.CxIrInstructionOpcode) {
		return code, reason
	}
	s.stateHeapUsed = true
	return append(code, ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodeHeapCollect}), ReasonNone
}

// opcodePrints reports whether the built-in opcode prints, printf,
// string.PrintLine or a typed print. In CxIrRunOutputModeInstant and CxIrRunOutputModeThread an
// OpcodeOutputHandOff follows it (decision D142).
func (s *state) opcodePrints(opcode int) bool {
	if opcode == s.statePrintfCode || opcode == s.statePrintLineCode {
		return true
	}
	if opcode <= 0 || opcode >= opcodeTableCount {
		return false
	}
	switch s.stateTable[opcode].opcodeEntryOpcode {
	case ir.OpcodeBoolPrint, ir.OpcodeI8Print, ir.OpcodeI16Print, ir.OpcodeI32Print, ir.OpcodeI64Print,
		ir.OpcodeUI8Print, ir.OpcodeUI16Print, ir.OpcodeUI32Print, ir.OpcodeUI64Print, ir.OpcodeF32Print, ir.OpcodeF64Print:
		return true
	}
	return false
}
