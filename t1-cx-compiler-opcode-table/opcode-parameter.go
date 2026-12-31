package opcodetable

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory" // thin: only Code; core types, keep
)

// OpcodeParameter is one input or output of an opcode signature. Type is the
// atomic type or the element type of a slice. Struct is the row of
// OpcodeParameterStructTable of a struct parameter.
type OpcodeParameter struct {
	OpcodeParameterForm   OpcodeParameterForm
	OpcodeParameterType   valuetypes.CxTypeCode
	OpcodeParameterStruct uint8
}
