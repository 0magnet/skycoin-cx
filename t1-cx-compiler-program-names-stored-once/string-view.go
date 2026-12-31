package stringpool

import "unsafe"

// StringView returns text as a Go string that shares its bytes, for
// a Go API that takes a string and does not keep it. Only t2-cx-built-in-package-graphics-and-sound-opcodes calls it, see #432.
func StringView(text []byte) string {
	return unsafe.String(unsafe.SliceData(text), len(text))
}
