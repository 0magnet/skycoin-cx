package minimumpackages

import (
	"io"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
	// GCREACH: t1-cx-compiler-program-syntax-tree owns the heap and the GC roots. Only the host ABI
	// of the program is set here, see docs/GarbageCollector.md.
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// CxAbiCxIrRunStateStartFon gives prgrm a host ABI of its own when it calls the
// library cx-host-abi, clock, random, terminal or one of the LLM. CxIrRunCxAbiHost executes
// it, or a live host, with files when the run enables the library file. A live host
// alone refuses the commands of the LLM.
func CxAbiCxIrRunStateStartFon(prgrm *ast.CXProgram) {
	active := LibrariesActive(prgrm)
	llmActive := active[opcodetable.LibraryCodeLlmContext] || active[opcodetable.LibraryCodeLlmAsynchronous]
	if !active[opcodetable.LibraryCodeHostAbi] && !active[opcodetable.LibraryCodeClock] && !active[opcodetable.LibraryCodeRandom] && !llmActive && !prgrm.ProgramLibrariesUsed[opcodetable.LibraryCodeTerminal] && !prgrm.ProgramRun.CxIrRunRandomSeeded {
		return
	}
	host := prgrm.ProgramRun.CxIrRunCxAbiHost
	if host == nil {
		var fileProviderOf func() hostcommand.HostCommandExecutor
		if active[opcodetable.LibraryCodeFile] {
			fileProviderOf = prgrm.ProgramHostProviderOf
		}
		var standardInputOf func() io.Reader
		if active[opcodetable.LibraryCodeTerminal] {
			standardInputOf = prgrm.ProgramStandardInputReaderOf
		}
		host = cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(fileProviderOf, standardInputOf, nil)
	}
	prgrm.ProgramRun.CxIrRunHostReference = cxabi.CxAbiCxIrRunHostReferenceMakeFon(host)
	state := prgrm.ProgramRun.CxIrRunHostReference.CxAbiCxIrRunHostReferenceState
	state.CxAbiCxIrRunStateBufferMemoryAddress = hostAbiGlobalAddress(prgrm, cxabi.CxAbiPackageCxHostAbiNameText, cxabi.CxAbiBufferMemoryNameText)
	state.CxAbiCxIrRunStateLlmTokenMemoryAddress = hostAbiGlobalAddress(prgrm, cxabi.CxAbiPackageLlmContextNameText, cxabi.CxAbiLlmTokenMemoryNameText)
}

// hostAbiGlobalAddress returns the address of a global of a host ABI package, 0 for
// a program that does not import the package.
func hostAbiGlobalAddress(prgrm *ast.CXProgram, packageNameText ast.CXNameText, globalNameText ast.CXNameText) uint32 {
	packageName, packageFound := prgrm.CXProgramNameFind(packageNameText)
	globalName, globalFound := prgrm.CXProgramNameFind(globalNameText)
	if !packageFound || !globalFound {
		return 0
	}
	hostAbiPackage, err := prgrm.PackageGet(packageName)
	if err != nil {
		return 0
	}
	global, err := hostAbiPackage.GlobalGet(prgrm, globalName)
	if err != nil {
		return 0
	}
	return uint32(global.OffsetGet(prgrm))
}
