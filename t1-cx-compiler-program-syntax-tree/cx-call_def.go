package ast

import valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

// CXCall ...
type CXCall struct {
	Function        CXFunctionGid              // What CX function will be called when running this CXCall in the runtime
	ExpressionIndex int                        // What line in the CX function is currently being executed
	FramePointer    valuetypes.CxMemoryAddress // Where in the stack is this function call's local variables stored
}
