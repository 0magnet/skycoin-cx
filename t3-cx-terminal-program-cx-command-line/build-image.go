package cx

import (
	"fmt"
	"os"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// buildTargetImage writes the image of the program for cx-core-image, the
// vm runner that builds with TinyGo for microcontrollers, see
// docs/Microcontrollers.md.
const buildTargetImage = "image"

// buildImageExtension ends the file name of an image.
const buildImageExtension = ".cximage"

// buildImageHostAbiRefusal is why a program that calls sys/cx_host_abi has no
// image file: cx-core-image has no host.
const buildImageHostAbiRefusal = "the program calls sys/cx_host_abi, which cx-core-image does not run"

// buildImage writes the image vm runs to the output. A program outside the
// vm subset, or one that uses a library cx-core-image leaves out, is
// refused. -stack-size sets the stack of the image, which a microcontroller
// needs far below the 1 MB default.
func buildImage(compileState *astbuild.CxCompileState, options buildOptions) int {
	image, problem, code := programrun.ExecutorImageBuild(compileState.CxCompileStateAst)
	if problem != "" {
		fmt.Fprintf(os.Stderr, "cx build: %s\n", problem)
		return int(code)
	}
	for _, library := range [...]int{opcodetable.LibraryCodeFile, opcodetable.LibraryCodeNet, opcodetable.LibraryCodeCompiler, opcodetable.LibraryCodeHostAbi, opcodetable.LibraryCodeLlmContext, opcodetable.LibraryCodeLlmAsynchronous} {
		if image.CxIrImageOperationsEnabled.OpcodeSetLibraryAny(library) {
			return buildFail(fmt.Sprintf("the program uses the %s library, which cx-core-image does not link", opcodetable.LibraryTable[library-1].LibraryDefinitionName))
		}
	}
	if buildLlvmOpcodeUsed(&image, ir.OpcodeHostAbi) {
		return buildFail(buildImageHostAbiRefusal)
	}
	report, recursive := buildCallGraphReport(&image, options.buildOptionsDepthQuiet, options.buildOptionsRecursionRefuse)
	fmt.Fprint(os.Stderr, report)
	if recursive && options.buildOptionsRecursionRefuse {
		return valuetypes.CXCompilationError
	}
	if err := os.WriteFile(options.buildOptionsOutput.HostPathTextReadFof(), ir.CxIrImageToFileBytesEncodeFof(&image), 0o644); err != nil {
		return buildFail(err.Error())
	}
	return valuetypes.CXSuccess
}
