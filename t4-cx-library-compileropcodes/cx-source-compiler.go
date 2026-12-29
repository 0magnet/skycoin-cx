package compileropcodes

import (
	"github.com/skycoin/skycoin-cx/t0-cx-core-output"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	// GCREACH: t3-cx-core-ast owns the heap. The library holds the programs
	// the Go compiler builds, which allocate while it parses (D152).
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CxSourceCompiler is the Go compiler of cx. CompilerSourcesParse parses, checks and
// adds *init, compiled with the library operations operations and the output
// mode mode. CxSourceCompilerAstToCxIrImageFileConvertFof lowers a program without errors to an image
// file, or returns why it does not lower. Both allocate.
type CxSourceCompiler interface {
	CompilerSourcesParse(names [][]byte, sources [][]byte, operations *opcodetable.OpcodeSet, mode output.CxIrRunOutputMode) CompilerParse
	CxSourceCompilerAstToCxIrImageFileConvertFof(prgrm *ast.CXProgram) (file []byte, problem []byte)
}
