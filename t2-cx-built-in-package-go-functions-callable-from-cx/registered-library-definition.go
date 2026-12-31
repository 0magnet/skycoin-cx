package extension

import (
	"fmt"
	"strings"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// RegisteredLibraryDefinition is what a binding module registers: its functions, the CX packages
// they belong to, and the --enable name that gates them.
type RegisteredLibraryDefinition struct {
	// RegisteredLibraryDefinitionName is the name --enable and --disable take. A library with a
	// name reaches the host, so a run calls its functions only when --enable
	// names it. "" makes them always callable, as sys/string is.
	RegisteredLibraryDefinitionName string
	// RegisteredLibraryDefinitionPackageRegister adds the CX packages and structs of the library
	// to each new program. Nil adds an empty package for each package the
	// function names start with.
	RegisteredLibraryDefinitionPackageRegister func(prgrm *ast.CXProgram)
	// RegisteredLibraryDefinitionRunEnd runs after each run of a program that calls a registered
	// function and takes turns, so a library with one state for the process
	// gives back what the program left open. It may be nil.
	RegisteredLibraryDefinitionRunEnd func()
	// RegisteredLibraryDefinitionProgramRunEnd runs after each run of a program that calls a
	// registered function, with that program, the prgrm its RegisteredFunctionDefinitionRun calls
	// got, so the library gives back what that program left open, such as its
	// screen. Programs that end at once call it at once. It may be nil.
	RegisteredLibraryDefinitionProgramRunEnd func(prgrm *ast.CXProgram)
	// RegisteredLibraryDefinitionProgramsConcurrent lets the programs that call the library run
	// at the same time in one process. The library then keeps its state per
	// prgrm, takes calls from several goroutines, and uses
	// RegisteredLibraryDefinitionProgramRunEnd in place of RegisteredLibraryDefinitionRunEnd. Without it programs that
	// call registered functions take turns.
	RegisteredLibraryDefinitionProgramsConcurrent bool
	RegisteredLibraryDefinitionFunctions          []RegisteredFunctionDefinition
}

// LibraryRegisterFon registers library before any program compiles, and
// returns the problem when a name is taken or a type is unknown. A run under
// --executor=auto runs a program on the old loop when a function it calls has
// no vm form. No cx build core and no native executable runs a registered
// function.
func LibraryRegisterFon(library RegisteredLibraryDefinition) error {
	if library.RegisteredLibraryDefinitionProgramsConcurrent && library.RegisteredLibraryDefinitionRunEnd != nil {
		return fmt.Errorf("library %q runs its programs at once and has a LibraryRunEnd, which names no program", library.RegisteredLibraryDefinitionName)
	}
	libraryRow := -1
	if library.RegisteredLibraryDefinitionName != "" {
		libraryName := syspackages.PackageLibraryName(library.RegisteredLibraryDefinitionName)
		if _, builtIn := opcodetable.LibraryByName(libraryName); builtIn || ast.ExtensionLibraryByName(libraryName) >= 0 {
			return fmt.Errorf("library %s is already registered", library.RegisteredLibraryDefinitionName)
		}
		libraryRow = len(ast.ExtensionLibraries)
	}
	functions := make([]ast.ExtensionFunction, 0, len(library.RegisteredLibraryDefinitionFunctions))
	var packageNames []syspackages.PackageName
	for _, function := range library.RegisteredLibraryDefinitionFunctions {
		packageName, _, found := strings.Cut(function.RegisteredFunctionDefinitionName, ".")
		if !found || packageName == "" {
			return fmt.Errorf("function %q is not package.Function", function.RegisteredFunctionDefinitionName)
		}
		builtinName := opcodetable.CXBuiltinName(function.RegisteredFunctionDefinitionName)
		if _, taken := ast.NativeNames.NativeNameIndexText(builtinName); taken {
			return fmt.Errorf("function %s is already a built-in or registered", function.RegisteredFunctionDefinitionName)
		}
		if function.RegisteredFunctionDefinitionRun == nil {
			return fmt.Errorf("function %s has no handler", function.RegisteredFunctionDefinitionName)
		}
		inputs, err := parametersParse(function.RegisteredFunctionDefinitionInputs)
		if err != nil {
			return fmt.Errorf("function %s inputs: %w", function.RegisteredFunctionDefinitionName, err)
		}
		outputs, err := parametersParse(function.RegisteredFunctionDefinitionOutputs)
		if err != nil {
			return fmt.Errorf("function %s outputs: %w", function.RegisteredFunctionDefinitionName, err)
		}
		functions = append(functions, ast.ExtensionFunction{
			ExtensionFunctionName:               builtinName,
			ExtensionFunctionNameBytes:          []byte(builtinName),
			ExtensionFunctionLibrary:            libraryRow,
			ExtensionFunctionInputs:             inputs,
			ExtensionFunctionOutputs:            outputs,
			ExtensionFunctionRun:                function.RegisteredFunctionDefinitionRun,
			ExtensionFunctionVmRun:              function.RegisteredFunctionDefinitionVmRun,
			ExtensionFunctionProgramsConcurrent: library.RegisteredLibraryDefinitionProgramsConcurrent,
		})
		if !packageNameListed(packageNames, syspackages.PackageName(packageName)) {
			packageNames = append(packageNames, syspackages.PackageName(packageName))
		}
	}
	if libraryRow >= 0 {
		ast.ExtensionLibraries = append(ast.ExtensionLibraries, ast.ExtensionLibrary{ExtensionLibraryName: syspackages.PackageLibraryName(library.RegisteredLibraryDefinitionName)})
	}
	for _, function := range functions {
		ast.NativeNames.NativeNameIndexAdd(ast.ExtensionFunctionCodeFirst+len(ast.ExtensionFunctions), function.ExtensionFunctionName)
		ast.ExtensionFunctions = append(ast.ExtensionFunctions, function)
	}
	for _, packageName := range packageNames {
		if !syspackages.PackageDefault(packageName) {
			syspackages.DefaultPackages = append(syspackages.DefaultPackages, packageName)
		}
	}
	packageRegister := library.RegisteredLibraryDefinitionPackageRegister
	if packageRegister == nil {
		packageRegister = func(prgrm *ast.CXProgram) {
			for _, packageName := range packageNames {
				PackageRegister(prgrm, packageName)
			}
		}
	}
	ast.ExtensionPackageRegisters = append(ast.ExtensionPackageRegisters, packageRegister)
	if library.RegisteredLibraryDefinitionProgramRunEnd != nil {
		ast.ExtensionProgramRunEnds = append(ast.ExtensionProgramRunEnds, library.RegisteredLibraryDefinitionProgramRunEnd)
	}
	if library.RegisteredLibraryDefinitionRunEnd != nil {
		ast.ExtensionRunEnds = append(ast.ExtensionRunEnds, library.RegisteredLibraryDefinitionRunEnd)
	}
	return nil
}
