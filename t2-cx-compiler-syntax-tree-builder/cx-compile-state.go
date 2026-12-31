package astbuild

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxCompileState is what one compile knows besides the program it builds.
// Each compile has its own, so compiles do not see each other.
type CxCompileState struct {
	CxCompileStateAst       *ast.CXProgram // the program the compile builds
	CxCompileStateConstants *CompilerConstantTable

	// The file and the line the body pass is at.
	CxCompileStateFile            ast.SourceFileGid
	CxCompileStateLineSourceIndex int
	CxCompileStateLineText        ast.CXSourceLineText

	// The file and the line the declarations pass is at.
	CxCompileStatePreliminaryFile            ast.SourceFileGid
	CxCompileStatePreliminaryLineSourceIndex int

	CxCompileStateTemporaryVariableCount int

	// CxCompileStateScopeGlobalsInitializer is set while the compiler parses the value
	// of a global as the body of a function of its own, which declares no globals.
	CxCompileStateScopeGlobalsInitializer bool

	cxCompileStateScopeGlobals             scopeGlobalsState
	cxCompileStateImportScoped             importScopedState
	cxCompileStateImportScopedDirectives   map[importScopedDirectiveKey]bool // the lines with //cx:masking warning
	cxCompileStateImportScopedNamesPending []ImportScopedName
}

// CxCompileStateMakeFof returns the state of a compile that builds prgrm.
func CxCompileStateMakeFof(prgrm *ast.CXProgram, constants *CompilerConstantTable) *CxCompileState {
	if constants == nil {
		constants = &CompilerConstantTable{}
	}
	return &CxCompileState{CxCompileStateAst: prgrm, CxCompileStateConstants: constants, CxCompileStatePreliminaryLineSourceIndex: -1}
}
