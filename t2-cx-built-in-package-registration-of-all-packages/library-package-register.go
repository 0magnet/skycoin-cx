package registry

import (
	"sync"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table" // thin: only CallStackFrameCount, NullHeapAddressOffset, StackSizeBytes; no depth gain
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	cipher "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cipher-opcodes"                            // thin: only PackageRegister, CipherOpcodeDispatch; registration list and opcode switch, keep
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"                 // thin: only PackageRegister, CompilerOpcodeDispatch; registration list and opcode switch, keep
	cxabiopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cx-host-abi-opcodes"                 // thin: only PackageRegister, CxAbiOpcodeDispatchFon; registration list and opcode switch, keep
	cxiropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cxir-opcodes"                         // thin: only PackageRegister, CxirOpcodeDispatch; registration list and opcode switch, keep
	graphics "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-graphics-and-sound-opcodes"              // thin: only CxfxOpcodeDispatch; the opcode switch, keep
	metaopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-meta-opcodes"                         // thin: only PackageRegister, MetaOpcodeDispatch; registration list and opcode switch, keep
	netopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-net-opcodes"                           // thin: only PackageRegister, NetOpcodeDispatch; registration list and opcode switch, keep
	fileopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-os-file-and-osproc-opcodes"           // thin: only PackageRegister, FileOpcodeDispatch, OsprocOpcodeDispatch; registration list and opcode switch, keep
	reflectopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-reflect-opcodes"                   // thin: only PackageRegister, ReflectOpcodeDispatch; registration list and opcode switch, keep
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages" // thin: only CxLanguageOpcodeExecuteFon; the opcode switch, keep
	serializeopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-serialize-opcodes"               // thin: only PackageRegister, SerializeOpcodeDispatch; registration list and opcode switch, keep
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"                             // thin: only CompileErrorsRegister; registration list, keep

	// "github.com/skycoin/cx/cx/packages/http"

	regexp "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-regexp-opcodes" // thin: only PackageRegister; registration list, keep
)

// opcodeDispatchLinkOnce sets ast.OpcodeDispatch the first time a program
// registers. The switch is process wide and never changes after.
var opcodeDispatchLinkOnce sync.Once

// PackagesRegister adds the native packages to prgrm, registers the system
// libraries and sets the opcode switch of cx, once per process, so a run on
// another goroutine reads a switch nothing writes again.
func PackagesRegister(prgrm *ast.CXProgram) {
	opcodeDispatchLinkOnce.Do(func() { ast.OpcodeDispatch = OpcodeDispatch })
	cipher.PackageRegister(prgrm)
	fileopcodes.PackageRegister(prgrm)
	PackageRegister(prgrm)
	printer.CompileErrorsRegister(prgrm)
	// http.PackageRegister()
	regexp.PackageRegister(prgrm)
	netopcodes.PackageRegister(prgrm)
	reflectopcodes.PackageRegister(prgrm)
	serializeopcodes.PackageRegister(prgrm)
	metaopcodes.PackageRegister(prgrm)
	cxiropcodes.PackageRegister(prgrm)
	compileropcodes.PackageRegister(prgrm)
	cxabiopcodes.PackageRegister(prgrm)
	for _, packageRegister := range ast.ExtensionPackageRegisters {
		packageRegister(prgrm)
	}
}

// CxAstWithoutPackagesMakeFof returns a new empty program. Call PackagesRegister on it to add
// the native packages.
// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
// Now a constructor, site S1460.
func CxAstWithoutPackagesMakeFof() *ast.CXProgram {
	heapSizeMinBytes := ast.MinHeapSize()
	state := &ast.CxIrState{}
	state.CxIrStateInit()
	// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
	// Now a heap literal, site S1461.
	newPrgrm := &ast.CXProgram{
		Packages:       make(map[stringpool.StringGid]ast.CXPackageIndex, 0),
		CurrentPackage: -1,
		// OBJMODEL: state.CXCallMng (manager storage) or []CXCallGid, phase 4 #366.
		// Now a slice of objects, site S1463.
		ProgramRun: ast.CxIrRun{CxIrRunCallStack: make([]ast.CXCall, opcodetable.CallStackFrameCount)},
		// A run begins with the bytes of the data and room for the first heap.
		ProgramMemoryInitial: ast.ProgramMemoryInitial{ProgramMemoryInitialSizeBytes: opcodetable.StackSizeBytes + heapSizeMinBytes},
		Stack: ast.StackSegmentStruct{
			SizeBytes: opcodetable.StackSizeBytes,
		},
		Data: ast.DataSegmentStruct{
			StartsAt: opcodetable.StackSizeBytes,
		},
		// The heap starts at the end of the data, which is empty until
		// PrimaryWrite adds to it.
		Heap: ast.HeapSegmentStruct{
			StartsAt:  opcodetable.StackSizeBytes,
			SizeBytes: heapSizeMinBytes,
			Max:       opcodetable.HeapSizeMaxBytes,
			Pointer:   opcodetable.NullHeapAddressOffset, // We can start adding objects to the heap after the NULL (nil) bytes.
		},
		Version:   opcodetable.LanguageVersionCurrent,
		CxIrState: state,
	}
	newPrgrm.ProgramMemoryLimitsCopy()

	return newPrgrm
}

// OpcodeDispatch is the opcode switch of cx: the core switch, then the
// switches of the cipher, net, file, osproc, reflect, serialize, meta, cxir, compiler and host ABI libraries and of cxfx, each of which reports false in
// a build whose tags leave it out.
func OpcodeDispatch(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	return minimumpackages.CxLanguageOpcodeExecuteFon(prgrm, code, inputs, outputs) || cipher.CipherOpcodeDispatch(prgrm, code, inputs, outputs) || netopcodes.NetOpcodeDispatch(prgrm, code, inputs, outputs) || fileopcodes.FileOpcodeDispatch(prgrm, code, inputs, outputs) || fileopcodes.OsprocOpcodeDispatch(prgrm, code, inputs, outputs) || graphics.CxfxOpcodeDispatch(prgrm, code, inputs, outputs) || reflectopcodes.ReflectOpcodeDispatch(prgrm, code, inputs, outputs) || serializeopcodes.SerializeOpcodeDispatch(prgrm, code, inputs, outputs) || metaopcodes.MetaOpcodeDispatch(prgrm, code, inputs, outputs) || cxiropcodes.CxirOpcodeDispatch(prgrm, code, inputs, outputs) || compileropcodes.CompilerOpcodeDispatch(prgrm, code, inputs, outputs) || cxabiopcodes.CxAbiOpcodeDispatchFon(prgrm, code, inputs, outputs)
}
