package stringpool

import "unsafe"

// StringView returns text as a Go string that shares its bytes, for
// a Go API that takes a string and does not keep it. Only t5-cx-library-graphics calls it, see #432.
func StringView(text []byte) string {
	return unsafe.String(unsafe.SliceData(text), len(text))
}
