package sourcechecks

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

// OpcodeTableFile holds OpcodeLifecycleTable, the CX opcode names.
const OpcodeTableFile NameFilePathText = "t1-cx-compiler-opcode-table/opcode-lifecycle-table.go"

// LibraryFunctionTableFile holds LibraryFunctionLifecycleTable, the CX functions called by library
// and function number, such as osproc.CommandExecuteWithJoinedOutput.
const LibraryFunctionTableFile NameFilePathText = "t1-cx-compiler-opcode-table/library-table.go"

// OpcodeNames records every CX function name of OpcodeLifecycleTable and of
// LibraryFunctionLifecycleTable.
func OpcodeNames(repository NameRepositoryName, root string) ([]NameRow, error) {
	opcodeRows, err := opcodeTableNamesRead(repository, root, OpcodeTableFile, "OpcodeLifecycleTable", 1)
	if err != nil {
		return nil, err
	}
	functionRows, err := opcodeTableNamesRead(repository, root, LibraryFunctionTableFile, "LibraryFunctionLifecycleTable", 2)
	return append(opcodeRows, functionRows...), err
}

// opcodeTableNamesRead reads the names of a table whose rows have the name in column nameIndex
// and the deprecated version two columns later. A version that is not 0 gives the kind opcode_deprecated.
func opcodeTableNamesRead(repository NameRepositoryName, root string, tableFile NameFilePathText, tableName string, nameIndex int) ([]NameRow, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, filepath.Join(root, filepath.FromSlash(string(tableFile))), nil, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []NameRow
	ast.Inspect(parsed, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != tableName || len(spec.Values) != 1 {
			return true
		}
		table, ok := spec.Values[0].(*ast.CompositeLit)
		if !ok {
			return false
		}
		for _, element := range table.Elts {
			entry, ok := element.(*ast.CompositeLit)
			if !ok || len(entry.Elts) < nameIndex+3 {
				continue
			}
			literal, ok := entry.Elts[nameIndex].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				continue
			}
			opcodeName, err := strconv.Unquote(literal.Value)
			if err != nil {
				continue
			}
			namespace := NamePackageName("builtin")
			if dot := strings.LastIndex(opcodeName, "."); dot > 0 {
				namespace = NamePackageName(opcodeName[:dot])
			}
			kind := NameDeclarationTypeName("opcode")
			if deprecated, ok := entry.Elts[nameIndex+2].(*ast.BasicLit); !ok || deprecated.Value != "0" {
				kind = "opcode_deprecated"
			}
			position := fileSet.Position(literal.Pos())
			rows = append(rows, NameRow{NameRowRepository: repository, NameRowLanguage: NameLanguageCX, NameRowPackage: namespace, NameRowFile: tableFile, NameRowLine: position.Line, NameRowColumn: position.Column, NameRowDeclaredName: NameDeclaredIdentifier(opcodeName), NameRowDeclarationType: kind, NameRowExported: true})
		}
		return false
	})
	return rows, nil
}
