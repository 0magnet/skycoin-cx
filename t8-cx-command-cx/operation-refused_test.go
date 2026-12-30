package cx

import (
	"strings"
	"testing"

	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	lower "github.com/skycoin/skycoin-cx/t4-cx-compiler-lower"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
)

const operationRefusedSource = `package main

import "sys/os"

func main() {
	test(os.FileDescriptorCloseFon(-1), false, "os.FileDescriptorCloseFon of a handle that is not open")
}
`

// An embedder that runs a program without programrun.ExecutorRun, as the Android
// playground did, ran a file opcode its run did not enable (D119).
func TestFunctionalOperationRefusedOutsideExecutorRun(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	prgrm := serializeCompile(t, compileState, "refused.cx", operationRefusedSource)
	if prgrm.CXProgramOperationRefused() == 0 {
		t.Fatal("os.FileDescriptorCloseFon is not refused without --enable=file")
	}
	image, failures := lower.CxAstToCxIrImageConvertFof(prgrm)
	if len(failures) != 1 || failures[0].CxIrFunctionLowerFailureReason != lower.ReasonOperationRefused || len(image.CxIrImageFunctions) != 0 {
		t.Errorf("lower.CxAstToCxIrImageConvertFof = %d functions, failures %+v, want only ReasonOperationRefused", len(image.CxIrImageFunctions), failures)
	}
	err := interpreter.RunCompiled(prgrm, 0, nil)
	if err == nil || !strings.Contains(err.Error(), "CX_RUNTIME_LIBRARY_DISABLED, library file is not enabled") {
		t.Errorf("interpreter.RunCompiled = %v, want the refusal of the file library", err)
	}
}
