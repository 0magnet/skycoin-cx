//go:build cxfx

package graphics

// Font is a font of sys/gltext. The browser build has no gltext, which draws
// with desktop OpenGL, so no font is ever loaded.
type Font struct{}
