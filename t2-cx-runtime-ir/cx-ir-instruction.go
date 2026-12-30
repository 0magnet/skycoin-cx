package ir

// CxIrInstruction is one instruction, a fixed 32 byte record. A, B and C are operand
// byte offsets, D is a fourth operand for natives with more inputs. N and M
// are immediates, a size, a jump target or a function id. Aux indexes a side
// table. The meaning of each field per opcode is in the Opcode list.
type CxIrInstruction struct {
	CxIrInstructionOpcode CxIrOpcode
	CxIrInstructionMode   CxIrInstructionMode
	CxIrInstructionA      uint32
	CxIrInstructionB      uint32
	CxIrInstructionC      uint32
	CxIrInstructionD      uint32
	CxIrInstructionN      uint32
	CxIrInstructionM      uint32
	CxIrInstructionAux    uint32
}
