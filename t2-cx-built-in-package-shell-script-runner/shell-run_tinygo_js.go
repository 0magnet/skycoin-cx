//go:build tinygo && js

package cxshell

import (
	"context"
	"io"
)

// CommandNames returns nothing, as this build has no cxshell.
func CommandNames() []CommandName { return nil }

// ShellScriptExecuteFon fails with ExitCodeUnavailable. The interpreter calls os.SameFile, which
// TinyGo does not have on js (tinygo-org/tinygo#6651).
func ShellScriptExecuteFon(_ context.Context, _ ScriptText, options ShellScriptOptions) int {
	if options.ShellScriptOptionsStderr != nil {
		if _, err := io.WriteString(options.ShellScriptOptionsStderr, "cxshell: not in the TinyGo js/wasm build of cx, TinyGo has no os.SameFile on js\n"); err != nil {
			return ExitCodeUnavailable
		}
	}
	return ExitCodeUnavailable
}
