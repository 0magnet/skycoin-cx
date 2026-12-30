package typechecker

import (
	"github.com/skycoin/skycoin-cx/t1-cx-tools-packageloader" // thin: only File; no depth gain
	"github.com/skycoin/skycoin-cx/t2-cx-tools-declarationextractor"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-printer" // thin: only CompileErrorsPrint; no depth gain
)

func AllDeclarationsParse(compileState *astbuild.CxCompileState, files []*packageloader.File, imports []declarationextractor.ImportDeclaration, globals []declarationextractor.GlobalDeclaration, structs []declarationextractor.StructDeclaration, funcs []declarationextractor.FuncDeclaration) error {

	defer printer.CompileErrorsPrint(compileState.CxCompileStateAst)

	err := ImportsParse(compileState, imports)
	if err != nil {
		return err
	}

	err = StructsParse(compileState, files, structs)
	if err != nil {
		return err
	}

	err = GlobalsParse(compileState, files, globals)
	if err != nil {
		return err
	}

	err = FuncHeadersParse(compileState, files, funcs)
	if err != nil {
		return err
	}

	return nil
}
