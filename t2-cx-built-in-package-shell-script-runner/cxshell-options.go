package cxshell

import (
	"io"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// ShellScriptOptions are the inputs of a run other than the script. The environment
// and the arguments stay []string, the type websh and interp take them as.
type ShellScriptOptions struct {
	// ShellScriptOptionsFileSystem holds every file of the run. Required.
	ShellScriptOptionsFileSystem sandbox.FileSystem
	// ShellScriptOptionsStdin is the standard input, none when nil.
	ShellScriptOptionsStdin io.Reader
	// ShellScriptOptionsStdout and ShellScriptOptionsStderr take the output, dropped when nil.
	ShellScriptOptionsStdout io.Writer
	ShellScriptOptionsStderr io.Writer
	// ShellScriptOptionsEnvironment is NAME=VALUE pairs added to the fixed
	// environment. The host environment is never read.
	ShellScriptOptionsEnvironment []string
	// ShellScriptOptionsArguments are $1, $2 and on.
	ShellScriptOptionsArguments []string
	// ShellScriptOptionsClock is the time date prints, in seconds since 1970 UTC.
	// sleep moves it on instead of waiting.
	ShellScriptOptionsClock int64
	// ShellScriptOptionsCommandBudget and ShellScriptOptionsOutputLimit take their defaults when 0.
	ShellScriptOptionsCommandBudget int
	ShellScriptOptionsOutputLimit   int
}
