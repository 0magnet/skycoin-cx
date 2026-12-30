package lower

// CxIrFunctionLowerFailure is one function that did not lower. CxIrFunctionLowerFailureExpression indexes its
// expressions. CxIrFunctionLowerFailureOpcode is the language opcode for
// ReasonOpcodeOutsideSubset and 0 otherwise.
type CxIrFunctionLowerFailure struct {
	CxIrFunctionLowerFailureFunction   uint32
	CxIrFunctionLowerFailureExpression uint32
	CxIrFunctionLowerFailureReason     ReasonCode
	CxIrFunctionLowerFailureOpcode     uint32
}
