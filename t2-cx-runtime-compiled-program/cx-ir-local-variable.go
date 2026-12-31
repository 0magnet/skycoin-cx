package ir

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// CxIrLocalVariable is one variable of a function frame, an input, an output or a
// declared variable, CxIrLocalVariableSizeBytes bytes at CxIrLocalVariableOffset from the frame pointer.
// CxIrLocalVariableName and CxIrLocalVariableTypeName index CxIrImageLocalVariableNames. CxIrLocalVariableType is the
// types.Code of a scalar variable and types.UNDEFINED for any other. A
// compiler that keeps variables in registers takes their extent from here,
// and a debugger their names and types.
type CxIrLocalVariable struct {
	CxIrLocalVariableOffset    uint32
	CxIrLocalVariableSizeBytes uint32
	CxIrLocalVariableName      uint32
	CxIrLocalVariableTypeName  uint32
	CxIrLocalVariableType      valuetypes.CxTypeCode
}
