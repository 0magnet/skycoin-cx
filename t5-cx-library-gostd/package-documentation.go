// Package gostd binds functions of the Go standard library for CX, such as
// math as sys/gomath and strings as sys/gostrings. t0-cx-tools-gobindings
// writes the _gen.go files from package-list.txt, see
// docs/GoStandardLibrary.md. Each function reads only its inputs, so the
// library has no --enable name.
package gostd
