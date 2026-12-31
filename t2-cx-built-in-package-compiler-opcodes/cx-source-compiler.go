package compileropcodes

import (
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-program-output-writer"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap. The library holds the programs
	// the Go compiler builds, which allocate while it parses (D152).
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxSourceCompiler is the Go compiler of cx. CompilerSourcesParse parses, checks and
// adds *init, compiled with the library operations operations and the output
// mode mode. CxSourceCompilerAstToCxIrImageFileConvertFof lowers a program without errors to an image
// file, or returns why it does not lower. Both allocate.
type CxSourceCompiler interface {
	CompilerSourcesParse(names [][]byte, sources [][]byte, operations *opcodetable.OpcodeSet, mode output.CxIrRunOutputMode) CompilerParse
	CxSourceCompilerAstToCxIrImageFileConvertFof(prgrm *ast.CXProgram) (file []byte, problem []byte)
}
