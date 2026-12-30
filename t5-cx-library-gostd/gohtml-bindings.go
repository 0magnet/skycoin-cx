package gostd

import (
	"html"

	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// gohtmlFunctions are the functions of html that CX calls as sys/gohtml.
func gohtmlFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "gohtml.EscapeString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohtmlEscapeString},
		{RegisteredFunctionDefinitionName: "gohtml.UnescapeString", RegisteredFunctionDefinitionInputs: "str", RegisteredFunctionDefinitionOutputs: "str", RegisteredFunctionDefinitionRun: opGohtmlUnescapeString},
	}
}

// opGohtmlEscapeString is html.EscapeString, func(s string) string.
// VIOLATION STRHOT-529: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohtmlEscapeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := html.EscapeString(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}

// opGohtmlUnescapeString is html.UnescapeString, func(s string) string.
// VIOLATION STRHOT-530: B, the bound Go function takes or gives text as Go strings, copied from or into program memory, see docs/GoStandardLibrary.md, #412.
func opGohtmlUnescapeString(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0 := string(inputs[0].StrBytesGet(prgrm))
	output0 := html.UnescapeString(input0)
	outputs[0].StrBytesSet(prgrm, []byte(output0))
}
