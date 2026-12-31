//go:build cxcore && !cxcorelibrarynet

package programrun

import (
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Only the net library
	// of the program is set here, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// executorNetRunStart does nothing in a core built without
// cxcorelibrarynet, which refuses a program that uses the net library.
func executorNetRunStart(*ast.CXProgram) error {
	return nil
}

// executorNetRunStop does nothing in a core built without cxcorelibrarynet.
func executorNetRunStop(*ast.CXProgram) {}
