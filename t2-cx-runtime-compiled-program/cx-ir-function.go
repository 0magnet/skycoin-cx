package ir

// CxIrFunction is one function. CxIrFunctionCode is fixed once the image is built and ends
// with OpcodeReturn. A function that was not lowered has no code. Its lines
// are CxIrImageLines[CxIrFunctionLineFirst : CxIrFunctionLineFirst+CxIrFunctionLineCount], in pc order,
// and its variables CxIrImageLocalVariables[CxIrFunctionLocalVariableFirst : CxIrFunctionLocalVariableFirst+CxIrFunctionLocalVariableCount],
// by offset.
type CxIrFunction struct {
	CxIrFunctionCode               []CxIrInstruction
	CxIrFunctionFrameSizeBytes     uint32
	CxIrFunctionInputs             []CxIrFunctionSlot
	CxIrFunctionOutputs            []CxIrFunctionSlot
	CxIrFunctionLineFirst          uint32
	CxIrFunctionLineCount          uint32
	CxIrFunctionLocalVariableFirst uint32
	CxIrFunctionLocalVariableCount uint32
}
