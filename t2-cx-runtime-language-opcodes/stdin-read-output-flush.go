package opcodes

import (
	"io"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. This file allocates strs, which
	// adds to the GC pressure, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// OpReadStdin returns the next line of the program's input without its line
// ending. At the end of input it returns "", see LanguageGuide.md.
// VIOLATION VMALLOC-018: reads a line into Go memory, #407.
func OpReadStdin(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	var line []byte
	if prgrm.ProgramRun.CxIrRunStdin != nil {
		var err error
		line, err = prgrm.ProgramRun.CxIrRunStdin.ReadBytes('\n')
		if err != nil && err != io.EOF {
			ast.RuntimeFaultRaise(prgrm, valuetypes.CXInternalError)
			return
		}
	}

	kept := line[:0]
	for _, b := range line {
		if b != '\n' && b != '\r' {
			kept = append(kept, b)
		}
	}
	outputs[0].StrBytesSet(prgrm, kept)
}

// OpOsStandardOutputFlushBuffer writes the buffered output. The old loop writes every
// print as it runs, so it has nothing to write (decision D142).
func OpOsStandardOutputFlushBuffer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
}
