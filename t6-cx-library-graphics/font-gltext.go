//go:build cxfx && !js

package graphics

import (
	"github.com/skycoin/gltext"
)

// Font is a font that gltext.LoadTrueType loaded, by its handle in
// State.CxfxFontTable.
type Font = gltext.Font

func cxfxFontGet(fontIndex int32) *Font {
	if uint32(fontIndex) >= FontCountMax || cxfxState.CxfxFontTable[fontIndex] == nil {
		cxfxTableIndexAssertFailure(CxfxTableKindFont, fontIndex)
	}
	return cxfxState.CxfxFontTable[fontIndex]
}

func cxfxFontAdd(font *Font) int32 {
	for fontIndex := range cxfxState.CxfxFontTable {
		if cxfxState.CxfxFontTable[fontIndex] == nil {
			cxfxState.CxfxFontTable[fontIndex] = font
			return int32(fontIndex)
		}
	}
	cxfxTableFullAssertFailure(CxfxTableKindFont, FontCountMax)
	return -1
}
