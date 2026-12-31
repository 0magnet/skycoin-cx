package vm

import (
	"math"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// randomNumberGenerate runs a rand opcode, i8.rand to f64.rand, from the bits of
// the host. The signed ones take a range at A and B, and an empty one gives 0.
// It writes at C the number the operator of the old loop writes.
func (machine *CxIrVirtualMachine) randomNumberGenerate(reference *cxabi.CxAbiCxIrRunHostReference, in *ir.CxIrInstruction) CxIrRunStopCode {
	memory := machine.CxIrVirtualMachineMemory
	framePointer := machine.CxIrVirtualMachineFramePointer
	a := in.CxIrInstructionA + framePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameA)
	b := in.CxIrInstructionB + framePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameB>>1)
	c := in.CxIrInstructionC + framePointer&-uint32(in.CxIrInstructionMode&ir.CxIrInstructionModeFrameC>>2)
	typeCode := valuetypes.CxTypeCode(in.CxIrInstructionM)

	// A number is in [minimum, minimum+count), or all 64 bits when count is 0.
	var minimum, maximum int64
	var count uint64
	switch typeCode {
	case valuetypes.CxTypeCodeI8:
		minimum, maximum = int64(rI8(memory, a)), int64(rI8(memory, b))
	case valuetypes.CxTypeCodeI16:
		minimum, maximum = int64(rI16(memory, a)), int64(rI16(memory, b))
	case valuetypes.CxTypeCodeI32:
		minimum, maximum = int64(rI32(memory, a)), int64(rI32(memory, b))
	case valuetypes.CxTypeCodeI64:
		minimum, maximum = rI64(memory, a), rI64(memory, b)
	case valuetypes.CxTypeCodeUi8:
		count = math.MaxUint8
	case valuetypes.CxTypeCodeUi16:
		count = math.MaxUint16
	}
	var randomBits uint64
	ranged := typeCode == valuetypes.CxTypeCodeI8 || typeCode == valuetypes.CxTypeCodeI16 || typeCode == valuetypes.CxTypeCodeI32 || typeCode == valuetypes.CxTypeCodeI64
	if ranged {
		count = uint64(maximum - minimum)
	}
	if !ranged || maximum > minimum {
		for accepted := false; !accepted; {
			command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, 0)
			if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, memory) {
				return machine.slowStop(CxIrRunStopCodeCxAbiHostCommandOutputFileDifference)
			}
			randomBits, accepted = uint64(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructRandomNumberGenerateI64OutputRandomNumberI64Offset)), true
			if count != 0 {
				randomBits, accepted = cxabi.CxAbiRandomNumberReduceFof(randomBits, count)
			}
		}
		randomBits += uint64(minimum)
	}
	switch typeCode {
	case valuetypes.CxTypeCodeI8, valuetypes.CxTypeCodeUi8:
		wI8(memory, c, int8(randomBits))
	case valuetypes.CxTypeCodeI16, valuetypes.CxTypeCodeUi16:
		wUI16(memory, c, uint16(randomBits))
	case valuetypes.CxTypeCodeI32:
		wUI32(memory, c, uint32(randomBits))
	case valuetypes.CxTypeCodeUi32:
		wUI32(memory, c, uint32(randomBits>>32))
	case valuetypes.CxTypeCodeF32:
		wF32(memory, c, float32(randomBits>>40)/(1<<24))
	case valuetypes.CxTypeCodeF64:
		wF64(memory, c, float64(randomBits>>11)/(1<<53))
	default:
		wUI64(memory, c, randomBits)
	}
	return stopSlow
}
