package cx

import (
	"os"
	"runtime/debug"
	"testing"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

const runParseFloatSource = `package main

import "sys/string"

func main() {
	var a f32
	var b f64
	var i i32
	for i = 0; i < 100; i++ {
		a = string.NumberStringToF32ConvertFof("333")
		a = string.NumberStringToF32ConvertFof("1.5")
		a = string.NumberStringToF32ConvertFof("-2.5e-3")
		a = string.NumberStringToF32ConvertFof("3.4028235e38")
		a = string.NumberStringToF32ConvertFof("0x1.8p-3")
		a = string.NumberStringToF32ConvertFof("1_000.25")
		a = string.NumberStringToF32ConvertFof("inf")
		b = string.NumberStringToF64ConvertFof("0.1")
		b = string.NumberStringToF64ConvertFof("1.7976931348623157e308")
		b = string.NumberStringToF64ConvertFof("4.9406564584124654e-324")
		b = string.NumberStringToF64ConvertFof("123456789012345678901234567890")
		b = string.NumberStringToF64ConvertFof("2.2250738585072011e-308")
		b = string.NumberStringToF64ConvertFof("NaN")
	}
	a = string.NumberStringToF32ConvertFof("0x1.8p-3")
	b = string.NumberStringToF64ConvertFof("2.2250738585072011e-308")
	printf("%v %v\n", a, b)
}
`

// TestFunctionalRunParseFloatAllocs fails when string.NumberStringToF32ConvertFof or
// string.NumberStringToF64ConvertFof allocates on the old loop (#412, D92).
func TestFunctionalRunParseFloatAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	p := runBenchProgram{name: "parsefloat", source: runParseFloatSource}
	if allocs := runPrintAllocs(t, compileState, p); allocs != 0 {
		t.Errorf("%.0f allocations per run, want 0", allocs)
	}
}

// BenchmarkRunParseFloat times the old loop run of TestFunctionalRunParseFloatAllocs,
// 1300 float parses.
func BenchmarkRunParseFloat(b *testing.B) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	discardStdout(b)
	p := runBenchProgram{name: "parsefloat", source: runParseFloatSource}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		compileRunProgram(b, compileState, p)
		interpreter.RunPrepare(compileState.CxCompileStateAst)
		b.StartTimer()
		if err := interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// TestFunctionalRunParseFloatOutput fails when the program of TestFunctionalRunParseFloatAllocs
// stops early or prints other values.
func TestFunctionalRunParseFloatOutput(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	out, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()
	defer out.Close()
	compileRunProgram(t, compileState, runBenchProgram{name: "parsefloat", source: runParseFloatSource})
	interpreter.RunPrepare(compileState.CxCompileStateAst)
	if err := interpreter.RunCompiled(compileState.CxCompileStateAst, 0, nil); err != nil {
		t.Fatal(err)
	}
	os.Stdout = stdout
	text, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if want := "0.1875 2.225073858507201e-308\n"; string(text) != want {
		t.Errorf("output %q, want %q", text, want)
	}
}
