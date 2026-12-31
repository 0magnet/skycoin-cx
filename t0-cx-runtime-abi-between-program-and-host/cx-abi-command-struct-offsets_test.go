package cxabi

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The marks around the table of the commands on a page of the host ABI.
const (
	documentTableBeginText = "<!-- table of the commands, compared by the tests of t0-cx-runtime-abi-between-program-and-host -->\n"
	documentTableEndText   = "<!-- end of the table -->\n"
)

// goNameOfWords joins the words of a command or field name in upper camel case.
func goNameOfWords(words string) string {
	joined := ""
	for _, word := range strings.FieldsFunc(words, func(character rune) bool { return character == '_' || character == '-' }) {
		joined += strings.ToUpper(word[:1]) + word[1:]
	}
	return joined
}

// commandStructConstantsRead returns the constants of the offsets file by name.
func commandStructConstantsRead(t *testing.T) map[string]int {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "cx-abi-command-struct-offsets.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	constants := map[string]int{}
	ast.Inspect(file, func(node ast.Node) bool {
		if row, ok := node.(*ast.ValueSpec); ok && len(row.Values) == 1 {
			if number, ok := row.Values[0].(*ast.BasicLit); ok {
				value, err := strconv.ParseInt(number.Value, 0, 64)
				if err != nil {
					t.Fatal(err)
				}
				constants[row.Names[0].Name] = int(value)
			}
		}
		return true
	})
	return constants
}

func TestFunctionalCommandStructOffsetsMatchDefinitions(t *testing.T) {
	got := commandStructConstantsRead(t)
	want := map[string]int{}
	wantSizes, wantInputCounts := map[int]int{}, map[int]int{}
	previousIndex := 0
	for _, commandAbi := range CxAbiDefinitionTable {
		for _, definition := range commandAbi.CxAbiDefinitionCommandStructDefinitions {
			name, typeCode := definition.CxAbiCommandStructDefinitionNameText, definition.CxAbiCommandStructDefinitionTypeCode
			commandIndex := typeCode.CxAbiCommandStructTypeCodeTableIndexReadFof()
			if commandIndex <= previousIndex {
				t.Errorf("%s has type 0x%04X, not above the row before it", name, uint16(typeCode))
			}
			previousIndex = commandIndex
			bytesFieldName := definition.CxAbiCommandStructDefinitionBytesFieldName
			if typeCode.CxAbiCommandStructTypeCodeVariableSizeCheckFof() != (bytesFieldName != "") {
				t.Errorf("%s has the wrong variable size bit", name)
			}
			prefix := "CxAbiCommandStruct" + goNameOfWords(string(name))
			want["CxAbiCommandStructTypeCode"+goNameOfWords(string(name))] = int(uint16(typeCode))
			offset := CxAbiCommandStructHeaderSizeBytes
			for _, fieldName := range slices.Concat(definition.CxAbiCommandStructDefinitionInputFieldNames, definition.CxAbiCommandStructDefinitionOutputFieldNames) {
				want[prefix+goNameOfWords(string(fieldName))+"Offset"] = offset
				offset += CxAbiCommandStructFieldSizeBytes
			}
			if bytesFieldName != "" {
				want[prefix+goNameOfWords(string(bytesFieldName))+"Offset"] = offset
			}
			wantSizes[commandIndex] = offset
			wantInputCounts[commandIndex] = len(definition.CxAbiCommandStructDefinitionInputFieldNames)
		}
	}
	for name, value := range want {
		if gotValue, found := got[name]; !found || gotValue != value {
			t.Errorf("the constant %s is %d, it should be there with %d", name, gotValue, value)
		}
	}
	for name := range got {
		if _, found := want[name]; !found {
			t.Errorf("the constant %s belongs to no command", name)
		}
	}
	if length := len(CxAbiCommandStructFixedSizeBytesTable); length != previousIndex+1 {
		t.Errorf("CxAbiCommandStructFixedSizeBytesTable has %d rows, it should have %d", length, previousIndex+1)
	}
	if length := len(CxAbiCommandStructInputFieldCountTable); length != previousIndex+1 {
		t.Errorf("CxAbiCommandStructInputFieldCountTable has %d rows, it should have %d", length, previousIndex+1)
	}
	for index, size := range CxAbiCommandStructFixedSizeBytesTable {
		if size != wantSizes[index] {
			t.Errorf("command %d has the size %d in the table, it should be %d", index, size, wantSizes[index])
		}
	}
	for index, count := range CxAbiCommandStructInputFieldCountTable {
		if count != wantInputCounts[index] {
			t.Errorf("command %d has %d input fields in the table, it should be %d", index, count, wantInputCounts[index])
		}
	}
}

// fieldOffsetsText joins fieldNames, each after its offset. The first one lies at offset.
func fieldOffsetsText(fieldNames []CxAbiCommandStructFieldNameText, offset int) string {
	if len(fieldNames) == 0 {
		return "none"
	}
	texts := make([]string, len(fieldNames))
	for index, fieldName := range fieldNames {
		texts[index] = fmt.Sprintf("%d `%s`", offset+CxAbiCommandStructFieldSizeBytes*index, fieldName)
	}
	return strings.Join(texts, ", ")
}

// documentTableRow returns the row of definition on a page, with abiPrefix before its name.
func documentTableRow(definition *CxAbiCommandStructDefinition, abiPrefix string) string {
	inputs, outputs := definition.CxAbiCommandStructDefinitionInputFieldNames, definition.CxAbiCommandStructDefinitionOutputFieldNames
	outputsOffset := CxAbiCommandStructHeaderSizeBytes + CxAbiCommandStructFieldSizeBytes*len(inputs)
	fixedSizeBytes := outputsOffset + CxAbiCommandStructFieldSizeBytes*len(outputs)
	bytesField, structBytes := "none", strconv.Itoa(fixedSizeBytes)
	if definition.CxAbiCommandStructDefinitionBytesFieldName != "" {
		bytesField, structBytes = fmt.Sprintf("%d `%s`", fixedSizeBytes, definition.CxAbiCommandStructDefinitionBytesFieldName), structBytes+" + n"
	}
	return fmt.Sprintf("| `0x%04X` | `%s%s` | %s | %s | %s | %s |", uint16(definition.CxAbiCommandStructDefinitionTypeCode), abiPrefix, definition.CxAbiCommandStructDefinitionNameText,
		fieldOffsetsText(inputs, CxAbiCommandStructHeaderSizeBytes), fieldOffsetsText(outputs, outputsOffset), bytesField, structBytes)
}

// The names on the page of the LLM start with their host ABI, as the page has two.
func TestFunctionalHostAbiDocumentTablesMatchDefinitions(t *testing.T) {
	for _, page := range []struct {
		path        string
		commandAbis []CxAbiDefinition
		abiNamed    bool
	}{
		{"../docs/CxHostAbi.md", CxAbiDefinitionTable[:1], false},
		{"../docs/CxHostAbiLlm.md", CxAbiDefinitionTable[1:], true},
	} {
		document, err := os.ReadFile(page.path)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, begun := strings.Cut(strings.ReplaceAll(string(document), "\r\n", "\n"), documentTableBeginText)
		table, _, ended := strings.Cut(rest, documentTableEndText)
		if !begun || !ended {
			t.Errorf("%s has no marks around its table", page.path)
			continue
		}
		want := []string{"| type | command | INPUT | OUTPUT | BYTES | size |", "|---|---|---|---|---|---|"}
		for _, commandAbi := range page.commandAbis {
			abiPrefix := ""
			if page.abiNamed {
				abiPrefix = commandAbi.CxAbiDefinitionNameText + "."
			}
			for index := range commandAbi.CxAbiDefinitionCommandStructDefinitions {
				want = append(want, documentTableRow(&commandAbi.CxAbiDefinitionCommandStructDefinitions[index], abiPrefix))
			}
		}
		got := strings.Split(strings.TrimSpace(table), "\n")
		for index := range max(len(got), len(want)) {
			gotRow, wantRow := "", ""
			if index < len(got) {
				gotRow = got[index]
			}
			if index < len(want) {
				wantRow = want[index]
			}
			if gotRow != wantRow {
				t.Errorf("%s: line %d of the table is\n%s\nit should be\n%s", page.path, index+1, gotRow, wantRow)
			}
		}
	}
}
