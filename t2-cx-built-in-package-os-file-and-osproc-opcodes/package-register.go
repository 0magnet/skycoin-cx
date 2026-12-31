//go:build !nocxos

package fileopcodes

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	opcodes "github.com/skycoin/skycoin-cx/t2-cx-runtime-language-opcodes" // thin: only LibraryLink; registration API, keep
)

// PackageRegister links the osproc library. The file functions are the
// opcodes of opcodetable.OpcodeGroupFile, which FileOpcodeDispatch runs.
func PackageRegister(prgrm *ast.CXProgram) {
	LibraryOsprocRegister(prgrm)
}

// LibraryOsprocRegister links osproc.CommandExecuteWithJoinedOutput, the one library call of the osproc
// library. Its other functions are the opcodes of
// opcodetable.OpcodeGroupOsproc, which OsprocOpcodeDispatch runs.
func LibraryOsprocRegister(prgrm *ast.CXProgram) {
	prgrm.ProgramRun.CxIrRunOsprocRun = OsCommandExecuteFon
	opcodes.LibraryLink(opcodetable.LibraryCodeOsproc, LibraryOsprocDispatch)
}
