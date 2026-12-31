package ir

// CxIrInstructionMode holds one bit per operand. A set bit makes the operand relative
// to the frame pointer, a clear bit makes it an absolute address.
type CxIrInstructionMode uint16

const (
	CxIrInstructionModeFrameA CxIrInstructionMode = 1 << 0
	CxIrInstructionModeFrameB CxIrInstructionMode = 1 << 1
	CxIrInstructionModeFrameC CxIrInstructionMode = 1 << 2
	CxIrInstructionModeFrameD CxIrInstructionMode = 1 << 3
)
