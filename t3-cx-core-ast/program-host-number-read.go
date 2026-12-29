package ast

import cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"

// ProgramHostNumberRead runs a host ABI command without inputs and returns its
// one output, for the old clock and rand opcodes. It raises a runtime error
// and returns 0 when the run has no host or the host ended the program.
func (prgrm *CXProgram) ProgramHostNumberRead(commandType cxabi.CxAbiCommandStructTypeCode) int64 {
	reference := prgrm.ProgramCxAbiCxIrRunHostReference
	if reference == nil {
		RuntimeFaultRaise(prgrm, RuntimeHostMissing{})
		return 0
	}
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, 0)
	if !taken || !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, prgrm.Memory) {
		RuntimeFaultRaise(prgrm, cxabi.CxAbiHostCommandOutputFileDifferenceError{})
		return 0
	}
	output := command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructHeaderSizeBytes)
	reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	return output
}
