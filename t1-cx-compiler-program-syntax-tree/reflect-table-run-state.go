package ast

import opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"

// ReflectTableRunState is the type table of one run, which the reflect,
// serialize and meta libraries of the old loop read, see docs/RunState.md.
type ReflectTableRunState struct {
	RunStateReflectTable ReflectTable
}

// LibraryStateRelease drops the type table.
func (state *ReflectTableRunState) LibraryStateRelease() {
	state.RunStateReflectTable = ReflectTable{}
}

// ProgramReflectTableSet gives the run of prgrm its type table.
func (prgrm *CXProgram) ProgramReflectTableSet(table ReflectTable) {
	library := &prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeReflect]
	state, found := (*library).(*ReflectTableRunState)
	if !found {
		state = &ReflectTableRunState{}
		*library = state
	}
	state.RunStateReflectTable = table
}

// ProgramReflectTableOf returns the type table of the run of prgrm, an empty
// one when it has none.
func (prgrm *CXProgram) ProgramReflectTableOf() ReflectTable {
	state, found := prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeReflect].(*ReflectTableRunState)
	if !found {
		return ReflectTable{}
	}
	return state.RunStateReflectTable
}
