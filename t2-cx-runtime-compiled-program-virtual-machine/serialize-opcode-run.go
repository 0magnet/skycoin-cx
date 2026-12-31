package vm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	reflecttable "github.com/skycoin/skycoin-cx/t1-cx-compiler-type-table-for-reflection"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// serializeOpcodeRun runs the serialize opcode op on the block at offset,
// decision D150. table is the address of the type table of the reflect
// library in memory. A value or buffer is the address and size
// the lowering wrote. A str or slice of the value lies in the first
// programSizeBytes bytes of memory.
func serializeOpcodeRun(op ir.CxIrOpcode, memory []byte, offset uint32, table uint32, programSizeBytes uint32) {
	var types []byte
	if table < uint32(len(memory)) {
		types = memory[table:]
	}
	program := memory[:min(programSizeBytes, uint32(len(memory)))]
	at := func(delta uint32) valuetypes.CxMemoryAddress { return valuetypes.CxMemoryAddress(offset + delta) }
	const valueOffset = 2 * machinePointerSizeBytes
	switch op {
	case ir.OpcodeSerializeCxSerializeEncodedSizeInBytesGet:
		valuetypes.I32Write(memory, at(8), reflecttable.ReflectTableTypeEncodedSizeInBytesReadFof(types, valuetypes.I64Read(memory, at(0))))
	case ir.OpcodeSerializeCxSerializeValueEncode:
		valuetypes.I32Write(memory, at(2*valueOffset+8), reflecttable.ValueEncode(types, program, reflectBlockBytes(memory, offset), valuetypes.I64Read(memory, at(valueOffset)), reflectBlockBytes(memory, offset+valueOffset+8)))
	case ir.OpcodeSerializeCxSerializeValueDecode:
		valuetypes.I32Write(memory, at(2*valueOffset+8), reflecttable.ValueDecode(types, program, reflectBlockBytes(memory, offset), reflectBlockBytes(memory, offset+valueOffset), valuetypes.I64Read(memory, at(2*valueOffset))))
	}
}

// programMemorySizeBytes is the size of the memory the old loop has: the
// stack, the data segment and the heap at its present size. table is the
// address of the type table, where the data segment of the program ends in an
// image without a heap.
func (machine *CxIrVirtualMachine) programMemorySizeBytes(table uint32) uint32 {
	if machine.CxIrVirtualMachineImage.CxIrImageHeapSizeBytes == 0 {
		return table
	}
	return machine.cxIrVirtualMachineHeapStart + uint32(machine.CxIrVirtualMachineHeapSizeBytes)
}
