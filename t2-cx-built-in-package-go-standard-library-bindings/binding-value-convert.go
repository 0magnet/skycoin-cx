package gostd

import (
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// errorOutput writes the text of err to output, "" when err is nil.
func errorOutput(prgrm *ast.CXProgram, output *ast.CXValue, err error) {
	if err == nil {
		output.StrBytesSet(prgrm, nil)
		return
	}
	output.StrBytesSet(prgrm, []byte(err.Error()))
}

// anyHeldI32 is the CX i32 an any of a package line with any=i32 holds, 0
// for nil, as the Value of a list.Element made by new.
func anyHeldI32(heldAny any) int32 {
	held, _ := heldAny.(int32)
	return held
}
