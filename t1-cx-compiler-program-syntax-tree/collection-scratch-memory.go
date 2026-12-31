package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// CollectionScratchMemory is the scratch memory of the collection. CollectionScratchMemoryAllocateFon
// allocates it once for the heap cap, so a collection allocates nothing.
type CollectionScratchMemory struct {
	// CollectionScratchMemoryStarts has a bit for each byte of the heap, set where an
	// object starts.
	CollectionScratchMemoryStarts []uint64
	// CollectionScratchMemorySlots has a bit for each byte of memory, set where the mark
	// read a reference. Its set bits are the references to update, in
	// address order.
	CollectionScratchMemorySlots []uint64
	// CollectionScratchMemorySlotWords has a bit for each word of CollectionScratchMemorySlots that holds a
	// set bit, and CollectionScratchMemorySlotHigh is the highest such word.
	CollectionScratchMemorySlotWords []uint64
	CollectionScratchMemorySlotHigh  int
	// CollectionScratchMemoryWork holds heap objects to walk with the type that the
	// forwarding address field of their header names while the mark runs.
	CollectionScratchMemoryWork []valuetypes.CxMemoryAddress
	// CollectionScratchMemoryWorkOverflow is set when an object did not fit CollectionScratchMemoryWork
	// and was left gcMarkPending.
	CollectionScratchMemoryWorkOverflow bool
	// CollectionScratchMemoryCollecting is set while a collection runs. A collection that did
	// not finish leaves the bitmaps dirty, so the scratch is not reused.
	CollectionScratchMemoryCollecting bool
	// CollectionScratchMemoryViews holds the pointers into an object, and those to an object
	// already queued with another type, that the mark has yet to follow.
	CollectionScratchMemoryViews []PointerToFollow
	// CollectionScratchMemoryTypes are the pointer and slice GCTypes, by ReferenceLayoutIndex-1.
	CollectionScratchMemoryTypes []*ReferenceLayout
}

// CollectionScratchMemoryWorkCountComputeFof is the entries of CollectionScratchMemoryWork for a heap cap. A full
// CollectionScratchMemoryWork leaves objects for a scan of the heap.
func CollectionScratchMemoryWorkCountComputeFof(heapCap valuetypes.CxMemoryAddress) int {
	return max(256, int(heapCap/1024))
}

// CollectionScratchMemoryViewCountComputeFof is the entries of CollectionScratchMemoryViews for a memory size. More
// pointers into objects pending at once grow it, the one Go allocation a
// collection can make (D97).
func CollectionScratchMemoryViewCountComputeFof(memorySizeBytes valuetypes.CxMemoryAddress) int {
	return max(256, int(memorySizeBytes/512))
}

// CollectionScratchMemoryAllocateFon allocates the scratch of state for a heap of at most
// heapCap bytes in a memory of at most memorySizeBytes bytes. It allocates
// nothing when state already fits them.
func CollectionScratchMemoryAllocateFon(state *CollectionScratchMemory, heapCap valuetypes.CxMemoryAddress, memorySizeBytes valuetypes.CxMemoryAddress) {
	if words := int(heapCap/64) + 1; len(state.CollectionScratchMemoryStarts) < words {
		state.CollectionScratchMemoryStarts = make([]uint64, words)
	}
	if words := int(memorySizeBytes/64) + 1; len(state.CollectionScratchMemorySlots) < words {
		state.CollectionScratchMemorySlots = make([]uint64, words)
		state.CollectionScratchMemorySlotWords = make([]uint64, words/64+1)
	}
	if workCount := CollectionScratchMemoryWorkCountComputeFof(heapCap); cap(state.CollectionScratchMemoryWork) < workCount {
		state.CollectionScratchMemoryWork = make([]valuetypes.CxMemoryAddress, 0, workCount)
	}
	if viewCount := CollectionScratchMemoryViewCountComputeFof(memorySizeBytes); cap(state.CollectionScratchMemoryViews) < viewCount {
		state.CollectionScratchMemoryViews = make([]PointerToFollow, 0, viewCount)
	}
}

// CollectionScratchMemoryTypeAddFon gives the pointer or slice type t its ReferenceLayoutIndex.
func CollectionScratchMemoryTypeAddFon(state *CollectionScratchMemory, t *ReferenceLayout) {
	state.CollectionScratchMemoryTypes = append(state.CollectionScratchMemoryTypes, t)
	t.ReferenceLayoutIndex = valuetypes.IntToPtrCast(len(state.CollectionScratchMemoryTypes))
}
