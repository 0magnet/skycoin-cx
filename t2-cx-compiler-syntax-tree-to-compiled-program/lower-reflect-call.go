package lower

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The type table is built from the
	// program before the run and allocates nothing at run time, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// reflectTablePlace places the type table of the reflect library before any
// function lowers, so the scratch starts after it. Without a heap it ends the
// data segment, with one it lies after the heap, which starts where the data
// segment ends. No instruction writes it, so in the data segment it is read
// only (decision D150), unless the program calls the meta library, which adds
// records to it (decision D151), or the compiler library, which adds the types
// of a parsed program (D152).
func (s *state) reflectTablePlace() {
	table := ast.ReflectTableBuild(s.stateProgram)
	s.stateReflectTable = s.stateDataEnd + s.stateHeapSizeBytes
	s.stateReflectTypes = table.ReflectTableTypes
	if s.stateHeapSizeBytes != 0 {
		s.stateImage.CxIrImageTypeTable = table.ReflectTableBytes
		return
	}
	s.stateImage.CxIrImageInitialMemory = append(s.stateImage.CxIrImageInitialMemory, table.ReflectTableBytes...)
	s.stateDataEnd += uint32(len(table.ReflectTableBytes))
	if used := &s.stateProgram.ProgramLibrariesUsed; !used[opcodetable.LibraryCodeMeta] && !used[opcodetable.LibraryCodeCompiler] {
		s.stateReadOnly = append(s.stateReadOnly, ir.CxIrAddressRange{CxIrAddressRangeStart: s.stateReflectTable, CxIrAddressRangeEnd: s.stateDataEnd})
	}
}

// reflectCall gives a reflect, serialize or meta opcode the address of the
// type table, and reflect.CxValueReadType the type number of its input,
// which the compiler knows. Any other library opcode is returned as it is.
func (s *state) reflectCall(call ir.CxIrInstruction, inputs []ast.CXTypeSignatureIndex) (ir.CxIrInstruction, ReasonCode) {
	if !ir.OpcodeTypeTableUses(call.CxIrInstructionOpcode) {
		return call, ReasonNone
	}
	call.CxIrInstructionAux = s.stateReflectTable
	if call.CxIrInstructionOpcode == ir.OpcodeReflectCxTypeOfValueGet {
		if len(inputs) != 1 {
			return call, ReasonOperandCount
		}
		index, found := s.stateReflectTypes[inputs[0]]
		if !found {
			return call, ReasonOperandNotScalar
		}
		call.CxIrInstructionN = uint32(index)
	}
	return call, ReasonNone
}
