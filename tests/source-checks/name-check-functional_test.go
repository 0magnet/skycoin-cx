package sourcechecks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureRepositoryWrite writes files, keyed by slash separated relative
// path, into a new repository directory and returns its path.
func fixtureRepositoryWrite(test *testing.T, files map[string]string) string {
	test.Helper()
	repositoryPath := filepath.Join(test.TempDir(), "fixture")
	for relativePath, content := range files {
		fullPath := filepath.Join(repositoryPath, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
			test.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			test.Fatal(err)
		}
	}
	return repositoryPath
}

// namesCheckOutput checks the names of a repository against an allowlist and
// returns whether it is clean and the report.
func namesCheckOutput(test *testing.T, repositoryPath, allowlistPath string) (bool, string) {
	test.Helper()
	var report strings.Builder
	clean, err := namesCheck(repositoryPath, allowlistPath, &report)
	if err != nil {
		test.Fatal(err)
	}
	return clean, report.String()
}

const fixtureCheckGo = `package demo

// Widget holds the names of rule R6 and the generic name of AGENTS.md.
type Widget struct {
	LabelString         string
	LabelText           string
	OwnerId             string
	OwnerIdentifier     string
	Timeout             int
	TimeoutMilliseconds int
	Size                int
	SizeBytes           int
	ElementNumber       int
	ElementCount        int
}

// Get says nothing about what it gets.
func Get() {}

// WidgetLabelStringFormat ends with its verb, so R6 does not apply to it.
func WidgetLabelStringFormat() {}

// WidgetLabelStringFormatFof has the end of a file name.
func WidgetLabelStringFormatFof() {}

// WidgetLabelReadFof is a method with the end of a file name.
func (widget Widget) widgetLabelReadFof() {}
`

func TestFunctionalNamesCheckRepresentationAndGenericName(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{"t0-cx-built-in-package-demo/demo.go": fixtureCheckGo})
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	if err := os.WriteFile(allowlistPath, []byte("# empty\n"), 0o600); err != nil {
		test.Fatal(err)
	}
	clean, output := namesCheckOutput(test, repositoryPath, allowlistPath)
	want := `name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|field|Widget|ElementNumber  (representation number, R6 takes Count or Index)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|field|Widget|LabelString  (representation string, R6 takes Text)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|field|Widget|OwnerId  (representation id, R6 takes Identifier)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|field|Widget|Size  (representation size, R6 takes Count or Bytes)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|field|Widget|Timeout  (representation timeout, R6 takes a unit, Seconds or Milliseconds)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|function||Get  (generic name Get)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|function||WidgetLabelStringFormatFof  (Fof and Fon are ends of file names, C7)
name breaks the Naming section of AGENTS.md, rename it: t0-cx-built-in-package-demo/demo.go|method|Widget|widgetLabelReadFof  (Fof and Fon are ends of file names, C7)
0 allowlisted names
`
	if clean || output != want {
		test.Errorf("clean %t, output\n%s\nwant findings\n%s", clean, output, want)
	}
}

// fixtureFindingFiles hold a name for each finding of the check and
// names it accepts, keyed by relative path.
var fixtureFindingFiles = map[string]string{
	"t3-cx-terminal-program-cx-command-line/program-run.go": `package main

func main() {}
`,
	"t1-cx-runtime-gc/gc.go": `package gc

// GCState repeats the package name.
type GCState struct{}
`,
	"t1-cx-compiler-program-names-stored-once/pool.go": `package namePool

// Pool holds strings.
type Pool struct{}
`,
	"t3-ast/node.go": `package ast

// Node is a node.
type Node struct{}
`,
	"t1-cx-compiler-program-syntax-tree/ast.go": `package ast

// CXProgram holds a program.
type CXProgram struct{ b int }

// Lexer reads tokens.
type Lexer struct{}

// Error is the method of the error interface.
func (lexer Lexer) Error() string { return "" }

// WriteString is the method of io.StringWriter.
func (lexer Lexer) WriteString(text string) (int, error) { return len(text), nil }

// AstToken is a method, so it may start with the package name.
func (lexer Lexer) AstToken() {}

var _leading = 1

// GetCXAtomicOp leads with its verb.
func (program *CXProgram) GetCXAtomicOp() {}

// CXAtomicOpGet ends with its verb.
func (program *CXProgram) CXAtomicOpGet() {}

// OBJECT_HEADER_SIZE has underscores.
const OBJECT_HEADER_SIZE = 8

// CONST_GL_INFO_LOG has underscores.
const CONST_GL_INFO_LOG = 1

func exprLine() {}

// IsTypeStruct has an is prefix.
func IsTypeStruct() {}

// IsOpen is allowlisted.
func IsOpen() {}

// SymbolTable is a whole name.
func SymbolTable() {}

// HTTPServerID splits acronyms.
func HTTPServerID() {}

// Set_i8 has an underscore.
func Set_i8() {}

// Run declares locals.
func Run(prgrm int) {
	outputSliceData := 1
	b := 2
	replyMessage := 3
	value := 4
	valueStr := 5
	ConstantValue := 6
	FunctionResult := 7
	ObjectDef := 8
	fieldName := 9
	index := 10
	nameText := 11
	tool := 12
	Result := 13
	hasSlash := 14
	isThereDeclPointer := 15
	island := 16
	Hash := 17
	metadata := 18
	netUDPOpen := 19
	ImageDataStart := 20
	utf8Data := 21
	has := 22
	_, _ = utf8Data, has
	_, _, _, _, _, _, _, _, _, _ = outputSliceData, b, replyMessage, value, valueStr, ConstantValue, FunctionResult, ObjectDef, fieldName, index
	_, _, _, _, _, _, _, _, _, _ = nameText, tool, Result, hasSlash, isThereDeclPointer, island, Hash, metadata, netUDPOpen, ImageDataStart
}
`,
	"t1-cx-compiler-program-syntax-tree/ast_test.go": `package ast

import "testing"

func TestFunctionalRun(t *testing.T) {
	tmp := 1
	_ = tmp
}
`,
	"t4-cx-misc-thing/thing.go": `package thing

// Thing is vague.
type Thing struct{}
`,
	"t2-cx-compiler-astapi/argument-add_test.go": `package astapi_test

import "testing"

func TestFunctionalArguments(t *testing.T) {}
`,
}

func TestFunctionalNamesCheckFindings(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, fixtureFindingFiles)
	allowlistPath := filepath.Join(test.TempDir(), "allowlist.txt")
	allowlist := "t1-cx-compiler-program-syntax-tree/ast.go|function||IsOpen\nt1-cx-compiler-program-syntax-tree/ast.go|function||isGone\n"
	if err := os.WriteFile(allowlistPath, []byte(allowlist), 0o600); err != nil {
		test.Fatal(err)
	}
	clean, output := namesCheckOutput(test, repositoryPath, allowlistPath)
	output = strings.ReplaceAll(output, allowlistPath, "ALLOWLIST")
	want := `name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-names-stored-once|directory||t1-cx-compiler-program-names-stored-once  (package clause namePool is not lower case letters and digits)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|constant||CONST_GL_INFO_LOG  (vague word info)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|constant||OBJECT_HEADER_SIZE  (underscore, not Java type name style)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|field|CXProgram|b  (single letter)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|function||IsTypeStruct  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|function||Set_i8  (underscore, not Java type name style)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|function||exprLine  (abbreviation expr)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|ImageDataStart  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|Result  (unqualified result)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|hasSlash  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|isThereDeclPointer  (is/has prefix)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|nameText  (unqualified name)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|outputSliceData  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|replyMessage  (vague word message)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|tool  (unqualified tool)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|utf8Data  (vague word data)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|value  (unqualified value)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|local_variable|Run|valueStr  (unqualified value)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-compiler-program-syntax-tree/ast.go|method|CXProgram|GetCXAtomicOp  (verb first, the subject leads)
name breaks the Naming section of AGENTS.md, rename it: t1-cx-runtime-gc/gc.go|struct||GCState  (repeats the package name)
name breaks the Naming section of AGENTS.md, rename it: t3-ast|directory||t3-ast  (directory not t<N>-cx-<system>-<subject>)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing/thing.go|struct||Thing  (vague word thing)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing|directory||t4-cx-misc-thing  (directory not t<N>-cx-<system>-<subject>)
name breaks the Naming section of AGENTS.md, rename it: t4-cx-misc-thing|package||thing  (vague word thing)
fixed, remove from ALLOWLIST: t1-cx-compiler-program-syntax-tree/ast.go|function||isGone
2 allowlisted names
`
	if clean || output != want {
		test.Errorf("clean %t, output\n%s\nwant findings\n%s", clean, output, want)
	}
}

// fixtureDeclarationsGo declares a name of each kind that the walk records.
const fixtureDeclarationsGo = `package demo

import alias "strings"

type Color int

const (
	ColorRed Color = iota
	ColorBlue
)

type Shape interface{ Area() float64 }

type Box struct {
	Shape
	Width  float64
	render func()
}

var handler = func(input int) { doubled := input * 2; _ = doubled }

func (b Box) Area() (area float64) {
outer:
	for index, value := range []int{1} {
		if index > 0 {
			break outer
		}
		_, _ = index, value
	}
	return b.Width
}
`

func TestFunctionalNamesDeclarations(test *testing.T) {
	repositoryPath := fixtureRepositoryWrite(test, map[string]string{"t0-cx-built-in-package-demo/demo.go": fixtureDeclarationsGo})
	rows, err := RepositoryNames(repositoryPath)
	if err != nil {
		test.Fatal(err)
	}
	NameRowsSort(rows)
	var declarations strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&declarations, "%d:%d %s %s %q exported=%t\n", row.NameRowLine, row.NameRowColumn, row.NameRowDeclaredName, row.NameRowDeclarationType, row.NameRowParent, row.NameRowExported)
	}
	want := `1:9 demo package "" exported=false
3:8 alias import_alias "" exported=false
3:14 strings import "" exported=false
5:6 Color enum "" exported=true
8:2 ColorRed enum_value "" exported=true
9:2 ColorBlue enum_value "" exported=true
12:6 Shape interface "" exported=true
12:23 Area interface_method "Shape" exported=true
14:6 Box struct "" exported=true
15:2 Shape embedded_field "Box" exported=true
16:2 Width field "Box" exported=true
17:2 render function_field "Box" exported=false
20:5 handler function_variable "" exported=false
20:20 input parameter "handler" exported=false
20:33 doubled local_variable "handler" exported=false
22:7 b receiver "Box.Area" exported=false
22:14 Area method "Box" exported=true
22:22 area result "Box.Area" exported=false
23:1 outer label "Box.Area" exported=false
24:6 index loop_variable "Box.Area" exported=false
24:13 value loop_variable "Box.Area" exported=false
`
	if declarations.String() != want {
		test.Errorf("declarations\n%s\nwant\n%s", declarations.String(), want)
	}
}
