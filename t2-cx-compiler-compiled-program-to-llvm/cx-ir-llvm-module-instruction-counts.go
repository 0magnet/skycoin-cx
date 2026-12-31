package llvm

import (
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// CxIrLlvmModuleInstructionCounts counts the instructions of a module by how they were emitted.
// CxIrLlvmModuleInstructionCountsInline and CxIrLlvmModuleInstructionCountsFallback count scalar opcodes, by opcode, CxIrLlvmModuleInstructionCountsRuntime
// the other instructions that call the runtime. CxIrLlvmModuleInstructionCountsAlloca and CxIrLlvmModuleInstructionCountsShadow
// count the frame regions kept in registers and in cx_mem.
type CxIrLlvmModuleInstructionCounts struct {
	CxIrLlvmModuleInstructionCountsInline   map[ir.CxIrOpcode]int
	CxIrLlvmModuleInstructionCountsFallback map[ir.CxIrOpcode]int
	CxIrLlvmModuleInstructionCountsRuntime  int
	CxIrLlvmModuleInstructionCountsAlloca   int
	CxIrLlvmModuleInstructionCountsShadow   int
}
