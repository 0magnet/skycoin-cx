//go:build cxfx

package graphics

import (
	glfw "github.com/skycoin/skycoin-cx/t0-cx-operating-system-access-glfw-windows-and-input"
)

// windowPointerIdentifier is the pointerId of the touch or pen of the event
// being called back, -1 for the mouse, given as the touch input of a mouse
// callback.
func windowPointerIdentifier(window *glfw.Window) int64 {
	return window.WindowPointerIdentifier
}
