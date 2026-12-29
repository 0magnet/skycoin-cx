package vm

// CxIrRunStopCode says why a run returned.
type CxIrRunStopCode uint32

const (
	// CxIrRunStopCodeReturn is the entry function returning.
	CxIrRunStopCodeReturn CxIrRunStopCode = iota
	// CxIrRunStopCodeOutputFull asks the caller to drain CxIrVirtualMachineOutput, then Resume.
	CxIrRunStopCodeOutputFull
	// CxIrRunStopCodeTestFailed is a failed test. CxIrVirtualMachineTestFailures counts it and
	// TestDescriptionBytes returns its description. The caller prints it, then Resume.
	CxIrRunStopCodeTestFailed
	// CxIrRunStopCodeDivideByZero is an integer division or modulo by zero.
	CxIrRunStopCodeDivideByZero
	// CxIrRunStopCodeStackOverflow is a frame that does not fit in the stack, or a
	// call nested deeper than ir.CxIrImageCallDepthMax.
	CxIrRunStopCodeStackOverflow
	// CxIrRunStopCodeOpcodeInvalid is an opcode the machine does not run.
	CxIrRunStopCodeOpcodeInvalid
	// CxIrRunStopCodeIndexNegative is an array index below 0, which the old loop
	// rejects in types.I32ToPtrCast.
	CxIrRunStopCodeIndexNegative
	// CxIrRunStopCodeAddressInvalid is a computed address or a str outside the stack,
	// the data segment and the heap.
	CxIrRunStopCodeAddressInvalid
	// CxIrRunStopCodeOutputFlush asks the caller to write CxIrVirtualMachineOutput and wait until
	// it is written, the flush of the program, then Resume (decision D142).
	CxIrRunStopCodeOutputFlush
	// CxIrRunStopCodeIndexOutOfRange is an array index at or past the length of the
	// array, the error the old loop gives for a slice index.
	CxIrRunStopCodeIndexOutOfRange
	// CxIrRunStopCodeCipherHashStateInvalid is a cipher hash state handle that names
	// no taken state.
	CxIrRunStopCodeCipherHashStateInvalid
	// CxIrRunStopCodeCipherHashStateTableFull is a new cipher hash state when every
	// state is taken.
	CxIrRunStopCodeCipherHashStateTableFull
	// CxIrRunStopCodeNetCommandOutputFileDifference is a net update the replay record does not
	// hold, or one that names a socket the program did not open.
	CxIrRunStopCodeNetCommandOutputFileDifference
	// CxIrRunStopCodeHeapExhausted is an allocation past the heap cap, the out of memory
	// error of the old loop. CxIrVirtualMachineHeapRequest holds the bytes it asked for.
	CxIrRunStopCodeHeapExhausted
	// CxIrRunStopCodeStrParseInvalid is a str that string.DecimalStringToI32ConvertFof,
	// string.DecimalStringToI64ConvertFof or string.NumberStringToF64ConvertFof cannot parse, the
	// runtime error the old loop raises with the code CXRuntimeError.
	CxIrRunStopCodeStrParseInvalid
	// CxIrRunStopCodeExit is os.CxIrRunExitFon. CxIrVirtualMachineExitCode holds its code, which the host
	// exits with once the output is written.
	CxIrRunStopCodeExit
	// CxIrRunStopCodeStopRequest is a run its host stopped through CxIrVirtualMachineStopRequested,
	// seen at a backward jump. It prints nothing.
	CxIrRunStopCodeStopRequest
	// CxIrRunStopCodeOldLoopOperatorFault is a runtime error an operator raised on the
	// old loop through OpcodeOldLoopOperatorRun. The program holds its record.
	CxIrRunStopCodeOldLoopOperatorFault
	// CxIrRunStopCodeFunctionValueNil is f(x) for a function value f that names no
	// function, as one never assigned (skycoin-cx#895).
	CxIrRunStopCodeFunctionValueNil
	// StopHostAbiEnded is a command after which the host of the host ABI ended
	// the program, as a replay does when the program differs from the record.
	CxIrRunStopCodeCxAbiHostCommandOutputFileDifference
	// CxIrRunStopCodeTimeWait is a wait for a time on the clock. MachineHostAbi has the rest
	// of it. Resume waits for that rest, so a caller may also wait itself first.
	CxIrRunStopCodeTimeWait
	// CxIrRunStopCodeLlmDecodeWait is a llm-decode_read-decoded-tokens whose answer is not there. Resume waits
	// for it and runs the command, so nothing of the program shows the wait.
	CxIrRunStopCodeLlmDecodeWait
	// CxIrRunStopCodeLlmDecodeContextTooLong and CxIrRunStopCodeLlmDecodeRequestInvalid are the errors of a
	// decode that end the run, cxabi.LlmDecodeRunEnded.
	CxIrRunStopCodeLlmDecodeContextTooLong
	CxIrRunStopCodeLlmDecodeRequestInvalid
	// CxIrRunStopCodeCount is one past the last Stop.
	CxIrRunStopCodeCount
)
