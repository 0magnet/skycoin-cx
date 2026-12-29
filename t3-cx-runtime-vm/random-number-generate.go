package vm

import (
	"math"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// randomNumberGenerate runs a rand opcode, i8.rand to f64.rand, from the bits of
// the host. The signed ones take a range at A and B, and an empty one gives 0.
// It writes at C the number the operator of the old loop writes.
func (machine *Machine) randomNumberGenerate(reference *cxabi.CxAbiProgramRunHostReference, in *ir.Instr) Stop {
	memory := machine.MachineMemory
	framePointer := machine.MachineFramePointer
	a := in.InstrA + framePointer&-uint32(in.InstrMode&ir.InstrModeFrameA)
	b := in.InstrB + framePointer&-uint32(in.InstrMode&ir.InstrModeFrameB>>1)
	c := in.InstrC + framePointer&-uint32(in.InstrMode&ir.InstrModeFrameC>>2)
	typeCode := valuetypes.Code(in.InstrM)

	// A number is in [minimum, minimum+count), or all 64 bits when count is 0.
	var minimum, maximum int64
	var count uint64
	switch typeCode {
	case valuetypes.I8:
		minimum, maximum = int64(rI8(memory, a)), int64(rI8(memory, b))
	case valuetypes.I16:
		minimum, maximum = int64(rI16(memory, a)), int64(rI16(memory, b))
	case valuetypes.I32:
		minimum, maximum = int64(rI32(memory, a)), int64(rI32(memory, b))
	case valuetypes.I64:
		minimum, maximum = rI64(memory, a), rI64(memory, b)
	case valuetypes.UI8:
		count = math.MaxUint8
	case valuetypes.UI16:
		count = math.MaxUint16
	}
	var randomBits uint64
	ranged := typeCode == valuetypes.I8 || typeCode == valuetypes.I16 || typeCode == valuetypes.I32 || typeCode == valuetypes.I64
	if ranged {
		count = uint64(maximum - minimum)
	}
	if !ranged || maximum > minimum {
		for accepted := false; !accepted; {
			command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, 0)
			if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, memory) {
				return machine.slowStop(StopCxAbiHostCommandOutputFileDifference)
			}
			randomBits, accepted = uint64(command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructRandomNumberGenerateI64OutputRandomNumberI64Offset)), true
			if count != 0 {
				randomBits, accepted = cxabi.CxAbiRandomNumberReduceFof(randomBits, count)
			}
		}
		randomBits += uint64(minimum)
	}
	switch typeCode {
	case valuetypes.I8, valuetypes.UI8:
		wI8(memory, c, int8(randomBits))
	case valuetypes.I16, valuetypes.UI16:
		wUI16(memory, c, uint16(randomBits))
	case valuetypes.I32:
		wUI32(memory, c, uint32(randomBits))
	case valuetypes.UI32:
		wUI32(memory, c, uint32(randomBits>>32))
	case valuetypes.F32:
		wF32(memory, c, float32(randomBits>>40)/(1<<24))
	case valuetypes.F64:
		wF64(memory, c, float64(randomBits>>11)/(1<<53))
	default:
		wUI64(memory, c, randomBits)
	}
	return stopSlow
}
