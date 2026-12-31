//go:build cxfx

package graphics

import (
	"image/gif"
	"sync"

	glfw "github.com/skycoin/skycoin-cx/t0-cx-operating-system-access-glfw-windows-and-input"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// RunState holds what one run of a cxfx program creates, in fixed tables an
// i32 handle indexes, see #432 and docs/RunState.md.
type RunState struct {
	CxfxWindowTable        [WindowCountMax]*glfw.Window
	CxfxFontTable          [FontCountMax]*Font
	CxfxTexturePixelsTable [TexturePixelsCountMax]TexturePixels
	CxfxGifTable           [GifCountMax]*gif.GIF

	// CxfxCallbackI32I32Table holds the functions of the i32 callbacks, resolved
	// at compile time.
	CxfxCallbackI32I32Table [CallbackI32I32CountMax]ast.CXFunctionGid
	CxfxCallbackI32I32Count int32

	// CxfxAppCallbackTable is the callback of each event type.
	CxfxAppCallbackTable [AppEventCount]WindowEventCallback

	// CxfxCallbackInputs are views of CxfxCallbackInputBytes that a callback
	// passes to execute.Callback, so an event allocates nothing.
	CxfxCallbackInputBytes [CallbackInputCountMax][8]byte
	CxfxCallbackInputs     [CallbackInputCountMax][]byte

	// CxfxCallPool holds the text of one opcode call, a cleaned program path,
	// and is reset when the call starts, see D139 on #412.
	CxfxCallPool stringpool.StringPool

	// CxfxEvents are the events since the last glfw.PollEvents and
	// CxfxEventsPolled the ones it gives to the callbacks.
	CxfxEventsLock   sync.Mutex
	CxfxEvents       []WindowEvent
	CxfxEventsPolled []WindowEvent
}

// runStateOf returns the graphics state of the run of prgrm, made at first use.
func runStateOf(prgrm *ast.CXProgram) *RunState {
	library := &prgrm.ProgramRun.CxIrRunState.CxRunStateLibraries[opcodetable.LibraryCodeGraphics]
	state, found := (*library).(*RunState)
	if !found {
		state = &RunState{}
		*library = state
	}
	return state
}

// LibraryStateRelease ends the windows and drops the fonts, pictures, callbacks and events.
func (state *RunState) LibraryStateRelease() {
	for windowIndex, window := range state.CxfxWindowTable {
		if window != nil {
			window.Destroy()
			state.CxfxWindowTable[windowIndex] = nil
		}
	}
	state.CxfxFontTable = [FontCountMax]*Font{}
	state.CxfxTexturePixelsTable = [TexturePixelsCountMax]TexturePixels{}
	state.CxfxGifTable = [GifCountMax]*gif.GIF{}
	state.CxfxAppCallbackTable = [AppEventCount]WindowEventCallback{}
	state.CxfxCallbackI32I32Count = 0
	state.CxfxEventsLock.Lock()
	defer state.CxfxEventsLock.Unlock()
	state.CxfxEvents, state.CxfxEventsPolled = nil, nil
}
