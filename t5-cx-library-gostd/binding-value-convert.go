package gostd

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// errorOutput writes the text of err to output, "" when err is nil.
func errorOutput(prgrm *ast.CXProgram, output *ast.CXValue, err error) {
	if err == nil {
		output.StrBytesSet(prgrm, nil)
		return
	}
	output.StrBytesSet(prgrm, []byte(err.Error()))
}
