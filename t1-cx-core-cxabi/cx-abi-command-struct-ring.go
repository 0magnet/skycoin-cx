package cxabi

import "encoding/binary"

// CxAbiCommandStructRingSizeBytes is the size of the ring of a program. A command with its bytes
// must fit in it.
const CxAbiCommandStructRingSizeBytes = 16 << 10

// CxAbiCommandStructRing holds the command structs of a program at multiples of 8. The positions
// only grow, and a position modulo the size is an offset.
type CxAbiCommandStructRing struct {
	cxAbiCommandStructRingMemory    []byte
	cxAbiCommandStructRingWritten   uint64
	cxAbiCommandStructRingExecuted  uint64
	cxAbiCommandStructRingReclaimed uint64
}

// CxAbiCommandStructRingMakeFof returns an empty ring of sizeBytes, a multiple of 8.
func CxAbiCommandStructRingMakeFof(sizeBytes int) CxAbiCommandStructRing {
	return CxAbiCommandStructRing{cxAbiCommandStructRingMemory: make([]byte, sizeBytes)}
}

// CxAbiCommandStructRingBytesReserveFon clears room for a command of lengthBytes, writes its header and
// returns it. False means that the ring has no room.
func (ring *CxAbiCommandStructRing) CxAbiCommandStructRingBytesReserveFon(commandType CxAbiCommandStructTypeCode, lengthBytes int) (CxAbiCommandStructBytes, bool) {
	sizeBytes := uint64(len(ring.cxAbiCommandStructRingMemory))
	needed := uint64(lengthBytes+cxAbiCommandStructAlignmentMinusOne) &^ cxAbiCommandStructAlignmentMinusOne
	offset := ring.cxAbiCommandStructRingWritten % sizeBytes
	filler := uint64(0)
	if offset+needed > sizeBytes {
		filler = sizeBytes - offset
	}
	if filler > 0 && ring.cxAbiCommandStructRingReclaimed == ring.cxAbiCommandStructRingWritten {
		// An empty ring starts again at offset 0, so its full size is free.
		ring.cxAbiCommandStructRingWritten += filler
		ring.cxAbiCommandStructRingExecuted, ring.cxAbiCommandStructRingReclaimed = ring.cxAbiCommandStructRingWritten, ring.cxAbiCommandStructRingWritten
		offset, filler = 0, 0
	}
	if needed > sizeBytes || ring.cxAbiCommandStructRingWritten-ring.cxAbiCommandStructRingReclaimed+filler+needed > sizeBytes {
		return nil, false
	}
	if filler > 0 {
		// A command never crosses the end. A filler has type 0.
		ring.cxAbiCommandStructRingHeaderWrite(offset, 0, filler)
		ring.cxAbiCommandStructRingWritten += filler
		offset = 0
	}
	command := CxAbiCommandStructBytes(ring.cxAbiCommandStructRingMemory[offset : offset+needed : offset+needed])
	clear(command)
	ring.cxAbiCommandStructRingHeaderWrite(offset, commandType, needed)
	ring.cxAbiCommandStructRingWritten += needed
	return command, true
}

func (ring *CxAbiCommandStructRing) cxAbiCommandStructRingHeaderWrite(offset uint64, commandType CxAbiCommandStructTypeCode, lengthBytes uint64) {
	binary.LittleEndian.PutUint32(ring.cxAbiCommandStructRingMemory[offset+CxAbiCommandStructHeaderCommandStructByteCountOffset:], uint32(lengthBytes))
	binary.LittleEndian.PutUint16(ring.cxAbiCommandStructRingMemory[offset+CxAbiCommandStructHeaderTypeCodeOffset:], uint16(commandType))
	binary.LittleEndian.PutUint16(ring.cxAbiCommandStructRingMemory[offset+CxAbiCommandStructHeaderCommandReservedZeroBitsOffset:], 0)
}

// CxAbiCommandStructRingOldestTakeFon returns the oldest command that has not run and marks it as run,
// false when there is none.
func (ring *CxAbiCommandStructRing) CxAbiCommandStructRingOldestTakeFon() (CxAbiCommandStructBytes, bool) {
	for ring.cxAbiCommandStructRingExecuted < ring.cxAbiCommandStructRingWritten {
		offset := ring.cxAbiCommandStructRingExecuted % uint64(len(ring.cxAbiCommandStructRingMemory))
		lengthBytes := uint64(binary.LittleEndian.Uint32(ring.cxAbiCommandStructRingMemory[offset+CxAbiCommandStructHeaderCommandStructByteCountOffset:]))
		ring.cxAbiCommandStructRingExecuted += lengthBytes
		command := CxAbiCommandStructBytes(ring.cxAbiCommandStructRingMemory[offset : offset+lengthBytes : offset+lengthBytes])
		if binary.LittleEndian.Uint16(command[CxAbiCommandStructHeaderTypeCodeOffset:]) != 0 {
			return command, true
		}
	}
	return nil, false
}

// CxAbiCommandStructRingBytesReleaseFon frees every command that has run, once the program has read the
// outputs.
func (ring *CxAbiCommandStructRing) CxAbiCommandStructRingBytesReleaseFon() {
	ring.cxAbiCommandStructRingReclaimed = ring.cxAbiCommandStructRingExecuted
}
