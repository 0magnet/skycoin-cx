package ast

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	gc "github.com/skycoin/skycoin-cx/t2-cx-core-gc"
)

// deserializeHeapCheck fails decoder when the heap objects of the loaded
// prgrm do not follow each other up to the heap pointer, or when a str, a
// slice or a pointer the globals reach leads outside memory. The run reads
// them without a check, so only a damaged image or state gets here.
// GCREACH: walks the global roots and restores the collector types,
// see docs/GarbageCollector.md.
func deserializeHeapCheck(prgrm *CXProgram, decoder *serializeDecoder) {
	check := serializeHeapCheck{memory: prgrm.ProgramMemoryBytesMakeFof(0, prgrm.ProgramMemoryInitial.ProgramMemoryInitialSizeBytes), decoder: decoder, visited: map[valuetypes.CxMemoryAddress]bool{}}
	check.objectsCheck(prgrm.Heap.StartsAt, prgrm.Heap.Pointer)
	if decoder.serializeDecoderError != nil {
		return
	}
	// RunPrepare may swap in a reserved collector, see memoryReserveTake, so
	// cached types must not outlive the check and keep a stale TypeIndex.
	types, collectorTypes := prgrm.Heap.Types, len(prgrm.Heap.Collector.CollectionScratchMemoryTypes)
	for _, root := range gcGlobalRoots(prgrm) {
		check.valueCheck(root.CollectionRootOffset, root.CollectionRootType)
	}
	prgrm.Heap.Types = types
	clear(prgrm.Heap.Collector.CollectionScratchMemoryTypes[collectorTypes:])
	prgrm.Heap.Collector.CollectionScratchMemoryTypes = prgrm.Heap.Collector.CollectionScratchMemoryTypes[:collectorTypes]
}

// serializeHeapCheck holds the memory deserializeHeapCheck walks, the
// reference slots it read and the decoder it fails.
type serializeHeapCheck struct {
	memory  []byte
	decoder *serializeDecoder
	visited map[valuetypes.CxMemoryAddress]bool
}

func (check *serializeHeapCheck) fail(address valuetypes.CxMemoryAddress) {
	if check.decoder.serializeDecoderError == nil {
		check.decoder.serializeDecoderFailWith(serializeFailureHeapReference, uint64(address), len(check.memory))
	}
}

// fits is true when sizeBytes bytes at address are inside memory.
func (check *serializeHeapCheck) fits(address valuetypes.CxMemoryAddress, sizeBytes valuetypes.CxMemoryAddress) bool {
	return uint64(address)+uint64(sizeBytes) <= uint64(len(check.memory))
}

// objectsCheck walks the heap objects from the first one to the heap
// pointer, as the collector does, each a header and its size. An empty
// heap may end past memory, as a program compiled with no heap does.
func (check *serializeHeapCheck) objectsCheck(heapStartsAt valuetypes.CxMemoryAddress, heapPointer valuetypes.CxMemoryAddress) {
	end := min(uint64(heapStartsAt)+uint64(heapPointer), uint64(len(check.memory)))
	for address := uint64(heapStartsAt) + uint64(opcodetable.NullHeapAddressOffset); address < end; {
		if address+uint64(valuetypes.ObjectHeaderSizeBytes) > end {
			check.fail(valuetypes.CxMemoryAddress(address))
			return
		}
		objectSizeBytes := uint64(valuetypes.ObjectSizeRead(check.memory, valuetypes.CxMemoryAddress(address)))
		if objectSizeBytes == 0 {
			return
		}
		if objectSizeBytes < uint64(valuetypes.ObjectHeaderSizeBytes) || address+objectSizeBytes > end {
			check.fail(valuetypes.CxMemoryAddress(address))
			return
		}
		address += objectSizeBytes
	}
}

// valueCheck checks the references of the value of Type t at address.
func (check *serializeHeapCheck) valueCheck(address valuetypes.CxMemoryAddress, t *gc.ReferenceLayout) {
	if t == nil || check.decoder.serializeDecoderError != nil {
		return
	}
	switch t.ReferenceLayoutTypeKind {
	case gc.ReferenceLayoutTypeKindPointer, gc.ReferenceLayoutTypeKindSlice, gc.ReferenceLayoutTypeKindText:
		check.referenceCheck(address, t)
	case gc.ReferenceLayoutTypeKindArray:
		for i := valuetypes.CxMemoryAddress(0); i < t.ReferenceLayoutElementCount; i++ {
			check.valueCheck(address+i*t.ReferenceLayoutElementSizeBytes, t.ReferenceLayoutElement)
		}
	case gc.ReferenceLayoutTypeKindStruct:
		for _, field := range t.ReferenceLayoutFields {
			check.valueCheck(address+field.ReferenceLayoutFieldOffset, field.ReferenceLayoutFieldType)
		}
	}
}

// referenceCheck checks the pointer, slice or str at slot and what it
// leads to. Nil is 0, and a slot read before is not read again.
func (check *serializeHeapCheck) referenceCheck(slot valuetypes.CxMemoryAddress, t *gc.ReferenceLayout) {
	if !check.fits(slot, valuetypes.PointerSizeBytes) {
		check.fail(slot)
		return
	}
	if check.visited[slot] {
		return
	}
	check.visited[slot] = true
	pointer := valuetypes.PtrRead(check.memory, slot)
	if pointer == 0 {
		return
	}
	if t.ReferenceLayoutTypeKind == gc.ReferenceLayoutTypeKindPointer {
		if !check.fits(pointer, valuetypes.ObjectHeaderSizeBytes) {
			check.fail(slot)
			return
		}
		check.valueCheck(pointer+valuetypes.ObjectHeaderSizeBytes, t.ReferenceLayoutElement)
		return
	}
	if !check.fits(pointer, valuetypes.ObjectHeaderSizeBytes) {
		check.fail(slot)
		return
	}
	objectSizeBytes := valuetypes.ObjectSizeRead(check.memory, pointer)
	if objectSizeBytes < valuetypes.ObjectHeaderSizeBytes || !check.fits(pointer, objectSizeBytes) {
		check.fail(slot)
		return
	}
	if t.ReferenceLayoutTypeKind == gc.ReferenceLayoutTypeKindText {
		return
	}
	// A slice object is its header, the capacity and length, and the
	// elements, see SliceResizeEx.
	elements := pointer + valuetypes.ObjectHeaderSizeBytes + opcodetable.SliceHeaderSizeBytes
	if elements > pointer+objectSizeBytes {
		check.fail(slot)
		return
	}
	capacityCount := valuetypes.PtrRead(check.memory, pointer+valuetypes.ObjectHeaderSizeBytes)
	elementCount := valuetypes.PtrRead(check.memory, pointer+valuetypes.ObjectHeaderSizeBytes+valuetypes.PointerSizeBytes)
	if elementCount > capacityCount || uint64(capacityCount)*uint64(t.ReferenceLayoutElementSizeBytes) > uint64(pointer+objectSizeBytes-elements) {
		check.fail(slot)
		return
	}
	if t.ReferenceLayoutElement == nil {
		return
	}
	for i := valuetypes.CxMemoryAddress(0); i < elementCount; i++ {
		check.valueCheck(elements+i*t.ReferenceLayoutElementSizeBytes, t.ReferenceLayoutElement)
	}
}
