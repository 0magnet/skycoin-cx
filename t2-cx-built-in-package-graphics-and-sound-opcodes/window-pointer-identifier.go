//go:build cxfx && !js

package graphics

import (
	glfw "github.com/skycoin/skycoin-cx/t0-cx-operating-system-access-glfw-windows-and-input"
)

// windowPointerIdentifier is -1, the mouse, as desktop GLFW reports no touch.
func windowPointerIdentifier(window *glfw.Window) int64 {
	return -1
}
