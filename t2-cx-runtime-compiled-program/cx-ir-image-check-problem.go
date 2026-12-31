package ir

// CxIrImageCheckProblem says why CxIrImageCheckFon refused an image.
type CxIrImageCheckProblem uint32

const (
	// CxIrImageCheckProblemNone is an image vm may run.
	CxIrImageCheckProblemNone CxIrImageCheckProblem = iota
	// CxIrImageCheckProblemLayout is a stack, data segment and scratch that do
	// not fit one memory of at most 4 GiB with room after the stack.
	CxIrImageCheckProblemLayout
	// CxIrImageCheckProblemMainFunction is an entry that is no function with code.
	CxIrImageCheckProblemMainFunction
	// CxIrImageCheckProblemTables is a function whose lines or variables lie
	// outside the tables of the image, or a frame larger than the stack.
	CxIrImageCheckProblemTables
	// CxIrImageCheckProblemOpcode is OpcodeInvalid, a number past the last
	// opcode, OpcodeOldLoopOperatorRun or OpcodeFunctionValueCall.
	CxIrImageCheckProblemOpcode
	// CxIrImageCheckProblemEnd is a function whose last instruction is neither
	// OpcodeReturn nor OpcodeJump, so the run could leave its code.
	CxIrImageCheckProblemEnd
	// CxIrImageCheckProblemJump is a jump outside its function.
	CxIrImageCheckProblemJump
	// CxIrImageCheckProblemCall is a call of a function that has no code, a call
	// or a library opcode without an OpcodeCallFrame before it in the same
	// block, or a frame that does not hold the callee.
	CxIrImageCheckProblemCall
	// CxIrImageCheckProblemOperand is an operand outside the memory or outside
	// the frame of its function.
	CxIrImageCheckProblemOperand
	// CxIrImageCheckProblemText is a print of bytes outside CxIrImageText.
	CxIrImageCheckProblemText
	// CxIrImageCheckProblemOperation is a library opcode the image does not
	// enable in CxIrImageOperationsEnabled (decision D119).
	CxIrImageCheckProblemOperation
	// CxIrImageCheckProblemFunctionTooLong is a function longer than the labels the caller
	// gave room for.
	CxIrImageCheckProblemFunctionTooLong
	// CxIrImageCheckProblemCount is one past the last problem.
	CxIrImageCheckProblemCount
)
