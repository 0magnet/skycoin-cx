package opcodetable

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// typeCodesByName maps a type name, as CxTypeCode.TypeName spells it, to its code.
func typeCodesByName() map[valuetypes.CXTypeName]valuetypes.CxTypeCode {
	codes := map[valuetypes.CXTypeName]valuetypes.CxTypeCode{}
	for code := valuetypes.CxTypeCodeBool; code < valuetypes.CxTypeCodeCount; code++ {
		codes[code.TypeName()] = code
	}
	return codes
}

// parameterText spells parameter as a definition row does.
func parameterText(parameter OpcodeParameter) string {
	switch parameter.OpcodeParameterForm {
	case OpcodeParameterFormSlice:
		return "[]" + string(parameter.OpcodeParameterType.TypeName())
	case OpcodeParameterFormStruct:
		if parameter.OpcodeParameterType != valuetypes.CxTypeCodeStruct || int(parameter.OpcodeParameterStruct) >= len(OpcodeParameterStructTable) {
			return fmt.Sprintf("bad struct parameter %+v", parameter)
		}
		row := OpcodeParameterStructTable[parameter.OpcodeParameterStruct]
		return string(row.OpcodeParameterStructName) + ":" + string(row.OpcodeParameterStructPackage) + "." + string(row.OpcodeParameterStructType)
	}
	return string(parameter.OpcodeParameterType.TypeName())
}

// parameterRowsCheck compares the count parameters of table from first on with the
// types that text spells, and marks them as used.
func parameterRowsCheck(t *testing.T, what string, table []OpcodeParameter, used []bool, first int, count int, text DefinitionParameterTypesText) {
	t.Helper()
	want := strings.Fields(string(text))
	if count != len(want) {
		t.Errorf("%s: the signature row has the count %d, the definition %q has %d, and row %d of the parameter table is free", what, count, text, len(want), len(table))
		return
	}
	for index, wantText := range want {
		if first+index >= len(table) {
			t.Errorf("%s: parameter row %d is past the end of the table, it should be %s", what, first+index, wantText)
			return
		}
		used[first+index] = true
		if got := parameterText(table[first+index]); got != wantText {
			t.Errorf("%s: parameter row %d is %s, the definition says %s", what, first+index, got, wantText)
		}
	}
}

// parameterRowsUsedCheck reports the rows of a parameter table that no signature has.
func parameterRowsUsedCheck(t *testing.T, tableName string, used []bool) {
	t.Helper()
	for index, rowUsed := range used {
		if !rowUsed {
			t.Errorf("row %d of %s belongs to no signature", index, tableName)
		}
	}
}

func TestFunctionalOpcodeSignaturesMatchDefinitions(t *testing.T) {
	codes := typeCodesByName()
	used := make([]bool, len(OpcodeParameterTable))
	defined := map[int]bool{}
	previous := 0
	for _, row := range OpcodeDefinitionTable {
		what := fmt.Sprintf("opcode %d %s", row.Code, row.BuiltinName)
		live, found := OpcodeLifecycleLiveByCode(row.Code)
		if !found || live.BuiltinName != row.BuiltinName {
			t.Errorf("%s: the definition is not a live row of OpcodeLifecycleTable", what)
		}
		if row.Code <= previous {
			t.Errorf("%s: the definition is out of number order", what)
		}
		previous = row.Code
		defined[row.Code] = true
		if row.Code >= OpcodeSignatureTableSize {
			t.Errorf("%s: OpcodeSignatureTableSize is %d, it should be %d", what, OpcodeSignatureTableSize, row.Code+1)
			continue
		}
		group, known := OpcodeGroupCxLanguage, true
		if row.GoFunction != "" {
			group, known = definitionGroup(row)
		}
		if !known {
			t.Errorf("%s: no group for the package of %q in opcode-dispatch_test.go", what, row.GoFunction)
		}
		signature := OpcodeSignatureTable[row.Code]
		if signature.OpcodeSignatureGroup != group || signature.OpcodeSignatureHandled != (row.GoFunction != "") {
			t.Errorf("%s: the signature row has group %d and handled %t, it should have %d and %t", what, signature.OpcodeSignatureGroup, signature.OpcodeSignatureHandled, group, row.GoFunction != "")
		}
		first, inputCount := int(signature.OpcodeSignatureParameterFirst), int(signature.OpcodeSignatureInputCount)
		parameterRowsCheck(t, what+" inputs", OpcodeParameterTable[:], used, first, inputCount, row.Inputs)
		parameterRowsCheck(t, what+" outputs", OpcodeParameterTable[:], used, first+inputCount, int(signature.OpcodeSignatureOutputCount), row.Outputs)
		for _, typeText := range strings.Fields(string(row.Inputs + " " + row.Outputs)) {
			if _, known := codes[valuetypes.CXTypeName(strings.TrimPrefix(typeText, "[]"))]; !known && !strings.Contains(typeText, ":") {
				t.Errorf("%s: unknown type %q", what, typeText)
			}
		}
	}
	parameterRowsUsedCheck(t, "OpcodeParameterTable", used)
	for code, signature := range OpcodeSignatureTable {
		if !defined[code] && signature != (OpcodeSignature{}) {
			t.Errorf("opcode %d has a signature row and no definition row", code)
		}
	}
}

func TestFunctionalOpcodeParameterStructTableConsistent(t *testing.T) {
	used := map[uint8]bool{}
	for _, parameter := range OpcodeParameterTable {
		if parameter.OpcodeParameterForm == OpcodeParameterFormStruct {
			used[parameter.OpcodeParameterStruct] = true
		}
	}
	for index, row := range OpcodeParameterStructTable {
		if !used[uint8(index)] {
			t.Errorf("row %d of OpcodeParameterStructTable belongs to no parameter", index)
		}
		if row.OpcodeParameterStructPackage == syspackages.PackageName("") || row.OpcodeParameterStructType == "" || row.OpcodeParameterStructName == "" {
			t.Errorf("row %d of OpcodeParameterStructTable has an empty name", index)
		}
		if slices.Index(OpcodeParameterStructTable[:], row) != index {
			t.Errorf("row %d of OpcodeParameterStructTable is there twice", index)
		}
	}
}

func TestFunctionalOpcodeOperatorTableMatchesDefinitions(t *testing.T) {
	codes := typeCodesByName()
	want := [valuetypes.CxTypeCodeCount][EndOfOperators - StartOfOperators]uint16{}
	for _, row := range OpcodeDefinitionTable {
		if row.Operator == "" {
			continue
		}
		typeName, operatorName, _ := strings.Cut(string(row.Operator), " ")
		code, known := codes[valuetypes.CXTypeName(typeName)]
		operator, found := OpcodeLifecycleLiveByName(CXBuiltinName(operatorName))
		if !known || !found || operator.Code <= StartOfOperators || operator.Code >= EndOfOperators {
			t.Errorf("opcode %d %s: %q is not a type and an untyped operator", row.Code, row.BuiltinName, row.Operator)
			continue
		}
		cell := &want[code][operator.Code-StartOfOperators-1]
		if *cell != 0 {
			t.Errorf("opcode %d %s: %q is also opcode %d", row.Code, row.BuiltinName, row.Operator, *cell)
		}
		*cell = uint16(row.Code)
	}
	for code := range want {
		for index, wantOpcode := range want[code] {
			if got := OpcodeOperatorTable[code][index]; got != wantOpcode {
				t.Errorf("OpcodeOperatorTable of type %s at %d is %d, it should be %d", valuetypes.CxTypeCode(code).TypeName(), index, got, wantOpcode)
			}
		}
	}
}

// The compiler finds a built-in by a binary search of BuiltinFunctionNameTable, so
// its order counts as much as its rows.
func TestFunctionalOpcodeNameTablesMatchLifecycle(t *testing.T) {
	definitions := map[int]bool{}
	for _, row := range OpcodeDefinitionTable {
		definitions[row.Code] = true
	}
	want := map[BuiltinFunctionNameTableRow]bool{}
	nameRows := [OpcodeSignatureTableSize]uint16{}
	codeHighest := 0
	for index, row := range OpcodeLifecycleTable {
		if row.VersionDeprecated != 0 {
			continue
		}
		codeHighest = max(codeHighest, row.Code)
		if !definitions[row.Code] && row.Code != OpLibraryCall && row.Code != OpFunctionValueCall {
			t.Errorf("live opcode %d %s has no definition row", row.Code, row.BuiltinName)
		}
		if row.Code < OpcodeSignatureTableSize {
			nameRows[row.Code] = uint16(index + 1)
		}
		if definitions[row.Code] {
			want[BuiltinFunctionNameTableRow{BuiltinFunctionNameTableRowText: OpcodeNameInCxSourceMakeFof(row.BuiltinName), BuiltinFunctionNameTableRowCode: row.Code}] = true
		}
	}
	if OpcodeSignatureTableSize != codeHighest+1 {
		t.Errorf("OpcodeSignatureTableSize is %d, it should be %d", OpcodeSignatureTableSize, codeHighest+1)
	}
	for code, wantRow := range nameRows {
		if OpcodeNameRowTable[code] != wantRow {
			t.Errorf("OpcodeNameRowTable has %d for opcode %d, it should be %d", OpcodeNameRowTable[code], code, wantRow)
		}
	}
	for _, row := range LibraryFunctionLifecycleTable {
		if row.VersionDeprecated == 0 {
			want[BuiltinFunctionNameTableRow{BuiltinFunctionNameTableRowText: row.BuiltinName, BuiltinFunctionNameTableRowCode: LibraryFunctionKey(row.LibraryCode, row.FunctionCode)}] = true
		}
	}
	for index, row := range BuiltinFunctionNameTable {
		if !want[row] {
			t.Errorf("BuiltinFunctionNameTable has {%q, %d}, which is no live function", row.BuiltinFunctionNameTableRowText, row.BuiltinFunctionNameTableRowCode)
		}
		delete(want, row)
		if index > 0 && BuiltinFunctionNameTable[index-1].BuiltinFunctionNameTableRowText >= row.BuiltinFunctionNameTableRowText {
			t.Errorf("BuiltinFunctionNameTable is not in name order at %q", row.BuiltinFunctionNameTableRowText)
		}
	}
	for row := range want {
		t.Errorf("BuiltinFunctionNameTable needs the row {%q, %d}", row.BuiltinFunctionNameTableRowText, row.BuiltinFunctionNameTableRowCode)
	}
}
