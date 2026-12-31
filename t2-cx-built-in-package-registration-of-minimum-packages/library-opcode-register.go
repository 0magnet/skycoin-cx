// Package minimumpackages registers the native packages and the opcode switch of the
// minimum interpreter core that cx build puts in front of a serialized
// program, and tells which opcodes and libraries that core links. It uses no
// module outside the Go standard library and has no parser. A core that links
// the cipher library links the cipher package of Skycoin with it.
package minimumpackages

import (
	"sort"
	"strconv"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. core builds the program and
	// allocates nothing, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
	cxabiopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cx-host-abi-opcodes"
	cxiropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-cxir-opcodes"
	metaopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-meta-opcodes"
	reflectopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-reflect-opcodes"
	regexp "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-regexp-opcodes"
	serializeopcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-serialize-opcodes"
	printer "github.com/skycoin/skycoin-cx/t2-cx-runtime-program-error-printer"
)

// CxLanguagePackagesRegisterFon adds the native packages of the core to prgrm, registers the
// system libraries that libraryRegisters register and sets the opcode switch
// to CxLanguageOpcodeExecuteFon. It leaves out every other library (t2-cx-built-in-package-os-file-and-osproc-opcodes,
// t2-cx-built-in-package-net-opcodes, t2-cx-built-in-package-cipher-opcodes) and the opcodes that need a module outside the
// standard library (t2-cx-built-in-package-graphics-and-sound-opcodes).
func CxLanguagePackagesRegisterFon(prgrm *ast.CXProgram, libraryRegisters ...func(prgrm *ast.CXProgram)) {
	ast.OpcodeDispatch = CxLanguageOpcodeExecuteFon
	printer.CompileErrorsRegister(prgrm)
	regexp.PackageRegister(prgrm)
	reflectopcodes.PackageRegister(prgrm)
	serializeopcodes.PackageRegister(prgrm)
	metaopcodes.PackageRegister(prgrm)
	cxiropcodes.PackageRegister(prgrm)
	compileropcodes.PackageRegister(prgrm)
	cxabiopcodes.PackageRegister(prgrm)
	for _, register := range libraryRegisters {
		register(prgrm)
	}
}

// CxAstForLibraryRegistrationMakeFof returns an empty program to register the libraries in. A
// program to run comes from ast.Deserialize instead.
func CxAstForLibraryRegistrationMakeFof() *ast.CXProgram {
	state := &ast.CxIrState{}
	state.CxIrStateInit()
	return &ast.CXProgram{
		Packages:       make(map[stringpool.StringGid]ast.CXPackageIndex),
		CurrentPackage: -1,
		Version:        opcodetable.LanguageVersionCurrent,
		CxIrState:      state,
	}
}

// OpcodeLinked reports whether the core runs opcode code: LibraryCall or
// FunctionValueCall, which the loop runs, or an opcode with a handler outside
// t2-cx-built-in-package-graphics-and-sound-opcodes that the build tags link. The core is built with the
// tags of cx, so cx can ask.
func OpcodeLinked(code int) bool {
	if code == opcodetable.OpLibraryCall || code == opcodetable.OpFunctionValueCall {
		return true
	}
	return opcodetable.OpcodeHandled(code) && opcodetable.OpcodeLinked(code) && opcodetable.OpcodeSignatureOf(code).OpcodeSignatureGroup != opcodetable.OpcodeGroupCxfx
}

// OpcodesUsed returns the sorted numbers of the opcodes prgrm can call,
// those of its built-in functions.
func OpcodesUsed(prgrm *ast.CXProgram) []int {
	seen := map[int]bool{}
	var used []int
	for index := 0; index < prgrm.CXProgramFunctionSlotCount(); index++ {
		fn := prgrm.CXProgramFunctionSlotLive(index)
		if fn == nil {
			continue
		}
		if code := fn.Opcode; code != 0 && !seen[code] {
			seen[code] = true
			used = append(used, code)
		}
	}
	sort.Ints(used)
	return used
}

// OpcodesMissing returns the names of the opcodes prgrm uses that the
// core does not link, sorted by number.
func OpcodesMissing(prgrm *ast.CXProgram) []opcodetable.CXBuiltinName {
	var missing []opcodetable.CXBuiltinName
	for _, code := range OpcodesUsed(prgrm) {
		if !OpcodeLinked(code) {
			missing = append(missing, OpcodeName(code))
		}
	}
	return missing
}

// OpcodesMissingListText is the names of OpcodesMissing separated by ", ",
// empty when the core links every opcode of the program.
type OpcodesMissingListText string

// OpcodesMissingListJoin returns the names of OpcodesMissing as one list.
func OpcodesMissingListJoin(prgrm *ast.CXProgram) OpcodesMissingListText {
	var list OpcodesMissingListText
	for index, opcodeName := range OpcodesMissing(prgrm) {
		if index > 0 {
			list += ", "
		}
		list += OpcodesMissingListText(opcodeName)
	}
	return list
}

// OpcodeName returns the name of opcode number code in
// constants.OpcodeLifecycleTable, or "opcode" and the number for a number
// without a live row, which only a damaged program holds.
func OpcodeName(code int) opcodetable.CXBuiltinName {
	row, found := opcodetable.OpcodeLifecycleLiveByCode(code)
	if !found {
		return "opcode " + opcodetable.CXBuiltinName(strconv.Itoa(code))
	}
	return row.BuiltinName
}

// LibrariesEnabledResolve applies constants.LibraryPolicyEnabledWhenImported
// to prgrm: when it is true, every library the program calls is enabled.
// Then every opcode of an enabled library joins
// ProgramOperationsEnabled, the set the loader checks (decision D119).
func LibrariesEnabledResolve(prgrm *ast.CXProgram) {
	for library, used := range prgrm.ProgramLibrariesUsed {
		if used && opcodetable.LibraryPolicyEnabledWhenImported {
			prgrm.ProgramLibrariesEnabled[library] = true
		}
		if prgrm.ProgramLibrariesEnabled[library] {
			prgrm.ProgramOperationsEnabled.OpcodeSetLibraryAdd(library)
		}
	}
}

// LibrariesActive returns the libraries prgrm may call: those enabled
// whole and those with an enabled operation.
func LibrariesActive(prgrm *ast.CXProgram) [opcodetable.LibraryCount]bool {
	var active [opcodetable.LibraryCount]bool
	for library := range active {
		active[library] = prgrm.ProgramLibrariesEnabled[library] || prgrm.ProgramOperationsEnabled.OpcodeSetLibraryAny(library)
	}
	return active
}

// LibrariesMissing returns the names of the libraries active for prgrm
// that this binary does not link, in number order. opcodesLinked marks the
// libraries whose functions are opcodes that the binary links, by its build
// tags (decision D119), and the other libraries are linked when registered.
func LibrariesMissing(prgrm *ast.CXProgram, opcodesLinked [opcodetable.LibraryCount]bool) []syspackages.PackageLibraryName {
	var missing [opcodetable.LibraryCount]bool
	for library, active := range LibrariesActive(prgrm) {
		missing[library] = active && !ast.LibraryLinked(library) && !opcodesLinked[library]
	}
	return LibraryNames(missing)
}

// OperationRefused returns the first library opcode, in number order,
// that prgrm uses and its run does not enable, and 0 when there is none.
// The loader refuses such a program before it runs, so the run loop never
// checks a library or an operation (decision D119).
func OperationRefused(prgrm *ast.CXProgram) int {
	return prgrm.CXProgramOperationRefused()
}

// OperationRefusalLine is the line a program refused for opcode code
// prints, the runtime error CXRuntimeLibraryDisabled without a source
// position. It names the library when the run enables nothing of it, and
// the operation otherwise.
func OperationRefusalLine(prgrm *ast.CXProgram, code int) valuetypes.RuntimeErrorLineText {
	return prgrm.CXProgramOperationRefusalLine(code)
}

// LibraryNames returns the names of the libraries libraries marks, in
// number order.
func LibraryNames(libraries [opcodetable.LibraryCount]bool) []syspackages.PackageLibraryName {
	var names []syspackages.PackageLibraryName
	for library, marked := range libraries {
		if marked {
			names = append(names, opcodetable.LibraryNameOf(library))
		}
	}
	return names
}
