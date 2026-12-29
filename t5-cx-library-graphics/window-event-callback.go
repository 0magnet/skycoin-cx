//go:build cxfx

package graphics

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// WindowEventCallback is the CX function an event calls and the window it passes.
type WindowEventCallback struct {
	WindowEventCallbackWindow int32
	// WindowEventCallbackFunction is the function, resolved at compile time.
	WindowEventCallbackFunction ast.CXFunctionGid
	WindowEventCallbackSet      bool
}
