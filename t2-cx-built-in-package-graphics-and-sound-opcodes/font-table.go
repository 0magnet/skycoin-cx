//go:build cxfx

package graphics

import ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"

func cxfxFontGet(prgrm *ast.CXProgram, fontIndex int32) *Font {
	state := runStateOf(prgrm)
	if uint32(fontIndex) >= FontCountMax || state.CxfxFontTable[fontIndex] == nil {
		cxfxTableIndexAssertFailure(&prgrm.CxIrState.CxIrStateRunInvariant, CxfxTableCodeFont, fontIndex)
	}
	return state.CxfxFontTable[fontIndex]
}

func cxfxFontAdd(prgrm *ast.CXProgram, font *Font) int32 {
	state := runStateOf(prgrm)
	for fontIndex := range state.CxfxFontTable {
		if state.CxfxFontTable[fontIndex] == nil {
			state.CxfxFontTable[fontIndex] = font
			return int32(fontIndex)
		}
	}
	cxfxTableFullAssertFailure(&prgrm.CxIrState.CxIrStateRunInvariant, CxfxTableCodeFont, FontCountMax)
	return -1
}
