package embedding

import (
	"bytes"
	"slices"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	compileropcodes "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-compiler-opcodes"
)

// compilerPackagesRead gives parse the packages prgrm declares after its
// first builtinPackages, their functions and structs in name order without
// methods and *init, and the type table of their declarations when the
// program has no errors.
func compilerPackagesRead(prgrm *ast.CXProgram, builtinPackages int, parse *compileropcodes.CompilerParse) {
	var structs []*ast.CXStruct
	var functions []*ast.CXFunction
	for index := builtinPackages; index < len(prgrm.CXPackages); index++ {
		pkg := &prgrm.CXPackages[index]
		read := compileropcodes.CompilerPackage{CompilerPackageName: []byte(prgrm.CXProgramNameText(pkg.NameGid))}
		functionNames := make([]ast.CXNameText, 0, len(pkg.Functions))
		functionsByName := map[ast.CXNameText]*ast.CXFunction{}
		for functionNameGid, gid := range pkg.Functions {
			text := prgrm.CXProgramNameText(functionNameGid)
			fn := prgrm.CxIrState.CxIrStateFunctionGetOrNil(gid)
			if fn == nil || bytes.IndexByte(prgrm.CXProgramNameBytes(functionNameGid), '.') >= 0 || text != "" && text[0] == '*' {
				continue
			}
			functionNames = append(functionNames, text)
			functionsByName[text] = fn
		}
		slices.Sort(functionNames)
		for _, functionName := range functionNames {
			read.CompilerPackageFunctions = append(read.CompilerPackageFunctions, int32(len(functions)))
			functions = append(functions, functionsByName[functionName])
		}
		structNames := make([]ast.CXNameText, 0, len(pkg.Structs))
		structsByName := map[ast.CXNameText]*ast.CXStruct{}
		for structNameGid, structIndex := range pkg.Structs {
			text := prgrm.CXProgramNameText(structNameGid)
			structNames = append(structNames, text)
			structsByName[text] = &prgrm.CXStructs[structIndex]
		}
		slices.Sort(structNames)
		for _, structName := range structNames {
			read.CompilerPackageStructs = append(read.CompilerPackageStructs, int32(len(structs)))
			structs = append(structs, structsByName[structName])
		}
		if pkg.Globals != nil {
			for _, field := range pkg.Globals.Fields {
				read.CompilerPackageGlobals = append(read.CompilerPackageGlobals, []byte(prgrm.CXProgramNameText(prgrm.CXTypeSignatureFromArrayGet(field).NameGid)))
			}
		}
		parse.CompilerParsePackages = append(parse.CompilerParsePackages, read)
	}
	if len(parse.CompilerParseErrors) > 0 {
		return
	}
	table, structTypes, functionRecords := ast.ReflectTableDeclarationsBuild(prgrm, structs, functions)
	for i := range parse.CompilerParsePackages {
		read := &parse.CompilerParsePackages[i]
		for j, ordinal := range read.CompilerPackageStructs {
			read.CompilerPackageStructs[j] = structTypes[ordinal]
		}
		for j, ordinal := range read.CompilerPackageFunctions {
			read.CompilerPackageFunctions[j] = functionRecords[ordinal]
		}
	}
	parse.CompilerParseTypes = table
}
