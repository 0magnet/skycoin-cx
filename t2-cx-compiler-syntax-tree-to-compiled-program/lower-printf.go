package lower

import (
	"encoding/binary"
	"fmt"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Lowering rejects heap operands,
	// so vm code never reaches the GC, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// printfStep is one piece of a printf: constant text, or the value of input
// printfStepInput printed by printfStepInstr, which reads
// printfStepSizeBytes bytes.
type printfStep struct {
	printfStepText      []byte
	printfStepInput     int
	printfStepInstr     ir.CxIrInstruction
	printfStepSizeBytes uint32
	// printfStepPlan is the print plan of a whole value, printed from its
	// address by OpcodePrintPlan.
	printfStepPlan []byte
}

// printf lowers a printf whose format is a str literal. The format is read
// at lower time as buildString in t2-cx-runtime-language-opcodes reads it, so the image holds
// constant text and one print per value.
func (s *state) printf(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex, outputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, ReasonCode) {
	if len(inputs) == 0 || len(outputs) != 0 {
		return code, ReasonOperandCount
	}
	code, steps, values, reason := s.printfValues(code, inputs)
	if reason != ReasonNone {
		return code, reason
	}
	return s.printfEmit(code, steps, values, false), ReasonNone
}

// printfValues reads the format of a printf or sprintf and lowers its
// values. The old loop computes the address of every input before printing.
func (s *state) printfValues(code []ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex) ([]ir.CxIrInstruction, []printfStep, []operand, ReasonCode) {
	format, reason := s.printfFormat(inputs[0])
	if reason != ReasonNone {
		return code, nil, nil, reason
	}
	steps, reason := s.printfSteps(format, inputs)
	if reason != ReasonNone {
		return code, nil, nil, reason
	}

	values := make([]operand, len(inputs))
	for i := 1; i < len(inputs); i++ {
		var p place
		if code, p, reason = s.placeOf(code, inputs[i]); reason != ReasonNone {
			return code, nil, nil, reason
		}
		sizeBytes, planned := uint32(0), -1
		for k, step := range steps {
			if step.printfStepText == nil && step.printfStepInput == i {
				sizeBytes = step.printfStepSizeBytes
				if step.printfStepPlan != nil {
					planned = k
				}
			}
		}
		if planned >= 0 {
			// A plan reads the value from its address, a static place or the
			// address slot of a computed one, see ir.CxIrPrintPlanNodeTypeCode.
			header := []byte{0, 0, 0, 0, 0}
			if p.placeComputed {
				header[0] = 1
				binary.LittleEndian.PutUint32(header[1:], p.placeConstant)
				values[i] = operand{operandOffset: p.placeOffset, operandSizeBytes: 4}
			} else {
				p.placeSizeBytes = 1
				if values[i], reason = s.placeStatic(p); reason != ReasonNone {
					return code, nil, nil, reason
				}
			}
			steps[planned].printfStepPlan = append(header, steps[planned].printfStepPlan...)
			continue
		}
		if sizeBytes == 0 {
			continue
		}
		p.placeSizeBytes = sizeBytes
		if code, values[i], reason = s.placeRead(code, p); reason != ReasonNone {
			return code, nil, nil, reason
		}
	}
	return code, steps, values, ReasonNone
}

// printfFormatOpcodes are the opcodes that write a piece of a sprintf to its
// format buffer, by the print opcode of a printf.
var printfFormatOpcodes = map[ir.CxIrOpcode]ir.CxIrOpcode{
	ir.OpcodePrintText:  ir.OpcodeFormatText,
	ir.OpcodePrintValue: ir.OpcodeFormatValue,
	ir.OpcodePrintStr:   ir.OpcodeFormatStr,
	ir.OpcodePrintPlan:  ir.OpcodeFormatPlan,
}

// printfEmit appends the prints of steps, or with formatted the writes to the
// format buffer of a sprintf.
func (s *state) printfEmit(code []ir.CxIrInstruction, steps []printfStep, values []operand, formatted bool) []ir.CxIrInstruction {
	for _, step := range steps {
		in := step.printfStepInstr
		if step.printfStepText != nil {
			in = ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintText, CxIrInstructionN: uint32(len(s.stateImage.CxIrImageText)), CxIrInstructionM: uint32(len(step.printfStepText))}
			s.stateImage.CxIrImageText = append(s.stateImage.CxIrImageText, step.printfStepText...)
		} else {
			operandSet(s.stateProgram, &in, 0, values[step.printfStepInput])
		}
		if step.printfStepPlan != nil {
			in.CxIrInstructionN, in.CxIrInstructionM = uint32(len(s.stateImage.CxIrImageText)), uint32(len(step.printfStepPlan))
			s.stateImage.CxIrImageText = append(s.stateImage.CxIrImageText, step.printfStepPlan...)
		}
		if formatted {
			in.CxIrInstructionOpcode = printfFormatOpcodes[in.CxIrInstructionOpcode]
		}
		code = append(code, in)
	}
	return code
}

// printfFormat returns the bytes of a str literal in the data segment.
func (s *state) printfFormat(signatureIndex ast.CXTypeSignatureIndex) ([]byte, ReasonCode) {
	prgrm := s.stateProgram
	signature := prgrm.CXTypeSignatureFromArrayGet(signatureIndex)
	formatName := signature.NameGid
	if signature.Type == ast.TypeCXArgumentDeprecate {
		formatName = prgrm.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta)).NameGid
	}
	code, p, reason := s.placeOf(nil, signatureIndex)
	if reason != ReasonNone || formatName != stringpool.StringGidNil || len(code) > 0 || p.placeFrame {
		return nil, ReasonPrintfFormat
	}
	if _, reason := s.placeStatic(place{placeOffset: p.placeOffset, placeSizeBytes: machinePointerSizeBytes}); reason != ReasonNone {
		return nil, ReasonPrintfFormat
	}
	heapObjectAddress := uint64(valuetypes.PtrRead(prgrm.ProgramMemoryBytesMakeFof(valuetypes.CxMemoryAddress(p.placeOffset), valuetypes.PointerSizeBytes), 0))
	if heapObjectAddress < uint64(s.stateDataStart) || heapObjectAddress+uint64(valuetypes.ObjectHeaderSizeBytes) > uint64(s.stateDataEnd) {
		return nil, ReasonPrintfFormat
	}
	objectSizeBytes := uint64(valuetypes.ObjectSizeRead(prgrm.ProgramMemoryBytesMakeFof(valuetypes.CxMemoryAddress(heapObjectAddress), valuetypes.ObjectHeaderSizeBytes), 0))
	if objectSizeBytes < uint64(valuetypes.ObjectHeaderSizeBytes) || heapObjectAddress+objectSizeBytes > uint64(s.stateDataEnd) {
		return nil, ReasonPrintfFormat
	}
	return prgrm.ProgramMemoryBytesMakeFof(valuetypes.CxMemoryAddress(heapObjectAddress)+valuetypes.ObjectHeaderSizeBytes, valuetypes.CxMemoryAddress(objectSizeBytes)-valuetypes.ObjectHeaderSizeBytes), ReasonNone
}

// printfSteps walks format as buildString does and returns the pieces to
// print. Text pieces next to each other are joined.
func (s *state) printfSteps(format []byte, inputs []ast.CXTypeSignatureIndex) ([]printfStep, ReasonCode) {
	var steps []printfStep
	text := func(piece []byte) {
		if n := len(steps); n > 0 && steps[n-1].printfStepText != nil {
			steps[n-1].printfStepText = append(steps[n-1].printfStepText, piece...)
			return
		}
		steps = append(steps, printfStep{printfStepText: append([]byte{}, piece...)})
	}

	specifiers := 0
	for c := 0; c < len(format); c++ {
		var next byte
		ch := format[c]
		if c < len(format)-1 {
			next = format[c+1]
		}
		if ch == '%' && next == '%' {
			c++
			text([]byte{'%'})
			continue
		}
		if ch != '%' {
			text([]byte{ch})
			continue
		}
		if specifiers+1 == len(inputs) {
			text([]byte(fmt.Sprintf("%%!%c(MISSING)", next)))
			c++
			continue
		}
		if next == '+' && c+2 < len(format) && format[c+2] == 'v' {
			// %+v prints as %v, whose structs name their fields.
			c++
			next = 'v'
		}
		step, printed, reason := s.printfVerb(next, inputs[specifiers+1])
		if reason != ReasonNone {
			return nil, reason
		}
		if printed {
			step.printfStepInput = specifiers + 1
			steps = append(steps, step)
		}
		c++
		specifiers++
	}

	if specifiers != len(inputs)-1 {
		text([]byte("%!(EXTRA "))
		extra := inputs[specifiers+1:]
		for c, signatureIndex := range extra {
			signature := s.stateProgram.CXTypeSignatureFromArrayGet(signatureIndex)
			text([]byte(signature.ValueTypeNameGet(s.stateProgram) + "="))
			step, _, reason := s.printfVerb('v', signatureIndex)
			if reason != ReasonNone {
				return nil, reason
			}
			step.printfStepInput = specifiers + 1 + c
			steps = append(steps, step)
			if c == len(extra)-1 {
				text([]byte(")"))
			} else {
				text([]byte(", "))
			}
		}
	}
	return steps, ReasonNone
}

// printfVerb returns the print of one value for verb, false when buildString
// prints nothing for that verb and type.
func (s *state) printfVerb(verb byte, signatureIndex ast.CXTypeSignatureIndex) (printfStep, bool, ReasonCode) {
	typ := s.printfType(signatureIndex)
	printValueStepMake := func(typ valuetypes.CxTypeCode, verb byte) (printfStep, bool, ReasonCode) {
		return printfStep{
			printfStepInstr:     ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintValue, CxIrInstructionM: uint32(typ), CxIrInstructionN: uint32(verb)},
			printfStepSizeBytes: pointerToUint32(s.stateProgram, typ.CxTypeCodeSizeInBytesReadFof()),
		}, true, ReasonNone
	}
	str := func(mode ir.PrintStrMode) (printfStep, bool, ReasonCode) {
		return printfStep{
			printfStepInstr:     ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintStr, CxIrInstructionN: uint32(mode)},
			printfStepSizeBytes: machinePointerSizeBytes,
		}, true, ReasonNone
	}
	switch verb {
	case 's':
		if typ != valuetypes.CxTypeCodeText {
			return printfStep{}, false, ReasonPrintfFormat
		}
		return str(ir.PrintStrModeRaw)
	case 'd':
		switch typ {
		case valuetypes.CxTypeCodeI8, valuetypes.CxTypeCodeI16, valuetypes.CxTypeCodeI32, valuetypes.CxTypeCodeI64, valuetypes.CxTypeCodeUi8, valuetypes.CxTypeCodeUi16, valuetypes.CxTypeCodeUi32, valuetypes.CxTypeCodeUi64:
			return printValueStepMake(typ, 'd')
		}
		return printfStep{}, false, ReasonNone
	case 'f':
		switch typ {
		case valuetypes.CxTypeCodeF32, valuetypes.CxTypeCodeF64:
			return printValueStepMake(typ, 'f')
		}
		return printfStep{}, false, ReasonNone
	case 'b':
		return printValueStepMake(valuetypes.CxTypeCodeBool, 'b')
	case 'v':
		// The plan says what PrintableValueAppend prints. A single value is
		// printed directly, anything else by its plan.
		plan, known := printPlanOf(s.stateProgram, signatureIndex)
		if !known {
			return printfStep{}, false, ReasonPrintfFormat
		}
		switch printable := printPlanAtomicType(plan); printable {
		case valuetypes.CxTypeCodeText:
			return str(ir.PrintStrModeRaw)
		case valuetypes.CxTypeCodeBool, valuetypes.CxTypeCodeI8, valuetypes.CxTypeCodeI16, valuetypes.CxTypeCodeI32, valuetypes.CxTypeCodeI64,
			valuetypes.CxTypeCodeUi8, valuetypes.CxTypeCodeUi16, valuetypes.CxTypeCodeUi32, valuetypes.CxTypeCodeUi64, valuetypes.CxTypeCodeF32, valuetypes.CxTypeCodeF64:
			return printValueStepMake(printable, 'v')
		}
		s.stateHeapUsed = true
		return printfStep{printfStepInstr: ir.CxIrInstruction{CxIrInstructionOpcode: ir.OpcodePrintPlan}, printfStepPlan: plan}, true, ReasonNone
	}
	return printfStep{}, false, ReasonNone
}

// printfType is the CXValue.Type stepNativeRun gives an input.
func (s *state) printfType(signatureIndex ast.CXTypeSignatureIndex) valuetypes.CxTypeCode {
	signature := s.stateProgram.CXTypeSignatureFromArrayGet(signatureIndex)
	if signature.Type != ast.TypeCXArgumentDeprecate {
		return signature.TypeGet(s.stateProgram)
	}
	arg := s.stateProgram.CXArgFromArrayGet(ast.CXArgumentIndex(signature.Meta))
	if arg.Type == valuetypes.CxTypeCodePointer {
		return arg.PointerTargetType
	}
	return arg.Type
}
