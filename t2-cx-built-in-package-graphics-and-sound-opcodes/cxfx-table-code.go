//go:build cxfx

package graphics

// CxfxTableCode names the table an i32 index of a cxfx program points
// into, the value its CX functions call a handle, for the assert text.
type CxfxTableCode int32

const (
	CxfxTableCodeWindow CxfxTableCode = iota
	CxfxTableCodeFont
	CxfxTableCodeTexturePixels
	CxfxTableCodeGif
	CxfxTableCodeCallbackI32I32
)
