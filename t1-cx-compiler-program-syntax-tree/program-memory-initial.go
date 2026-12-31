package ast

import (
	"bytes"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// ProgramMemoryInitial is the memory a run of a program begins with, the data
// segment of a compiled program. ProgramMemoryInitialBytes are its bytes from
// address ProgramMemoryInitialStart on, and every other byte is 0.
type ProgramMemoryInitial struct {
	ProgramMemoryInitialSizeBytes valuetypes.CxMemoryAddress
	ProgramMemoryInitialStart     valuetypes.CxMemoryAddress
	ProgramMemoryInitialBytes     []byte
}

// ProgramMemoryBytesWriteFon writes written at address into the memory of the run
// of prgrm, or into its initial memory when it has not run.
func (prgrm *CXProgram) ProgramMemoryBytesWriteFon(address valuetypes.CxMemoryAddress, written []byte) {
	end := address + valuetypes.IntToPtrCast(len(written))
	if prgrm.Memory != nil {
		if missing := int(end) - len(prgrm.Memory); missing > 0 {
			prgrm.Memory = append(prgrm.Memory, make([]byte, missing)...)
		}
		copy(prgrm.Memory[address:end], written)
		return
	}
	initial := &prgrm.ProgramMemoryInitial
	initial.ProgramMemoryInitialSizeBytes = max(initial.ProgramMemoryInitialSizeBytes, end)
	if address >= initial.ProgramMemoryInitialStart+valuetypes.IntToPtrCast(len(initial.ProgramMemoryInitialBytes)) {
		// A large array without a start value is all 0 and takes no memory here.
		if written = bytes.TrimRight(written, "\x00"); len(written) == 0 {
			return
		}
	}
	if len(initial.ProgramMemoryInitialBytes) == 0 {
		initial.ProgramMemoryInitialStart = address
	}
	if address < initial.ProgramMemoryInitialStart {
		before := make([]byte, initial.ProgramMemoryInitialStart-address, int(initial.ProgramMemoryInitialStart-address)+len(initial.ProgramMemoryInitialBytes))
		initial.ProgramMemoryInitialStart, initial.ProgramMemoryInitialBytes = address, append(before, initial.ProgramMemoryInitialBytes...)
	}
	first := int(address - initial.ProgramMemoryInitialStart)
	if missing := first + len(written) - len(initial.ProgramMemoryInitialBytes); missing > 0 {
		initial.ProgramMemoryInitialBytes = append(initial.ProgramMemoryInitialBytes, make([]byte, missing)...)
	}
	copy(initial.ProgramMemoryInitialBytes[first:], written)
}

// ProgramMemoryBytesMakeFof returns a copy of the sizeBytes bytes at address
// of the memory of the run of prgrm, or of its initial memory when it has not run.
func (prgrm *CXProgram) ProgramMemoryBytesMakeFof(address valuetypes.CxMemoryAddress, sizeBytes valuetypes.CxMemoryAddress) []byte {
	copied := make([]byte, sizeBytes)
	if prgrm.Memory != nil {
		copy(copied, prgrm.Memory[address:address+sizeBytes])
		return copied
	}
	initial := &prgrm.ProgramMemoryInitial
	start, end := initial.ProgramMemoryInitialStart, initial.ProgramMemoryInitialStart+valuetypes.IntToPtrCast(len(initial.ProgramMemoryInitialBytes))
	first, last := max(address, start), min(address+sizeBytes, end)
	if first < last {
		copy(copied[first-address:], initial.ProgramMemoryInitialBytes[first-start:last-start])
	}
	return copied
}

// programMemoryStartFon gives a run its first memory with room for
// memoryCapacityBytes bytes. A reserved memory holds old bytes.
func programMemoryStartFon(prgrm *CXProgram, memoryCapacityBytes valuetypes.CxMemoryAddress) {
	initial := &prgrm.ProgramMemoryInitial
	if memory := memoryReserveTake(prgrm, memoryCapacityBytes); memory != nil {
		prgrm.Memory = memory[:initial.ProgramMemoryInitialSizeBytes]
		clear(prgrm.Memory)
	} else {
		prgrm.Memory = make([]byte, initial.ProgramMemoryInitialSizeBytes, memoryCapacityBytes)
	}
	copy(prgrm.Memory[initial.ProgramMemoryInitialStart:], initial.ProgramMemoryInitialBytes)
}
