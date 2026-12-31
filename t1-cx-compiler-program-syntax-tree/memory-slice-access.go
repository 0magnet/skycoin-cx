package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// TODO: rewrite slice api.
// TODO: remove all offset > 0 tests.
// TODO: panic(types.CX_RUNTIME_*) instead of silent failure.

// SliceIndexValid ...
func SliceIndexValid(prgrm *CXProgram, offset valuetypes.CxMemoryAddress, index valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) bool {
	sliceElementCount := SliceLenGet(prgrm, offset)
	elementsSizeBytes := sliceElementCount * sizeofElement
	index -= valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes + offset
	// An index before the data wraps to a large value and fails index < bytesLen.
	if index < elementsSizeBytes && (index%sizeofElement) == 0 {
		return true
	}
	return false
}

// SliceOffsetGet ...
func SliceOffsetGet(prgrm *CXProgram, fp valuetypes.CxMemoryAddress, argTypeSig *CXTypeSignature) valuetypes.CxMemoryAddress {
	var element *CXArgument
	if argTypeSig.Type == TypeCXArgumentDeprecate {
		// OBJMODEL: state.CXArgumentMng.CXArgumentFind(gid), phase 5 #327.
		// Now an arena getter, site S0386.
		arg := prgrm.CXArgFromArrayGet(CXArgumentIndex(argTypeSig.Meta))
		element = arg.AssignmentElementGet(prgrm)

		if element.SliceTyped() {
			return valuetypes.PtrRead(prgrm.Memory, FinalOffsetGet(prgrm, fp, nil, argTypeSig))
		}
	} else if argTypeSig.Type == TypeAtomic || argTypeSig.Type == TypePointerAtomic {
		return valuetypes.InvalidPointer
	} else if argTypeSig.Type == TypeSliceAtomic || argTypeSig.Type == TypePointerSliceAtomic {
		return valuetypes.PtrRead(prgrm.Memory, FinalOffsetGet(prgrm, fp, nil, argTypeSig))
	} else if argTypeSig.Type == TypeStruct || argTypeSig.Type == TypePointerStruct {
		return valuetypes.PtrRead(prgrm.Memory, FinalOffsetGet(prgrm, fp, nil, argTypeSig))
	} else {
		RuntimeFaultRaise(prgrm, RuntimeTypeUnknown{})
	}

	return valuetypes.InvalidPointer
}

// SliceHeaderGet returns the capacity and length of the slice object at
// offset. A slice outside program memory, which only a damaged state or
// image holds, raises RuntimeAddressInvalid and reads as empty.
func SliceHeaderGet(prgrm *CXProgram, offset valuetypes.CxMemoryAddress) []byte {
	if offset > 0 && offset.CxMemoryAddressValidCheckFof() {
		end := uint64(offset) + uint64(valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes)
		if end > uint64(len(prgrm.Memory)) {
			RuntimeFaultRaise(prgrm, RuntimeAddressInvalid{})
			return make([]byte, opcodetable.SliceHeaderSizeBytes)
		}
		return prgrm.Memory[offset+valuetypes.ObjectHeaderSizeBytes : end]
	}
	return nil
}

// SliceLenGet ...
func SliceLenGet(prgrm *CXProgram, offset valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	if offset > 0 && offset.CxMemoryAddressValidCheckFof() {
		sliceHeader := SliceHeaderGet(prgrm, offset)
		return valuetypes.PtrRead(sliceHeader, valuetypes.PointerSizeBytes)
	}
	return 0
}

// SliceGet ...
func SliceGet(prgrm *CXProgram, offset valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) []byte {
	if offset > 0 && offset.CxMemoryAddressValidCheckFof() {
		sliceElementCount := SliceLenGet(prgrm, offset)
		if sliceElementCount > 0 && sliceElementCount.CxMemoryAddressValidCheckFof() {
			elementsOffset := offset + valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes - valuetypes.PointerSizeBytes
			elementsSizeBytes := valuetypes.PointerSizeBytes + sliceElementCount*sizeofElement
			return prgrm.Memory[elementsOffset : elementsOffset+elementsSizeBytes]
		}
	}
	return nil
}

// SliceElementsGet ...
func SliceElementsGet(prgrm *CXProgram, offset valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) []byte {
	if slice := SliceGet(prgrm, offset, sizeofElement); slice != nil {
		return slice[valuetypes.PointerSizeBytes:]
	}
	return nil
}

// SliceResizeEx does the logic required by `SliceResize`. It is separated because some other functions might have access to the offsets of the slices, but not the `CXArgument`s.
// GCREACH: allocates a larger slice object, which adds to the GC pressure,
// see docs/GarbageCollector.md.
func SliceResizeEx(prgrm *CXProgram, outputSliceOffset valuetypes.CxMemoryAddress, count valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	var outputSliceHeader []byte
	var outputSliceCap valuetypes.CxMemoryAddress

	if outputSliceOffset > 0 && outputSliceOffset.CxMemoryAddressValidCheckFof() {
		outputSliceHeader = SliceHeaderGet(prgrm, outputSliceOffset)
		outputSliceCap = valuetypes.PtrRead(outputSliceHeader, 0)
	}

	var outputElementCount = count
	var newCap = outputSliceCap
	if outputElementCount > newCap {
		newCap = sliceCapacityGrow(prgrm, newCap, outputElementCount, sizeofElement)
		if prgrm.RuntimeFaultRaised() {
			return outputSliceOffset
		}
		var outputObjectSizeBytes = valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes + newCap*sizeofElement
		heapObjectAddress := SequenceAllocate(prgrm, outputObjectSizeBytes)
		if heapObjectAddress == 0 {
			return outputSliceOffset
		}
		outputSliceOffset = heapObjectAddress
		valuetypes.PtrWrite(valuetypes.ObjectHeaderGet(prgrm.Memory, outputSliceOffset), valuetypes.ObjectGCHeaderSizeBytes, outputObjectSizeBytes)

		outputSliceHeader = SliceHeaderGet(prgrm, outputSliceOffset)
		valuetypes.PtrWrite(outputSliceHeader, 0, newCap)
	}

	if outputSliceHeader != nil {
		valuetypes.PtrWrite(outputSliceHeader, valuetypes.PointerSizeBytes, outputElementCount)
	}
	return outputSliceOffset
}

// SliceElementLimit is the most elements of sizeofElement bytes that one
// slice object can hold within the heap cap of prgrm.
func SliceElementLimit(prgrm *CXProgram, sizeofElement valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	var limit valuetypes.CxMemoryAddress
	if heapCap := HeapCap(prgrm); heapCap > valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes {
		limit = heapCap - valuetypes.ObjectHeaderSizeBytes - opcodetable.SliceHeaderSizeBytes
	}
	if sizeofElement > 1 {
		limit /= sizeofElement
	}
	return limit
}

// sliceCapacityGrow doubles capacity up to at least requiredElementCount elements. A slice too
// large for the heap is a heap exhausted error, before its size can wrap.
func sliceCapacityGrow(prgrm *CXProgram, capacity valuetypes.CxMemoryAddress, requiredElementCount valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	limit := SliceElementLimit(prgrm, sizeofElement)
	if requiredElementCount > limit {
		HeapOutOfMemory(prgrm, uint64(valuetypes.ObjectHeaderSizeBytes+opcodetable.SliceHeaderSizeBytes)+uint64(requiredElementCount)*uint64(sizeofElement))
		return requiredElementCount
	}
	grown := limit
	if capacity <= limit/2 {
		grown = capacity * 2
	}
	if grown < requiredElementCount {
		grown = requiredElementCount
	}
	return grown
}

// SliceResize ...
// GCREACH: allocates a larger slice object, which adds to the GC pressure,
// see docs/GarbageCollector.md.
func SliceResize(prgrm *CXProgram, fp valuetypes.CxMemoryAddress, out *CXTypeSignature, inp *CXTypeSignature, count valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) valuetypes.CxMemoryAddress {
	inputSliceOffset := SliceOffsetGet(prgrm, fp, inp)
	if prgrm.RuntimeFaultRaised() {
		return inputSliceOffset
	}
	outputSliceOffset := SliceResizeEx(prgrm, inputSliceOffset, count, sizeofElement)
	if prgrm.RuntimeFaultRaised() {
		return inputSliceOffset
	}
	// SliceResizeEx may collect, which moves the input slice.
	inputSliceOffset = SliceOffsetGet(prgrm, fp, inp)

	if outputSliceOffset != inputSliceOffset {
		inputElementCount := SliceLenGet(prgrm, inputSliceOffset)
		if inputElementCount > 0 {
			SliceCopy(prgrm, fp, outputSliceOffset, inp, inputElementCount, sizeofElement)
		}
	}

	return outputSliceOffset
}

// SliceCopyEx does the logic required by `SliceCopy`. It is separated because some other functions might have access to the offsets of the slices, but not the `CXArgument`s.
func SliceCopyEx(prgrm *CXProgram, outputSliceOffset valuetypes.CxMemoryAddress, inputSliceOffset valuetypes.CxMemoryAddress, count valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) {
	var inputElementCount valuetypes.CxMemoryAddress
	if inputSliceOffset != 0 && inputSliceOffset.CxMemoryAddressValidCheckFof() {
		inputElementCount = SliceLenGet(prgrm, inputSliceOffset)
	}

	if outputSliceOffset > 0 && outputSliceOffset.CxMemoryAddressValidCheckFof() {
		outputSliceElements := SliceElementsGet(prgrm, outputSliceOffset, sizeofElement)
		if (outputSliceOffset != inputSliceOffset) && inputElementCount > 0 {
			copy(outputSliceElements, SliceElementsGet(prgrm, inputSliceOffset, sizeofElement))
		}
	}
}

// SliceCopy copies the contents from the slice located at `inputSliceOffset` to the slice located at `outputSliceOffset`.
func SliceCopy(prgrm *CXProgram, fp valuetypes.CxMemoryAddress, outputSliceOffset valuetypes.CxMemoryAddress, inp *CXTypeSignature, count valuetypes.CxMemoryAddress, sizeofElement valuetypes.CxMemoryAddress) {
	inputSliceOffset := SliceOffsetGet(prgrm, fp, inp)
	if prgrm.RuntimeFaultRaised() {
		return
	}
	SliceCopyEx(prgrm, outputSliceOffset, inputSliceOffset, count, sizeofElement)
}

// SliceAppendWrite writes `object` to a slice that is guaranteed to be able to hold `object`, i.e. it had to be checked by `sliceAppendResize` first in case it needed to be resized.
func SliceAppendWrite(prgrm *CXProgram, outputSliceOffset valuetypes.CxMemoryAddress, elementBytes []byte, index valuetypes.CxMemoryAddress) {
	sizeofElement := valuetypes.IntToPtrCast(len(elementBytes))
	outputSliceElements := SliceElementsGet(prgrm, outputSliceOffset, sizeofElement)
	copy(outputSliceElements[index*sizeofElement:], elementBytes)
}

// SliceAppendWriteByte writes `object` to a slice that is guaranteed to be able to hold `object`, i.e. it had to be checked by `sliceAppendResize` first in case it needed to be resized.
func SliceAppendWriteByte(prgrm *CXProgram, outputSliceOffset valuetypes.CxMemoryAddress, elementBytes []byte, index valuetypes.CxMemoryAddress) {
	outputSliceElements := SliceElementsGet(prgrm, outputSliceOffset, 1)
	copy(outputSliceElements[index:], elementBytes)
}

// SliceWrite is used to create slices in the backend, i.e. not by calling `append`
// in a CX program, but rather by the CX code itself. This function is used by
// serialization and to store OS input arguments.
// GCREACH: allocates a larger slice object, which adds to the GC pressure,
// see docs/GarbageCollector.md.
func SliceWrite(prgrm *CXProgram, off valuetypes.CxMemoryAddress, inp []byte) valuetypes.CxMemoryAddress {
	// TODO: Check all these parses from/to int32/int.
	var inputElementCount valuetypes.CxMemoryAddress
	if off != 0 && off.CxMemoryAddressValidCheckFof() {
		inputElementCount = SliceLenGet(prgrm, off)
	}

	inputSizeBytes := valuetypes.IntToPtrCast(len(inp))
	// We first check if a resize is needed. If a resize occurred
	// the address of the new slice will be stored in `newOff` and will
	// be different to `off`.
	newOff := SliceResizeEx(prgrm, off, inputElementCount+1, inputSizeBytes)
	if prgrm.RuntimeFaultRaised() {
		return off
	}

	// Copy the data from the old slice at `off` to `newOff`.
	SliceCopyEx(prgrm, newOff, off, inputElementCount, inputSizeBytes)

	// Write the new slice element `inp` to the slice located at `newOff`.
	SliceAppendWrite(prgrm, newOff, inp, inputElementCount)
	return newOff

}
