// Package cxabiopcodes holds the old loop form of the commands of the CX
// host ABI, docs/CxHostAbi.md. Each opcode writes one struct.
package cxabiopcodes

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxAbiOpcodeCommandStructSendFon runs a command of fixed size: the inputs go to the fields
// of its struct, and the outputs and the error come back from it.
func CxAbiOpcodeCommandStructSendFon(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, inputs []ast.CXValue, outputs []ast.CXValue) {
	command, taken := cxAbiCommandTake(prgrm, commandType, 0, outputs)
	if !taken {
		return
	}
	for index := range inputs {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, inputs[index].I64Get(prgrm))
	}
	cxAbiCommandFinish(prgrm, command, len(inputs), outputs)
}

// cxAbiCommandTake takes a struct. Without room for it, it sets the outputs
// to 0 and the error, the last output, and returns false.
func cxAbiCommandTake(prgrm *ast.CXProgram, commandType cxabi.CxAbiCommandStructTypeCode, bytesCount int, outputs []ast.CXValue) (cxabi.CxAbiCommandStructBytes, bool) {
	if prgrm.ProgramRun.CxIrRunHostReference == nil {
		ast.RuntimeFaultRaise(prgrm, cxAbiUnprepared{})
		return nil, false
	}
	command, taken := prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, bytesCount)
	if !taken {
		cxAbiErrorSet(prgrm, outputs, cxabi.CxAbiCommandStructErrorCodeCommandStructRingFull)
	}
	return command, taken
}

func cxAbiErrorSet(prgrm *ast.CXProgram, outputs []ast.CXValue, commandError cxabi.CxAbiCommandStructErrorCode) {
	for index := range outputs {
		outputs[index].I64Set(prgrm, 0)
	}
	outputs[len(outputs)-1].I64Set(prgrm, int64(commandError))
}

// cxAbiCommandFinish runs command, copies its outputs, the fields after
// inputCount, and its error out. False means that the program ended.
func cxAbiCommandFinish(prgrm *ast.CXProgram, command cxabi.CxAbiCommandStructBytes, inputCount int, outputs []ast.CXValue) bool {
	if !prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, prgrm.Memory) {
		ast.RuntimeFaultRaise(prgrm, cxabi.CxAbiHostCommandOutputFileDifferenceError{})
		return false
	}
	last := len(outputs) - 1
	for index := range last {
		outputs[index].I64Set(prgrm, command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*(inputCount+index)))
	}
	outputs[last].I64Set(prgrm, int64(command.CxAbiCommandStructErrorCodeReadFof()))
	prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	return true
}
