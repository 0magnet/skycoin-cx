package vm

import runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"

// stopRunStateCodes is what a run does after each Stop. CxIrRunStopCodeReturn ends the
// run only when main returned. Read only.
var stopRunStateCodes = [CxIrRunStopCodeCount]runstate.CxRunStateCode{
	CxIrRunStopCodeReturn:                               runstate.CxRunStateCodeEndedReturn,
	CxIrRunStopCodeOutputFull:                           runstate.CxRunStateCodeOutputRoomWait,
	CxIrRunStopCodeTestFailed:                           runstate.CxRunStateCodeTestFailureReport,
	CxIrRunStopCodeDivideByZero:                         runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeStackOverflow:                        runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeOpcodeInvalid:                        runstate.CxRunStateCodeEndedOpcodeRefused,
	CxIrRunStopCodeIndexNegative:                        runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeIndexOutOfRange:                      runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeAddressInvalid:                       runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeOutputFlush:                          runstate.CxRunStateCodeOutputWrittenWait,
	CxIrRunStopCodeCipherHashStateInvalid:               runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeCipherHashStateTableFull:             runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeNetCommandOutputFileDifference:       runstate.CxRunStateCodeEndedReplayDifference,
	CxIrRunStopCodeHeapExhausted:                        runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeStrParseInvalid:                      runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeExit:                                 runstate.CxRunStateCodeEndedExit,
	CxIrRunStopCodeStopRequest:                          runstate.CxRunStateCodeEndedStopRequest,
	CxIrRunStopCodeOldLoopOperatorFault:                 runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeFunctionValueNil:                     runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeCxAbiHostCommandOutputFileDifference: runstate.CxRunStateCodeEndedReplayDifference,
	CxIrRunStopCodeTimeWait:                             runstate.CxRunStateCodeTimeWait,
	CxIrRunStopCodeLlmDecodeWait:                        runstate.CxRunStateCodeDecodeAnswerWait,
	CxIrRunStopCodeLlmDecodeContextTooLong:              runstate.CxRunStateCodeEndedFault,
	CxIrRunStopCodeLlmDecodeRequestInvalid:              runstate.CxRunStateCodeEndedFault,
}

// runStateCodeStopSet sets what the run does after stop. The run of an image
// of sys/cxir leaves the state to the program that runs it.
func (machine *CxIrVirtualMachine) runStateCodeStopSet(stop CxIrRunStopCode) {
	if machine.cxIrVirtualMachineRunStateParent {
		return
	}
	code := stopRunStateCodes[stop]
	if stop == CxIrRunStopCodeReturn && machine.cxIrVirtualMachineEntry != machine.CxIrVirtualMachineImage.CxIrImageEntryMain {
		code = runstate.CxRunStateCodeInstructionsExecute
	}
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(code)
}

// hostAbiOpcodeShownRun is hostAbiOpcodeRun for a run whose state is read.
func (machine *CxIrVirtualMachine) hostAbiOpcodeShownRun() CxIrRunStopCode {
	previous := machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(runstate.CxRunStateCodeHostCommandExecute)
	stop := machine.hostAbiOpcodeRun()
	machine.CxIrVirtualMachineRunState.CxRunStateCodeSet(previous)
	return stop
}
