package opcodetable

import (
	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
)

// LibraryDefinition is one row of LibraryTable. LibraryDefinitionEnabledDefault enables the
// library unless --disable names it, and LibraryDefinitionInEveryCxRuntimeExecutable links it into
// every cx build core with no cxcorelibrary tag.
type LibraryDefinition struct {
	LibraryDefinitionCode                       int
	LibraryDefinitionName                       syspackages.PackageLibraryName
	LibraryDefinitionVersionAdded               int64
	LibraryDefinitionEnabledDefault             bool
	LibraryDefinitionInEveryCxRuntimeExecutable bool
}

// LibraryByName returns the library named libraryName.
func LibraryByName(libraryName syspackages.PackageLibraryName) (LibraryDefinition, bool) {
	for _, library := range LibraryTable {
		if library.LibraryDefinitionName == libraryName {
			return library, true
		}
	}
	return LibraryDefinition{}, false
}

// LibraryNameOf returns the name of library libraryCode, "" when there is none.
func LibraryNameOf(libraryCode int) syspackages.PackageLibraryName {
	for _, library := range LibraryTable {
		if library.LibraryDefinitionCode == libraryCode {
			return library.LibraryDefinitionName
		}
	}
	return ""
}

// LibraryFunctionLiveByName returns the live function named builtinName of
// library.
func LibraryFunctionLiveByName(library int, builtinName CXBuiltinName) (LibraryFunctionLifecycle, bool) {
	for _, row := range LibraryFunctionLifecycleTable {
		if row.LibraryCode == library && row.BuiltinName == builtinName && row.VersionDeprecated == 0 {
			return row, true
		}
	}
	return LibraryFunctionLifecycle{}, false
}

// LibraryFunctionLiveByCode returns the live function functionCode of library.
func LibraryFunctionLiveByCode(library int, functionCode int) (LibraryFunctionLifecycle, bool) {
	for _, row := range LibraryFunctionLifecycleTable {
		if row.LibraryCode == library && row.FunctionCode == functionCode && row.VersionDeprecated == 0 {
			return row, true
		}
	}
	return LibraryFunctionLifecycle{}, false
}

// LibraryFunctionLiveNameBytes returns the name of the live function functionCode
// of library without building a string, nil when there is none. The caller
// must not write to it.
func LibraryFunctionLiveNameBytes(library int, functionCode int) []byte {
	for i := range LibraryFunctionLifecycleTable {
		row := &LibraryFunctionLifecycleTable[i]
		if row.LibraryCode == library && row.FunctionCode == functionCode && row.VersionDeprecated == 0 {
			return libraryFunctionLifecycleNames[i]
		}
	}
	return nil
}

// LibraryInEveryCxRuntimeExecutableCheckFof reports whether every cx build core links library
// libraryCode, so no core is named after it.
func LibraryInEveryCxRuntimeExecutableCheckFof(libraryCode int) bool {
	return libraryCode > 0 && libraryCode < LibraryCount && LibraryTable[libraryCode-1].LibraryDefinitionInEveryCxRuntimeExecutable
}
