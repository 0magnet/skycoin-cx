package core

import (
	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostoperatingsystem"
	// GCREACH: t3-cx-core-ast owns the heap and the GC roots. Only the host ABI
	// of the program is set here, see docs/GarbageCollector.md.
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// CxAbiProgramRunStateStartFon gives prgrm a host ABI of its own when it calls the
// library cx-host-abi, clock, random or one of the LLM. ProgramCxAbiHost executes
// it, or a live host, with files when the run enables the library file. A live host
// alone refuses the commands of the LLM.
func CxAbiProgramRunStateStartFon(prgrm *ast.CXProgram) {
	active := LibrariesActive(prgrm)
	llmActive := active[opcodetable.LibraryCodeLlmContext] || active[opcodetable.LibraryCodeLlmAsynchronous]
	if !active[opcodetable.LibraryCodeHostAbi] && !active[opcodetable.LibraryCodeClock] && !active[opcodetable.LibraryCodeRandom] && !llmActive && !prgrm.ProgramRandomSeeded {
		return
	}
	host := prgrm.ProgramCxAbiHost
	if host == nil {
		var fileProviderOf func() hostcommand.Provider
		if active[opcodetable.LibraryCodeFile] {
			fileProviderOf = prgrm.ProgramHostProviderOf
		}
		host = cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(fileProviderOf, nil)
	}
	prgrm.ProgramCxAbiProgramRunHostReference = cxabi.CxAbiProgramRunHostReferenceMakeFof(host)
	state := prgrm.ProgramCxAbiProgramRunHostReference.CxAbiProgramRunHostReferenceState
	state.CxAbiProgramRunStateBufferMemoryAddress = hostAbiGlobalAddress(prgrm, cxabi.CxAbiPackageCxHostAbiNameText, cxabi.CxAbiBufferMemoryNameText)
	state.CxAbiProgramRunStateLlmTokenMemoryAddress = hostAbiGlobalAddress(prgrm, cxabi.CxAbiPackageLlmContextNameText, cxabi.CxAbiLlmTokenMemoryNameText)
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
