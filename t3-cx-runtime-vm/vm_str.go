package vm

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
)

// The str opcodes that allocate, see docs/IR.md "Strings". A str is a
// pointer to an object whose payload is its bytes, as in the old loop.

// strConcatenate runs OpcodeStrConcatenation as StrConcatSet: a new object
// holding the str at a and then the str at b, whose pointer goes to c.
func (machine *Machine) strConcatenate(a uint32, b uint32, c uint32) Stop {
	mem := machine.MachineMemory
	first, valid := memoryStrRead(mem, a, machine.machineHeapEnd)
	if !valid {
		return machine.slowStop(StopAddressInvalid)
	}
	second, valid := memoryStrRead(mem, b, machine.machineHeapEnd)
	if !valid {
		return machine.slowStop(StopAddressInvalid)
	}
	size := valuetypes.ObjectHeaderSize + valuetypes.IntToPtrCast(len(first)+len(second))
	object, allocated := machine.heapAllocate(size, 0)
	if !allocated {
		return machine.slowStop(StopHeapExhausted)
	}
	valuetypes.ObjectSizeWrite(mem, valuetypes.Pointer(object), size)
	payload := mem[object+uint32(valuetypes.ObjectHeaderSize) : object+uint32(size)]
	copy(payload[copy(payload, first):], second)
	wPointer(mem, c, object)
	return stopSlow
}

// formatAppend writes text after the bytes sprintf formatted so far. They
// lie where the payload of the next heap object goes, so OpcodeStrOfFormat
// allocates the str around them without a copy. Bytes past the heap cap
// are counted and not written, and that allocation then fails.
func (machine *Machine) formatAppend(text []byte) {
	at := uint64(machine.machineDataEnd) + uint64(machine.MachineHeapPointer) + uint64(valuetypes.ObjectHeaderSize) + uint64(machine.machineFormatLength)
	if at+uint64(len(text)) <= uint64(machine.machineHeapEnd) {
		copy(machine.MachineMemory[at:], text)
	}
	machine.machineFormatLength += uint32(len(text))
}

// strOfFormat runs OpcodeStrOfFormat as sprintf runs StrBytesSet: the
// formatted bytes become a new str whose pointer goes to c.
func (machine *Machine) strOfFormat(c uint32) Stop {
	length := machine.machineFormatLength
	machine.machineFormatLength = 0
	size := valuetypes.ObjectHeaderSize + valuetypes.Pointer(length)
	object, allocated := machine.heapAllocate(size, valuetypes.Pointer(length))
	if !allocated {
		return machine.slowStop(StopHeapExhausted)
	}
	valuetypes.ObjectSizeWrite(machine.MachineMemory, valuetypes.Pointer(object), size)
	wPointer(machine.MachineMemory, c, object)
	return stopSlow
}
