package parsing

import (
	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// hostAbiGlobalsDeclare declares the memory of each host ABI that packages import.
func hostAbiGlobalsDeclare(compileState *astbuild.CxCompileState, packages []*ast.CXPackage) {
	hostAbiGlobalDeclare(compileState, packages, cxabi.CxAbiPackageCxHostAbiNameText, cxabi.CxAbiBufferMemoryNameText, valuetypes.CxTypeCodeUi8, cxabi.CxAbiBufferMemorySizeBytes)
	hostAbiGlobalDeclare(compileState, packages, cxabi.CxAbiPackageLlmContextNameText, cxabi.CxAbiLlmTokenMemoryNameText, valuetypes.CxTypeCodeI32, cxabi.CxAbiLlmTokenMemoryTokenCount)
}

// hostAbiGlobalDeclare declares the array globalNameText once one of packages
// imports the package, so no other program pays for its memory.
func hostAbiGlobalDeclare(compileState *astbuild.CxCompileState, packages []*ast.CXPackage, packageNameText ast.CXNameText, globalNameText ast.CXNameText, elementType valuetypes.CxTypeCode, elementCount valuetypes.CxMemoryAddress) {
	prgrm := compileState.CxCompileStateAst
	packageName, found := prgrm.CXProgramNameFind(packageNameText)
	if !found {
		return
	}
	imported := false
	for _, pkg := range packages {
		if _, imports := pkg.Imports[packageName]; imports {
			imported = true
		}
	}
	hostAbiPackage, err := prgrm.PackageGet(packageName)
	if !imported || err != nil {
		return
	}
	globalName := prgrm.CXProgramNameIntern(globalNameText)
	if _, err := hostAbiPackage.GlobalGet(prgrm, globalName); err == nil {
		return
	}
	_, declarator := ast.ArgumentMake(prgrm, globalName, ast.SourceFileGidNil, -1)
	declarator.TypeSet(valuetypes.CxTypeCodeUndefined)
	declarator.Package = ast.CXPackageIndex(hostAbiPackage.Index)
	_, specifiers := ast.ArgumentMake(prgrm, globalName, ast.SourceFileGidNil, -1)
	specifiers.TypeSet(elementType)
	specifiers = astbuild.DeclarationSpecifiers(specifiers, []valuetypes.CxMemoryAddress{0}, opcodetable.DeclarationBasic)
	specifiers = astbuild.DeclarationSpecifiers(specifiers, []valuetypes.CxMemoryAddress{elementCount}, opcodetable.DeclarationArray)
	astbuild.GlobalInPackageDeclare(compileState, hostAbiPackage, declarator, specifiers, nil, false)
}
