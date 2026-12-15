//go:build cxfx

package graphics

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// browserLibraryMissing ends a program that calls sys/gltext or sys/al in a
// browser. gltext draws with desktop OpenGL and al needs OpenAL, so the
// js/wasm build has neither.
func browserLibraryMissing(library string) {
	panic(library + " is not in the browser build of cx, which draws sys/gl on WebGL2")
}

// OpGltextLoadTrueType ends the program, see browserLibraryMissing.
func OpGltextLoadTrueType(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextLoadTrueTypeCore ends the program, see browserLibraryMissing.
func OpGltextLoadTrueTypeCore(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextPrintf ends the program, see browserLibraryMissing.
func OpGltextPrintf(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextMetrics ends the program, see browserLibraryMissing.
func OpGltextMetrics(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextTexture ends the program, see browserLibraryMissing.
func OpGltextTexture(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextNextGlyph ends the program, see browserLibraryMissing.
func OpGltextNextGlyph(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextGlyphBounds ends the program, see browserLibraryMissing.
func OpGltextGlyphBounds(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextGlyphMetrics ends the program, see browserLibraryMissing.
func OpGltextGlyphMetrics(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpGltextGlyphInfo ends the program, see browserLibraryMissing.
func OpGltextGlyphInfo(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/gltext")
}

// OpAlCloseDevice ends the program, see browserLibraryMissing.
func OpAlCloseDevice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlDeleteBuffers ends the program, see browserLibraryMissing.
func OpAlDeleteBuffers(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlDeleteSources ends the program, see browserLibraryMissing.
func OpAlDeleteSources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlDeviceError ends the program, see browserLibraryMissing.
func OpAlDeviceError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlError ends the program, see browserLibraryMissing.
func OpAlError(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlExtensions ends the program, see browserLibraryMissing.
func OpAlExtensions(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlOpenDevice ends the program, see browserLibraryMissing.
func OpAlOpenDevice(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlPauseSources ends the program, see browserLibraryMissing.
func OpAlPauseSources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlPlaySources ends the program, see browserLibraryMissing.
func OpAlPlaySources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlRenderer ends the program, see browserLibraryMissing.
func OpAlRenderer(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlRewindSources ends the program, see browserLibraryMissing.
func OpAlRewindSources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlStopSources ends the program, see browserLibraryMissing.
func OpAlStopSources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlVendor ends the program, see browserLibraryMissing.
func OpAlVendor(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlVersion ends the program, see browserLibraryMissing.
func OpAlVersion(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlGenBuffers ends the program, see browserLibraryMissing.
func OpAlGenBuffers(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlBufferData ends the program, see browserLibraryMissing.
func OpAlBufferData(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlGenSources ends the program, see browserLibraryMissing.
func OpAlGenSources(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlSourceBuffersProcessed ends the program, see browserLibraryMissing.
func OpAlSourceBuffersProcessed(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlSourceBuffersQueued ends the program, see browserLibraryMissing.
func OpAlSourceBuffersQueued(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlSourceQueueBuffers ends the program, see browserLibraryMissing.
func OpAlSourceQueueBuffers(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlSourceState ends the program, see browserLibraryMissing.
func OpAlSourceState(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}

// OpAlSourceUnqueueBuffers ends the program, see browserLibraryMissing.
func OpAlSourceUnqueueBuffers(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	browserLibraryMissing("sys/al")
}
