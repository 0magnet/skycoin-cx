package vm

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// The heap of a machine is the old loop's heap at the same addresses: it
// starts at the end of the data segment, allocates by bumping
// CxIrVirtualMachineHeapPointer, grows and shrinks by the same ratios and collects at
// the same expressions, so a run leaves the same bytes in the stack, the
// data segment and the heap. See docs/GarbageCollector.md "The vm".

// HeapCollector collects the heap of machine and returns the new heap
// pointer. The host builds the roots from the frames of machine as the old
// loop builds them from its call stack, CxIrVirtualMachineFrames[:CxIrVirtualMachineDepth] and
// then CxIrVirtualMachineFunction at CxIrVirtualMachineFramePointer.
type HeapCollector func(machine *CxIrVirtualMachine) valuetypes.CxMemoryAddress

// heapReset gives the heap its first size and clears the bytes the last run
// used. Bytes above the heap size are cleared when the heap grows into them.
func (machine *CxIrVirtualMachine) heapReset() {
	image := machine.CxIrVirtualMachineImage
	if image.CxIrImageHeapSizeBytes == 0 {
		return
	}
	clear(machine.CxIrVirtualMachineMemory[machine.cxIrVirtualMachineHeapStart : uint64(machine.cxIrVirtualMachineHeapStart)+uint64(machine.CxIrVirtualMachineHeapSizeBytes)])
	heapCap := valuetypes.CxMemoryAddress(image.CxIrImageHeapSizeBytes)
	machine.CxIrVirtualMachineHeapSizeBytes = max(min(valuetypes.CxMemoryAddress(image.CxIrImageHeapSizeInit), heapCap), opcodetable.NullHeapAddressOffset)
	machine.CxIrVirtualMachineHeapPointer = opcodetable.NullHeapAddressOffset
	machine.CxIrVirtualMachineHeapPressure = 0
	machine.CxIrVirtualMachineHeapPressureLimit = machine.heapPressureLimit()
	clear(machine.CxIrVirtualMachineMemory[machine.cxIrVirtualMachineHeapStart : uint64(machine.cxIrVirtualMachineHeapStart)+uint64(machine.CxIrVirtualMachineHeapSizeBytes)])
}

// heapPressureLimit is heapPressureLimit of the old loop: the free heap, but
// no more than half of what is left below the heap cap.
func (machine *CxIrVirtualMachine) heapPressureLimit() valuetypes.CxMemoryAddress {
	heapCap := valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineImage.CxIrImageHeapSizeBytes)
	room := heapCap - min(machine.CxIrVirtualMachineHeapPointer, heapCap)
	return min(machine.CxIrVirtualMachineHeapSizeBytes-machine.CxIrVirtualMachineHeapPointer, room/2)
}

// heapResize is MemoryResize of the old loop. Growing clears the new bytes
// but those from keptFrom to keptTo, a payload written before its object
// was allocated. Nothing is kept when both are 0.
func (machine *CxIrVirtualMachine) heapResize(heapSizeBytes valuetypes.CxMemoryAddress, expand bool, keptFrom uint64, keptTo uint64) {
	heapSizeBytes = min(heapSizeBytes, valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineImage.CxIrImageHeapSizeBytes))
	if heapSizeBytes == machine.CxIrVirtualMachineHeapSizeBytes {
		return
	}
	if expand && heapSizeBytes > machine.CxIrVirtualMachineHeapSizeBytes {
		start := uint64(machine.cxIrVirtualMachineHeapStart)
		low, high := start+uint64(machine.CxIrVirtualMachineHeapSizeBytes), start+uint64(heapSizeBytes)
		clear(machine.CxIrVirtualMachineMemory[low:max(low, min(high, keptFrom))])
		clear(machine.CxIrVirtualMachineMemory[max(low, min(high, keptTo)):high])
	}
	machine.CxIrVirtualMachineHeapSizeBytes = heapSizeBytes
}

// heapAllocate is SequenceAllocate of the old loop. It returns the address
// of sizeBytes new bytes, or false after it set CxIrVirtualMachineHeapRequest for
// CxIrRunStopCodeHeapExhausted. The last kept bytes of the object are already written
// and growing the heap keeps them.
func (machine *CxIrVirtualMachine) heapAllocate(sizeBytes valuetypes.CxMemoryAddress, kept valuetypes.CxMemoryAddress) (uint32, bool) {
	address := machine.CxIrVirtualMachineHeapPointer
	free := address + sizeBytes
	if free > machine.CxIrVirtualMachineHeapSizeBytes {
		if free > valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineImage.CxIrImageHeapSizeBytes) || free < address {
			machine.CxIrVirtualMachineHeapRequest = uint64(sizeBytes)
			return 0, false
		}
		grown := max(free, valuetypes.F32ToPtrCast(float32(free)/(1.0-machine.CxIrVirtualMachineHeapFreeRatioMinimum)))
		end := uint64(machine.cxIrVirtualMachineHeapStart) + uint64(free)
		machine.heapResize(grown, true, end-uint64(kept), end)
	}
	machine.CxIrVirtualMachineHeapPointer = free
	machine.CxIrVirtualMachineHeapPressure += sizeBytes
	return uint32(address) + machine.cxIrVirtualMachineHeapStart, true
}

// heapCollect is the tick of the old loop after an expression that
// allocates: past the pressure limit it collects, then keeps
// MinHeapFreeRatio to MaxHeapFreeRatio of the heap free, as
// GarbageCollectorTrigger does. Without a collector the heap only grows.
func (machine *CxIrVirtualMachine) heapCollect() {
	if machine.CxIrVirtualMachineHeapPressure <= machine.CxIrVirtualMachineHeapPressureLimit || machine.CxIrVirtualMachineHeapCollector == nil {
		return
	}
	previous := machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHeapCollect)
	machine.CxIrVirtualMachineHeapPointer = machine.CxIrVirtualMachineHeapCollector(machine)
	used := machine.CxIrVirtualMachineHeapPointer
	free := 1.0 - float32(used)/float32(machine.CxIrVirtualMachineHeapSizeBytes)
	if free < machine.CxIrVirtualMachineHeapFreeRatioMinimum {
		machine.heapResize(valuetypes.F32ToPtrCast(float32(used)/(1.0-machine.CxIrVirtualMachineHeapFreeRatioMinimum)), true, 0, 0)
	}
	if free > machine.CxIrVirtualMachineHeapFreeRatioMaximum {
		heapSizeBytes := valuetypes.F32ToPtrCast(float32(used) / (1.0 - machine.CxIrVirtualMachineHeapFreeRatioMaximum))
		if heapSizeBytes > valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineImage.CxIrImageHeapSizeInit) {
			machine.heapResize(heapSizeBytes, false, 0, 0)
		}
	}
	machine.CxIrVirtualMachineHeapPressure = 0
	machine.CxIrVirtualMachineHeapPressureLimit = machine.heapPressureLimit()
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(previous)
}

// heapObjectValid reports whether the object at address and sizeBytes bytes of
// it lie in the heap.
func (machine *CxIrVirtualMachine) heapObjectValid(heapObjectAddress uint64, sizeBytes uint64) bool {
	return heapObjectAddress >= uint64(machine.cxIrVirtualMachineHeapStart) && heapObjectAddress+sizeBytes <= uint64(machine.cxIrVirtualMachineHeapEnd)
}

// sliceLength is SliceLenGet of the old loop for the slice pointer object,
// 0 for a nil slice. It returns false for a pointer outside the heap.
func (machine *CxIrVirtualMachine) sliceLength(heapObjectAddress uint64) (uint64, bool) {
	if heapObjectAddress == 0 || heapObjectAddress == uint64(valuetypes.InvalidPointer) {
		return 0, true
	}
	if !machine.heapObjectValid(heapObjectAddress, uint64(valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes)) {
		return 0, false
	}
	return rPointer(machine.CxIrVirtualMachineMemory, uint32(heapObjectAddress)+uint32(valuetypes.ObjectHeaderSizeBytes+valuetypes.PointerSizeBytes)), true
}

// sliceIndex writes to c the address of element i32 b of the slice whose
// pointer is at slot, n bytes per element, as finalOffsetSliceIndexes.
func (machine *CxIrVirtualMachine) sliceIndex(slot uint32, b uint32, c uint32, n uint32) CxIrRunStopCode {
	mem := machine.CxIrVirtualMachineMemory
	heapObjectAddress := rPointer(mem, slot)
	index := rI32(mem, b)
	if index < 0 {
		return machine.slowStop(CxIrRunStopCodeIndexNegative)
	}
	elementCount, valid := machine.sliceLength(heapObjectAddress)
	if !valid {
		return machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	if uint64(index) >= elementCount {
		return machine.slowStop(CxIrRunStopCodeIndexOutOfRange)
	}
	wUI32(mem, c, uint32(heapObjectAddress)+uint32(valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes)+uint32(index)*n)
	return stopSlow
}

// sliceCapacityGrow is sliceCapacityGrow of the old loop: the capacity
// doubles up to at least requiredElementCount elements. A slice too large for the heap
// cap is CxIrRunStopCodeHeapExhausted.
func (machine *CxIrVirtualMachine) sliceCapacityGrow(capacity valuetypes.CxMemoryAddress, requiredElementCount valuetypes.CxMemoryAddress, elementSizeBytes valuetypes.CxMemoryAddress) (valuetypes.CxMemoryAddress, bool) {
	var limit valuetypes.CxMemoryAddress
	if heapCap := valuetypes.CxMemoryAddress(machine.CxIrVirtualMachineImage.CxIrImageHeapSizeBytes); heapCap > valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes {
		limit = heapCap - valuetypes.ObjectHeaderSizeBytes - opcodetable.SliceHeaderSizeBytes
	}
	if elementSizeBytes > 1 {
		limit /= elementSizeBytes
	}
	if requiredElementCount > limit {
		machine.CxIrVirtualMachineHeapRequest = uint64(valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes) + uint64(requiredElementCount)*uint64(elementSizeBytes)
		return 0, false
	}
	grown := limit
	if capacity <= limit/2 {
		grown = capacity * 2
	}
	return max(grown, requiredElementCount), true
}

// sliceAppend runs OpcodeSliceAppend as OpSliceAppend, SliceAppendResize and
// SliceResizeEx do: a slice without room for the new elements moves to a
// new object of twice the capacity, which gets the old elements.
func (machine *CxIrVirtualMachine) sliceAppend(in *ir.CxIrInstruction, a uint32, b uint32, c uint32) CxIrRunStopCode {
	mem := machine.CxIrVirtualMachineMemory
	output, stop := machine.sliceAppendBytes(rPointer(mem, a), in.CxIrInstructionN, in.CxIrInstructionM, mem[b:b+in.CxIrInstructionM*in.CxIrInstructionN])
	if stop != stopSlow {
		return stop
	}
	wPointer(mem, c, output)
	return stopSlow
}

// sliceAppendBytes appends count elements of elementSizeBytes bytes to the slice
// object input and returns the object of the result, as
// sliceAppend does.
func (machine *CxIrVirtualMachine) sliceAppendBytes(input uint64, elementSizeBytes uint32, count uint32, elements []byte) (uint32, CxIrRunStopCode) {
	mem := machine.CxIrVirtualMachineMemory
	const header = uint32(valuetypes.ObjectHeaderSizeBytes)
	inputElementCount, valid := machine.sliceLength(input)
	if !valid {
		return 0, machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	var capacity valuetypes.CxMemoryAddress
	if input != 0 && input != uint64(valuetypes.InvalidPointer) {
		capacity = valuetypes.CxMemoryAddress(rPointer(mem, uint32(input)+header))
	}
	outputElementCount := valuetypes.CxMemoryAddress(inputElementCount) + valuetypes.CxMemoryAddress(count)
	output := uint32(input)
	if outputElementCount > capacity {
		grown, fits := machine.sliceCapacityGrow(capacity, outputElementCount, valuetypes.CxMemoryAddress(elementSizeBytes))
		if !fits {
			return 0, machine.slowStop(CxIrRunStopCodeHeapExhausted)
		}
		objectSizeBytes := valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes + grown*valuetypes.CxMemoryAddress(elementSizeBytes)
		heapObjectAddress, allocated := machine.heapAllocate(objectSizeBytes, 0)
		if !allocated {
			return 0, machine.slowStop(CxIrRunStopCodeHeapExhausted)
		}
		valuetypes.ObjectSizeWrite(mem, valuetypes.CxMemoryAddress(heapObjectAddress), objectSizeBytes)
		wPointer(mem, heapObjectAddress+header, uint32(grown))
		output = heapObjectAddress
	}
	wPointer(mem, output+header+machinePointerSizeBytes, uint32(outputElementCount))
	at := output + header + uint32(opcodetable.SliceHeaderSizeBytes)
	if uint64(output) != input && inputElementCount > 0 {
		from := uint32(input) + header + uint32(opcodetable.SliceHeaderSizeBytes)
		copy(mem[at:at+uint32(inputElementCount)*elementSizeBytes], mem[from:])
	}
	at += uint32(inputElementCount) * elementSizeBytes
	copy(mem[at:at+uint32(len(elements))], elements)
	return output, stopSlow
}

// strAllocate writes a new str object holding text, as StrAllocate.
func (machine *CxIrVirtualMachine) strAllocate(text []byte) (uint32, CxIrRunStopCode) {
	objectSizeBytes := valuetypes.ObjectHeaderSizeBytes + valuetypes.IntToPtrCast(len(text))
	heapObjectAddress, allocated := machine.heapAllocate(objectSizeBytes, 0)
	if !allocated {
		return 0, machine.slowStop(CxIrRunStopCodeHeapExhausted)
	}
	valuetypes.ObjectSizeWrite(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(heapObjectAddress), objectSizeBytes)
	copy(machine.CxIrVirtualMachineMemory[heapObjectAddress+uint32(valuetypes.ObjectHeaderSizeBytes):heapObjectAddress+uint32(objectSizeBytes)], text)
	return heapObjectAddress, stopSlow
}

// escapedAllocate runs OpcodeHeapEscapedAllocate as EscapedAllocate: a new
// object of n payload bytes, header and payload zeroed, whose pointer goes to
// slot.
func (machine *CxIrVirtualMachine) escapedAllocate(slot uint32, n uint32) CxIrRunStopCode {
	mem := machine.CxIrVirtualMachineMemory
	objectSizeBytes := valuetypes.ObjectHeaderSizeBytes + valuetypes.CxMemoryAddress(n)
	heapObjectAddress, allocated := machine.heapAllocate(objectSizeBytes, 0)
	if !allocated {
		return machine.slowStop(CxIrRunStopCodeHeapExhausted)
	}
	clear(mem[heapObjectAddress : heapObjectAddress+uint32(objectSizeBytes)])
	valuetypes.ObjectSizeWrite(mem, valuetypes.CxMemoryAddress(heapObjectAddress), objectSizeBytes)
	wPointer(mem, slot, heapObjectAddress)
	return stopSlow
}

// stringLength is StrSizeRead of the old loop for the str at address.
func (machine *CxIrVirtualMachine) stringLength(address uint32) (int32, bool) {
	heapObjectAddress := rPointer(machine.CxIrVirtualMachineMemory, address)
	if heapObjectAddress == 0 || heapObjectAddress == uint64(valuetypes.InvalidPointer) {
		return 0, true
	}
	if heapObjectAddress < uint64(machine.CxIrVirtualMachineImage.CxIrImageInitialMemoryStart) || heapObjectAddress+uint64(valuetypes.ObjectHeaderSizeBytes) > uint64(machine.cxIrVirtualMachineHeapEnd) {
		return 0, false
	}
	textSizeBytes := valuetypes.ObjectSizeRead(machine.CxIrVirtualMachineMemory, valuetypes.CxMemoryAddress(heapObjectAddress)) - valuetypes.ObjectHeaderSizeBytes
	return int32(textSizeBytes), true
}
