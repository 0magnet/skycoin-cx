package registry

// The cxshell system library is in this package so that no cx build core, which links the
// file library, links the shell.

// The cxshell system library, sys/cxshell, runs a shell script inside the
// executor on the file backing of the run (decision D172). It starts no
// process and reads no host path, environment or clock, but it is a library
// like osproc, off unless the run enables it.

import (
	"context"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cxshell "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-shell-script-runner"
	opcodes "github.com/skycoin/skycoin-cx/t2-cx-runtime-language-opcodes" // thin: only LibraryLink; registration API, keep
)

// OpCxshellShellScriptExecute is cxshell.ShellScriptExecute(script str) (exitCode i32, stdout str,
// stderr str): runs script with the cxshell builtins on the file backing of
// prgrm, from its root, with no environment and the clock at 0.
// VIOLATION VMALLOC-018: a system library call allocates in Go and the OS, #407.
func OpCxshellShellScriptExecute(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	if prgrm.ProgramRun.CxIrRunFileSystem == nil {
		outputs[0].I32Set(prgrm, cxshell.ExitCodeRefused)
		outputs[1].StrBytesSet(prgrm, nil)
		outputs[2].StrBytesSet(prgrm, []byte("cxshell: the run has no file system\n"))
		return
	}
	script := cxshell.ScriptText(inputs[0].StrBytesGet(prgrm))
	code, stdout, stderr := cxshell.RunText(context.Background(), script, cxshell.ShellScriptOptions{ShellScriptOptionsFileSystem: prgrm.ProgramRun.CxIrRunFileSystem})
	outputs[0].I32Set(prgrm, int32(code))
	outputs[1].StrBytesSet(prgrm, []byte(stdout))
	outputs[2].StrBytesSet(prgrm, []byte(stderr))
}

// PackageRegister links cxshell.ShellScriptExecute, the one function of the cxshell
// library.
func PackageRegister(prgrm *ast.CXProgram) {
	opcodes.LibraryLink(opcodetable.LibraryCodeCxshell, LibraryCxshellDispatch)
}
