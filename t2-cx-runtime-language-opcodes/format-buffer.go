package opcodes

import (

	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. This file formats into a Go
	// buffer and allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// formatBuffer returns the empty scratch buffer of prgrm that the print,
// printf and str conversion opcodes append to (#412).
func formatBuffer(prgrm *ast.CXProgram) []byte {
	return prgrm.ProgramRun.CxIrRunFormatBuffer[:0]
}

// formatBufferKeep keeps formatted, which appending may have grown, as the
// scratch buffer of the next opcode.
func formatBufferKeep(prgrm *ast.CXProgram, formatted []byte) {
	prgrm.ProgramRun.CxIrRunFormatBuffer = formatted[:0]
}

// printFormattedLine writes formatted and a new line to standard output in one
// write, as fmt.Println did.
// VIOLATION VMALLOC-022: appending grows the format buffer past its size, once, #407.
func printFormattedLine(prgrm *ast.CXProgram, formatted []byte) {
	line := append(formatted, '\n')
	prgrm.ProgramStdoutWriterOf().Write(line)
	formatBufferKeep(prgrm, line)
}
