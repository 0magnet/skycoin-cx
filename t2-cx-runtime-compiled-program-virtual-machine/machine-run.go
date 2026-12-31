// Package vm runs an ir.CxIrImage, step 5 of skycoin/skycoin-cx#408. A CxIrVirtualMachine
// owns the memory, a fixed frame array and an output buffer, all sized
// before the run. A run allocates nothing and uses no string or fmt, and
// an interface only for the host commands of the file opcodes. It stops
// with a Stop code and a pc, and the caller prints errors from the image's
// line and name tables.
package vm

import (
	"strconv"
	"unsafe"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cipherstate "github.com/skycoin/skycoin-cx/t0-cx-runtime-cipher-hash-states-in-use"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// stopSlow hands an instruction from the loop to the slow path. It never
// leaves the package.
const stopSlow = CxIrRunStopCodeCount

// stopHostAbi hands a command or a clock opcode from the loop to hostAbiOpcodeRun,
// past the slow path. It never leaves the package.
const stopHostAbi = CxIrRunStopCodeCount + 1

// CxIrRunStopExitCodes is the process exit code of each Stop, the code the old loop
// exits with for the same failure. Read only.
var CxIrRunStopExitCodes = [CxIrRunStopCodeCount]int32{
	CxIrRunStopCodeReturn:                               valuetypes.CXSuccess,
	CxIrRunStopCodeOutputFull:                           valuetypes.CXSuccess,
	CxIrRunStopCodeTestFailed:                           valuetypes.CXSuccess,
	CxIrRunStopCodeDivideByZero:                         valuetypes.CXRuntimeError,
	CxIrRunStopCodeStackOverflow:                        valuetypes.CXRuntimeStackOverflowError,
	CxIrRunStopCodeOpcodeInvalid:                        valuetypes.CXRuntimeNotImplemented,
	CxIrRunStopCodeIndexNegative:                        valuetypes.CXRuntimeInvalidCast,
	CxIrRunStopCodeIndexOutOfRange:                      valuetypes.CXRuntimeSliceIndexOutOfRange,
	CxIrRunStopCodeAddressInvalid:                       valuetypes.CXRuntimeError,
	CxIrRunStopCodeOutputFlush:                          valuetypes.CXSuccess,
	CxIrRunStopCodeCipherHashStateInvalid:               valuetypes.CXRuntimeError,
	CxIrRunStopCodeCipherHashStateTableFull:             valuetypes.CXRuntimeError,
	CxIrRunStopCodeNetCommandOutputFileDifference:       valuetypes.CXRuntimeError,
	CxIrRunStopCodeHeapExhausted:                        valuetypes.CXRuntimeHeapExhaustedError,
	CxIrRunStopCodeStrParseInvalid:                      valuetypes.CXRuntimeError,
	CxIrRunStopCodeExit:                                 valuetypes.CXSuccess,
	CxIrRunStopCodeStopRequest:                          valuetypes.CXRuntimeStopped,
	CxIrRunStopCodeOldLoopOperatorFault:                 valuetypes.CXRuntimeError,
	CxIrRunStopCodeFunctionValueNil:                     valuetypes.CXRuntimeError,
	CxIrRunStopCodeCxAbiHostCommandOutputFileDifference: valuetypes.CXRuntimeError,
	CxIrRunStopCodeTimeWait:                             valuetypes.CXSuccess,
	CxIrRunStopCodeLlmDecodeWait:                        valuetypes.CXSuccess,
	CxIrRunStopCodeLlmDecodeContextTooLong:              valuetypes.CXRuntimeError,
	CxIrRunStopCodeLlmDecodeRequestInvalid:              valuetypes.CXRuntimeError,
}

// CxIrRunStopDescriptions is what vm prints after the error string for each error
// stop, the value the panic of the old loop carried. Read only.
var CxIrRunStopDescriptions = [CxIrRunStopCodeCount]CxIrRunStopDescriptionText{
	CxIrRunStopCodeDivideByZero:                   "runtime error: integer divide by zero",
	CxIrRunStopCodeStackOverflow:                  opcodetable.StackOverflowError,
	CxIrRunStopCodeOpcodeInvalid:                  "invalid image opcode",
	CxIrRunStopCodeIndexNegative:                  CxIrRunStopDescriptionText(strconv.Itoa(valuetypes.CXRuntimeInvalidCast)),
	CxIrRunStopCodeIndexOutOfRange:                CxIrRunStopDescriptionText(strconv.Itoa(valuetypes.CXRuntimeSliceIndexOutOfRange)),
	CxIrRunStopCodeAddressInvalid:                 "address outside the stack and data segment",
	CxIrRunStopCodeCipherHashStateInvalid:         CxIrRunStopDescriptionText(cipherstate.HashStateInvalid{}.Error()),
	CxIrRunStopCodeCipherHashStateTableFull:       CxIrRunStopDescriptionText(cipherstate.HashStateTableFull{}.Error()),
	CxIrRunStopCodeNetCommandOutputFileDifference: "the net replay record has no such update, or one of its entries names a socket the program did not open",
	CxIrRunStopCodeHeapExhausted:                  "out of memory",
	CxIrRunStopCodeStrParseInvalid:                CxIrRunStopDescriptionText(strconv.Itoa(valuetypes.CXRuntimeError)),
	// The text of ast.RuntimeFunctionValueNil, which the old loop prints.
	CxIrRunStopCodeFunctionValueNil:                     "runtime error: call of a nil function value",
	CxIrRunStopCodeCxAbiHostCommandOutputFileDifference: CxIrRunStopDescriptionText(cxabi.CxAbiHostCommandOutputFileDifferenceError{}.Error()),
	CxIrRunStopCodeLlmDecodeContextTooLong:              CxIrRunStopDescriptionText(cxabi.CxAbiLlmDecodeRunEndError(cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong).Error()),
	CxIrRunStopCodeLlmDecodeRequestInvalid:              CxIrRunStopDescriptionText(cxabi.CxAbiLlmDecodeRunEndError(cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid).Error()),
}

// CxIrRunStopCodeResumableCheckFof reports whether the caller may Resume after stop.
func CxIrRunStopCodeResumableCheckFof(stop CxIrRunStopCode) bool {
	return stop == CxIrRunStopCodeOutputFull || stop == CxIrRunStopCodeTestFailed || stop == CxIrRunStopCodeOutputFlush || stop == CxIrRunStopCodeTimeWait || stop == CxIrRunStopCodeLlmDecodeWait
}

// The build fails here when Frame is not three uint32, 12 bytes (#418).
var _ = [1]struct{}{}[unsafe.Sizeof(CxIrVirtualMachineCallFrame{})-12]

// CxIrVirtualMachineOutputMin is the smallest output buffer. Every print fits in it.
const CxIrVirtualMachineOutputMin = 512

// machinePrintMax is the most bytes one print appends, a float64 in the
// printf %f form with 16 decimals, 327 bytes, and a new line. A str or text
// print writes what fits and goes on after the caller drains the output.
const machinePrintMax = 336

// machinePointerSizeBytes is the size of a pointer in memory.
const machinePointerSizeBytes = uint32(valuetypes.PointerSizeBytes)

// memoryStr returns the bytes of the str at address, nil for a null str or
// one outside memory.
func memoryStr(mem []byte, address uint32) []byte {
	memorySizeBytes := uint64(len(mem))
	if uint64(address)+uint64(valuetypes.PointerSizeBytes) > memorySizeBytes {
		return nil
	}
	heapObjectAddress := uint64(valuetypes.PtrRead(mem, valuetypes.CxMemoryAddress(address)))
	if heapObjectAddress == 0 || heapObjectAddress+uint64(valuetypes.ObjectHeaderSizeBytes) > memorySizeBytes {
		return nil
	}
	objectSizeBytes := uint64(valuetypes.ObjectSizeRead(mem, valuetypes.CxMemoryAddress(heapObjectAddress)))
	if objectSizeBytes < uint64(valuetypes.ObjectHeaderSizeBytes) || heapObjectAddress+objectSizeBytes > memorySizeBytes {
		return nil
	}
	return mem[heapObjectAddress+uint64(valuetypes.ObjectHeaderSizeBytes) : heapObjectAddress+objectSizeBytes]
}

// indexStop is the stop of an index that failed its check, negative or past
// the end, as the old loop tells them apart.
func indexStop(index int32) CxIrRunStopCode {
	if index < 0 {
		return CxIrRunStopCodeIndexNegative
	}
	return CxIrRunStopCodeIndexOutOfRange
}
