package ast

// The heap collector of the old loop sees a root table and the heap, and nothing else of
// the program. See docs/GarbageCollector.md.

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// The mark byte of an object header. gcMarkPending is an object the mark
// queued when CollectionScratchMemoryWork was full, found again by a scan of the heap.
const (
	gcMarkLive    = 1
	gcMarkPending = 2
)

// GarbageCollectorCollect collects the heap of memory that starts at
// heapStartsAt and is used up to heapStartsAt+heapPointer. It marks every
// object reachable from roots, walking each root by its ReferenceLayout and
// recording each reference it reads, then gives each live object its new
// address, moves the recorded references to the new addresses and slides
// the objects down. It returns the new heap pointer. state is prepared by
// CollectionScratchMemoryAllocateFon for the heap and memory.
func GarbageCollectorCollect(memory []byte, heapStartsAt valuetypes.CxMemoryAddress, heapPointer valuetypes.CxMemoryAddress, roots *CollectionRootTable, state *CollectionScratchMemory) valuetypes.CxMemoryAddress {
	collection := gcCollection{memory: memory, heapStartsAt: heapStartsAt, heapPointer: heapPointer, state: state}
	state.CollectionScratchMemoryCollecting = true
	collection.gcObjectStartsBuild()
	state.CollectionScratchMemoryWork = state.CollectionScratchMemoryWork[:0]
	state.CollectionScratchMemoryViews = state.CollectionScratchMemoryViews[:0]
	state.CollectionScratchMemoryWorkOverflow = false
	state.CollectionScratchMemorySlotHigh = 0

	for _, root := range roots.CollectionRootTableGlobals {
		collection.gcMarkValue(root.CollectionRootOffset, root.CollectionRootType)
	}
	for _, frame := range roots.CollectionRootTableFrames {
		for _, root := range frame.CollectionRootFrameRoots {
			if address, found := collection.gcFrameAddress(roots, frame.CollectionRootFramePointer, root.CollectionRootOffset); found {
				collection.gcMarkValue(address+root.CollectionRootInner, root.CollectionRootType)
			}
		}
	}
	collection.gcMarkDrain()

	forward := opcodetable.NullHeapAddressOffset
	end := heapStartsAt + heapPointer
	for heapObjectAddress := heapStartsAt + opcodetable.NullHeapAddressOffset; heapObjectAddress < end; {
		objectSizeBytes := valuetypes.ObjectSizeRead(memory, heapObjectAddress)
		if objectSizeBytes == 0 {
			break
		}
		if memory[heapObjectAddress] == gcMarkLive {
			valuetypes.ObjectForwardingAddressWrite(memory, heapObjectAddress, heapStartsAt+forward)
			forward += objectSizeBytes
		}
		heapObjectAddress += objectSizeBytes
	}

	collection.gcSlotsUpdate()

	for heapObjectAddress := heapStartsAt + opcodetable.NullHeapAddressOffset; heapObjectAddress < end; {
		objectSizeBytes := valuetypes.ObjectSizeRead(memory, heapObjectAddress)
		if objectSizeBytes == 0 {
			break
		}
		if memory[heapObjectAddress] == gcMarkLive {
			memory[heapObjectAddress] = 0
			to := valuetypes.ObjectForwardingAddressRead(memory, heapObjectAddress)
			copy(memory[to:to+objectSizeBytes], memory[heapObjectAddress:heapObjectAddress+objectSizeBytes])
		}
		heapObjectAddress += objectSizeBytes
	}
	clear(state.CollectionScratchMemoryStarts[:heapPointer/64+1])
	state.CollectionScratchMemoryCollecting = false
	return forward
}
