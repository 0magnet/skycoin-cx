//go:build !nocxos

package fileopcodes

// The osproc system library, sys/osproc, runs commands and reads the
// environment, which a program may only do when the run enables osproc
// (decisions D119 and D170). It shares this package with the file library.
// The call pool, the command words and the trace sink of a run are fields
// of its CXProgram, and its processes are in its run state, so two programs
// run osproc at the same time.

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// commandRunMngOf returns the manager of the processes osproc.CommandStart
// started in the run of prgrm, made at first use.
func commandRunMngOf(prgrm *ast.CXProgram) *CommandRunMng {
	state := &prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeOsproc]
	commandRuns, found := (*state).(*CommandRunMng)
	if !found {
		commandRuns = &CommandRunMng{}
		*state = commandRuns
	}
	return commandRuns
}
