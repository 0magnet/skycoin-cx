package cx

import (
	"strings"
	"testing"

	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// TestFunctionalSerializeDamagedReferenceRefused damages a reference of
// the sample program that the run looks up without a check. Deserialize
// refuses the image with what is wrong instead of loading it.
func TestFunctionalSerializeDamagedReferenceRefused(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		damage func(program *ast.CXProgram, fn *ast.CXFunction)
		want   string
	}{
		{"function name", func(program *ast.CXProgram, fn *ast.CXFunction) {
			fn.NameGid = stringpool.StringGidMake(stringpool.StringGidGenerationFirst, uint32(program.CxIrState.StringPool.StringPoolLen()))
		}, "string Gid"},
		{"function slot", func(program *ast.CXProgram, fn *ast.CXFunction) { fn.Index++ }, "function in slot"},
		{"value type", func(program *ast.CXProgram, fn *ast.CXFunction) {
			program.CXTypeSignatureFromArrayGet(fn.Inputs.Fields[0]).Meta = -5
		}, "value type -5 is not in the program"},
	} {
		program := sampleProgramWithRandomExpressionsMake(t, false)
		fn, err := program.FunctionGet(program.CXProgramNameIntern("TestFunction"), program.CxIrState.CxIrStateNameMain)
		if err != nil {
			t.Fatal(err)
		}
		testCase.damage(program, fn)
		image, err := ast.CXProgramSerialize(program, false, nil)
		if err != nil {
			t.Fatalf("%s: %v", testCase.name, err)
		}
		if _, err := ast.Deserialize(image, nil); err == nil || !strings.Contains(err.Error(), testCase.want) {
			t.Errorf("%s: Deserialize returned %v, want an error with %q", testCase.name, err, testCase.want)
		}
	}
}
