package opcodetable

import (
	"fmt"
	"testing"
)

func TestFunctionalLibraryFunctionSignaturesMatchDefinitions(t *testing.T) {
	used := make([]bool, len(LibraryParameterTable))
	defined := map[[2]int]bool{}
	previous := [2]int{}
	codeHighest := 0
	for _, row := range LibraryFunctionDefinitionTable {
		what := fmt.Sprintf("library function %d %d %s", row.LibraryCode, row.FunctionCode, row.BuiltinName)
		live, found := LibraryFunctionLiveByCode(row.LibraryCode, row.FunctionCode)
		if !found || live.BuiltinName != row.BuiltinName {
			t.Errorf("%s: the definition is not a live row of LibraryFunctionLifecycleTable", what)
		}
		order := [2]int{row.LibraryCode, row.FunctionCode}
		if order[0] < previous[0] || (order[0] == previous[0] && order[1] <= previous[1]) {
			t.Errorf("%s: the definition is out of library and number order", what)
		}
		previous = order
		defined[order] = true
		codeHighest = max(codeHighest, row.FunctionCode)
		if row.FunctionCode >= LibraryFunctionTableSize {
			continue
		}
		signature := LibraryFunctionSignatureTable[row.LibraryCode][row.FunctionCode]
		if !signature.LibraryFunctionSignatureDefined {
			t.Errorf("%s: no row in LibraryFunctionSignatureTable", what)
			continue
		}
		first, inputCount := int(signature.LibraryFunctionSignatureParameterFirst), int(signature.LibraryFunctionSignatureInputCount)
		parameterRowsCheck(t, what+" inputs", LibraryParameterTable[:], used, first, inputCount, row.Inputs)
		parameterRowsCheck(t, what+" outputs", LibraryParameterTable[:], used, first+inputCount, int(signature.LibraryFunctionSignatureOutputCount), row.Outputs)
	}
	if LibraryFunctionTableSize != codeHighest+1 {
		t.Errorf("LibraryFunctionTableSize is %d, it should be %d", LibraryFunctionTableSize, codeHighest+1)
	}
	parameterRowsUsedCheck(t, "LibraryParameterTable", used)
	for library := range LibraryFunctionSignatureTable {
		for functionCode, signature := range LibraryFunctionSignatureTable[library] {
			if signature != (LibraryFunctionSignature{}) && !defined[[2]int{library, functionCode}] {
				t.Errorf("function %d of library %d has a signature row and no definition row", functionCode, library)
			}
		}
	}
	for _, row := range LibraryFunctionLifecycleTable {
		if row.VersionDeprecated == 0 && !defined[[2]int{row.LibraryCode, row.FunctionCode}] {
			t.Errorf("live library function %d %d %s has no definition row", row.LibraryCode, row.FunctionCode, row.BuiltinName)
		}
	}
}
