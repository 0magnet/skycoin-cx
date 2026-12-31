package opcodetable

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// opcodeGroupByGoPackage is the group of the opcodes whose handler is in a Go package.
var opcodeGroupByGoPackage = map[string]OpcodeGroup{
	"opcodes":          OpcodeGroupCxLanguage,
	"printer":          OpcodeGroupCxLanguage,
	"regexp":           OpcodeGroupRegexp,
	"graphics":         OpcodeGroupCxfx,
	"cipher":           OpcodeGroupCipher,
	"netopcodes":       OpcodeGroupNet,
	"fileopcodes":      OpcodeGroupFile,
	"reflectopcodes":   OpcodeGroupReflect,
	"serializeopcodes": OpcodeGroupSerialize,
	"metaopcodes":      OpcodeGroupMeta,
	"cxiropcodes":      OpcodeGroupCxir,
	"compileropcodes":  OpcodeGroupCompiler,
	"cxabiopcodes":     OpcodeGroupHostAbi,
}

// opcodeDispatchFiles are the files with the switch of each group.
var opcodeDispatchFiles = []struct {
	group OpcodeGroup
	path  string
}{
	{OpcodeGroupCxLanguage, "t2-cx-built-in-package-registration-of-minimum-packages/core-opcode-dispatch.go"},
	{OpcodeGroupOsWithoutFiles, "t2-cx-built-in-package-registration-of-minimum-packages/core-opcode-dispatch-os-core.go"},
	{OpcodeGroupRegexp, "t2-cx-built-in-package-registration-of-minimum-packages/core-opcode-dispatch-regexp.go"},
	{OpcodeGroupTerminal, "t2-cx-built-in-package-registration-of-minimum-packages/core-opcode-dispatch-terminal.go"},
	{OpcodeGroupCxfx, "t2-cx-built-in-package-graphics-and-sound-opcodes/cxfx-opcode-dispatch.go"},
	{OpcodeGroupCxfx, "t2-cx-built-in-package-graphics-and-sound-opcodes/cxfx-opcode-dispatch-webgl.go"},
	{OpcodeGroupCipher, "t2-cx-built-in-package-cipher-opcodes/cipher-opcode-dispatch.go"},
	{OpcodeGroupNet, "t2-cx-built-in-package-net-opcodes/net-opcode-dispatch.go"},
	{OpcodeGroupFile, "t2-cx-built-in-package-os-file-and-osproc-opcodes/file-opcode-dispatch.go"},
	{OpcodeGroupOsproc, "t2-cx-built-in-package-os-file-and-osproc-opcodes/osproc-opcode-dispatch.go"},
	{OpcodeGroupReflect, "t2-cx-built-in-package-reflect-opcodes/reflect-opcode-dispatch.go"},
	{OpcodeGroupSerialize, "t2-cx-built-in-package-serialize-opcodes/serialize-opcode-dispatch.go"},
	{OpcodeGroupMeta, "t2-cx-built-in-package-meta-opcodes/meta-opcode-dispatch.go"},
	{OpcodeGroupCxir, "t2-cx-built-in-package-cxir-opcodes/cxir-opcode-dispatch.go"},
	{OpcodeGroupCompiler, "t2-cx-built-in-package-compiler-opcodes/compiler-opcode-dispatch.go"},
	{OpcodeGroupHostAbi, "t2-cx-built-in-package-cx-host-abi-opcodes/cx-abi-opcode-dispatch.go"},
}

// libraryDispatchFiles are the files with the switch of each library.
var libraryDispatchFiles = map[int]string{
	LibraryCodeOsproc:  "t2-cx-built-in-package-os-file-and-osproc-opcodes/library-osproc-dispatch.go",
	LibraryCodeCxshell: "t2-cx-built-in-package-registration-of-all-packages/library-cxshell-dispatch.go",
}

// opcodeGroupOfCoreHandler returns the group of a handler of t2-cx-built-in-package-registration-of-minimum-packages, which has the
// time opcodes and the end of a run beside the terminal opcodes.
func opcodeGroupOfCoreHandler(function string) OpcodeGroup {
	if strings.HasPrefix(function, "OpTime") || function == "OpOsProgramExitWithCode" {
		return OpcodeGroupOsWithoutFiles
	}
	return OpcodeGroupTerminal
}

// definitionGroup returns the group of the handler of row, false when its package has
// none. The osproc opcodes share the package of the file library (decision D170).
func definitionGroup(row OpcodeDefinition) (OpcodeGroup, bool) {
	packageName, function, _ := strings.Cut(string(row.GoFunction), ".")
	if packageName == "minimumpackages" {
		return opcodeGroupOfCoreHandler(function), true
	}
	group, known := opcodeGroupByGoPackage[packageName]
	if group == OpcodeGroupFile && OpcodeOsprocOf(row.Code) {
		group = OpcodeGroupOsproc
	}
	return group, known
}

// inlineTypeNames is the name part of the read and write functions of each type an
// inline call takes, as in valuetypes.I32Read.
var inlineTypeNames = map[string]string{"bool": "Bool", "i32": "I32", "ui32": "UI32", "f32": "F32", "f64": "F64"}

var inlineOperand = regexp.MustCompile(`%([0-9]+)`)

// dispatchCaseBody returns the statement that the case of a handler in file has. A call
// with %N operands is made inline.
func dispatchCaseBody(file *ast.File, goFunction DefinitionGoFunctionText, inputs DefinitionParameterTypesText, outputs DefinitionParameterTypesText) (string, error) {
	packageName, function, found := strings.Cut(string(goFunction), ".")
	if !found || function == "" {
		return "", fmt.Errorf("%q is not a package and a function", goFunction)
	}
	if !strings.Contains(function, "(") {
		if !ast.IsExported(function) {
			return "", fmt.Errorf("%q is not exported", goFunction)
		}
		if packageName != file.Name.Name {
			function = packageName + "." + function
		}
		return function + "(prgrm, inputs, outputs)", nil
	}
	inputTypes, outputTypes := strings.Fields(string(inputs)), strings.Fields(string(outputs))
	var err error
	call := inlineOperand.ReplaceAllStringFunc(function, func(operand string) string {
		index, numberErr := strconv.Atoi(operand[1:])
		if numberErr != nil || index >= len(inputTypes) || inlineTypeNames[inputTypes[index]] == "" {
			err = fmt.Errorf("the inline operand %s of %q is no atomic input", operand, goFunction)
			return operand
		}
		return fmt.Sprintf("valuetypes.%sRead(prgrm.Memory, inputs[%d].Offset)", inlineTypeNames[inputTypes[index]], index)
	})
	if err != nil || len(outputTypes) == 0 {
		return call, err
	}
	if len(outputTypes) != 1 || inlineTypeNames[outputTypes[0]] == "" {
		return "", fmt.Errorf("the inline call %q writes at most one atomic output", goFunction)
	}
	return fmt.Sprintf("valuetypes.%sWrite(prgrm.Memory, outputs[0].Offset, %s)", inlineTypeNames[outputTypes[0]], call), nil
}

// goSourceText prints node the way gofmt does.
func goSourceText(t *testing.T, node any) string {
	t.Helper()
	var text bytes.Buffer
	if err := printer.Fprint(&text, token.NewFileSet(), node); err != nil {
		t.Fatal(err)
	}
	return text.String()
}

// dispatchCasesRead returns the parsed file at path and the statement of each number of
// its one switch.
func dispatchCasesRead(t *testing.T, path string) (*ast.File, map[int]string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", filepath.FromSlash(path)), nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[int]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		clause, ok := node.(*ast.CaseClause)
		if !ok {
			return true
		}
		for _, expression := range clause.List {
			number, err := strconv.Atoi(goSourceText(t, expression))
			if err != nil || len(clause.Body) != 1 {
				t.Errorf("%s: a case is not a number with one statement", path)
				continue
			}
			cases[number] = goSourceText(t, clause.Body[0])
		}
		return true
	})
	return file, cases
}

// dispatchCasesCheck compares the cases of the switch at path with the wanted ones.
func dispatchCasesCheck(t *testing.T, path string, got map[int]string, want map[int]string) {
	t.Helper()
	for number, body := range want {
		if got[number] != body {
			t.Errorf("%s: case %d is %q, it should be %q", path, number, got[number], body)
		}
	}
	for number, body := range got {
		if _, found := want[number]; !found {
			t.Errorf("%s: case %d with %q has no definition row", path, number, body)
		}
	}
}

// The switch of the core has a case of its own for the groups in files with a build tag.
func TestFunctionalOpcodeDispatchMatchesDefinitions(t *testing.T) {
	coreGroupFunctions := map[OpcodeGroup]string{
		OpcodeGroupOsWithoutFiles: "coreOpcodeDispatchOsCore",
		OpcodeGroupRegexp:         "coreOpcodeDispatchRegexp",
		OpcodeGroupTerminal:       "coreOpcodeDispatchTerminal",
	}
	groupsWithFile := map[OpcodeGroup]bool{}
	for _, dispatchFile := range opcodeDispatchFiles {
		groupsWithFile[dispatchFile.group] = true
		file, got := dispatchCasesRead(t, dispatchFile.path)
		want := map[int]string{}
		for _, row := range OpcodeDefinitionTable {
			group, _ := definitionGroup(row)
			if row.GoFunction == "" {
				continue
			}
			if group == dispatchFile.group {
				body, err := dispatchCaseBody(file, row.GoFunction, row.Inputs, row.Outputs)
				if err != nil {
					t.Errorf("opcode %d %s: %v", row.Code, row.BuiltinName, err)
				}
				want[row.Code] = body
			} else if function := coreGroupFunctions[group]; dispatchFile.group == OpcodeGroupCxLanguage && function != "" {
				want[row.Code] = "return " + function + "(prgrm, code, inputs, outputs)"
			}
		}
		dispatchCasesCheck(t, dispatchFile.path, got, want)
	}
	for packageName, group := range opcodeGroupByGoPackage {
		if !groupsWithFile[group] {
			t.Errorf("the group of package %s has no file in opcodeDispatchFiles", packageName)
		}
	}
}

func TestFunctionalLibraryDispatchMatchesDefinitions(t *testing.T) {
	for _, row := range LibraryFunctionDefinitionTable {
		if libraryDispatchFiles[row.LibraryCode] == "" {
			t.Errorf("library %d has no file in libraryDispatchFiles", row.LibraryCode)
		}
	}
	for library, path := range libraryDispatchFiles {
		file, got := dispatchCasesRead(t, path)
		want := map[int]string{}
		for _, row := range LibraryFunctionDefinitionTable {
			if row.LibraryCode != library {
				continue
			}
			body, err := dispatchCaseBody(file, row.GoFunction, row.Inputs, row.Outputs)
			if err != nil {
				t.Errorf("library function %d %d: %v", row.LibraryCode, row.FunctionCode, err)
			}
			want[row.FunctionCode] = body
		}
		dispatchCasesCheck(t, path, got, want)
	}
}

func TestFunctionalOpcodeInlineCallRefusals(t *testing.T) {
	file := &ast.File{Name: ast.NewIdent("graphics")}
	for _, refusal := range []struct {
		call            DefinitionGoFunctionText
		inputs, outputs DefinitionParameterTypesText
	}{
		{"graphics.f(%1)", "i32", ""},
		{"graphics.f(%0)", "str", ""},
		{"graphics.f()", "", "i32 i32"},
		{"graphics.f()", "", "[]i32"},
		{"graphics.f", "", ""},
		{"f", "", ""},
	} {
		if body, err := dispatchCaseBody(file, refusal.call, refusal.inputs, refusal.outputs); err == nil {
			t.Errorf("%s with %q and %q gave %q and no error", refusal.call, refusal.inputs, refusal.outputs, body)
		}
	}
	if got, err := dispatchCaseBody(file, "graphics.gl.Clear(uint32(%0))", "i32", "bool"); err != nil || got != "valuetypes.BoolWrite(prgrm.Memory, outputs[0].Offset, gl.Clear(uint32(valuetypes.I32Read(prgrm.Memory, inputs[0].Offset))))" {
		t.Errorf("an inline call gave %q, %v", got, err)
	}
}
