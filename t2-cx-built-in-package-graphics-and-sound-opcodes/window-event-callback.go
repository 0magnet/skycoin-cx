//go:build cxfx

package graphics

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// WindowEventCallback is the CX function an event calls and the window it passes.
type WindowEventCallback struct {
	WindowEventCallbackWindow int32
	// WindowEventCallbackFunction is the function, resolved at compile time.
	WindowEventCallbackFunction ast.CXFunctionGid
	WindowEventCallbackSet      bool
}
