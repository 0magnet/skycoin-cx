package gostd

import (
	"html"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// gohtmlFunctions are the functions of html that CX calls as sys/gohtml.
func gohtmlFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gohtml.EscapeString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohtmlEscapeString},
		{RegisteredFunctionDefinitionName: "gohtml.UnescapeString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohtmlUnescapeString},
	}
}

// opGohtmlEscapeString is html.EscapeString, func(s string) string.
func opGohtmlEscapeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := html.EscapeString(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohtmlUnescapeString is html.UnescapeString, func(s string) string.
func opGohtmlUnescapeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := html.UnescapeString(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}
