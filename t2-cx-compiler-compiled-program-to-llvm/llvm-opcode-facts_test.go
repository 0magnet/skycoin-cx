package llvm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// scalarTypeNameParts is the part each scalar type has in the name of an image opcode.
var scalarTypeNameParts = map[string]string{
	"bool": "Bool", "i8": "I8", "i16": "I16", "i32": "I32", "i64": "I64", "ui8": "UI8", "ui16": "UI16", "ui32": "UI32", "ui64": "UI64", "f32": "F32", "f64": "F64",
}

// scalarOperationNameParts is the part each operation of the scalar opcodes has in the
// name of an image opcode. A row with another operation has no image opcode.
var scalarOperationNameParts = map[string]string{
	"add": "Add", "sub": "Sub", "mul": "Mul", "div": "Div", "mod": "Mod", "neg": "Neg", "abs": "Abs",
	"max": "Max", "min": "Min", "eq": "Eq", "uneq": "Uneq", "lt": "Lt", "lteq": "Lteq", "gt": "Gt",
	"gteq": "Gteq", "bitand": "BitAnd", "bitor": "BitOr", "bitxor": "BitXor", "bitclear": "BitClear",
	"bitshl": "BitShl", "bitshr": "BitShr", "bitnot": "BitNot", "print": "Print", "not": "Not", "and": "And", "or": "Or",
	"Bits": "Bits", "OfBits": "OfBits", "isnan": "Isnan", "pow": "Pow", "acos": "Acos", "cos": "Cos", "asin": "Asin",
	"sin": "Sin", "sqrt": "Sqrt", "log": "Log", "log2": "Log2", "log10": "Log10", "exp": "Exp", "tan": "Tan", "atan": "Atan",
	"atan2": "Atan2", "tanh": "Tanh", "floor": "Floor",
}

// scalarImageOpcodeName returns the name of the image opcode of a definition row, false
// for a row that is no scalar opcode.
func scalarImageOpcodeName(builtinName opcodetable.CXBuiltinName) (string, bool) {
	typeName, operation, _ := strings.Cut(string(builtinName), ".")
	typePart := scalarTypeNameParts[typeName]
	if typePart == "" {
		return "", false
	}
	if operationPart := scalarOperationNameParts[operation]; operationPart != "" {
		return "Opcode" + typePart + operationPart, true
	}
	targetPart := scalarTypeNameParts[operation]
	conversion := targetPart != "" && typeName != "bool" && operation != "bool" && operation != typeName
	return "Opcode" + typePart + "To" + targetPart, conversion
}

// opcodeFactNamesByImageOpcode reads the source of opcodeFacts, as the name of an image
// opcode is not in the program.
func opcodeFactNamesByImageOpcode(t *testing.T) map[string]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "llvm-opcode-facts.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		row, ok := node.(*ast.KeyValueExpr)
		if !ok {
			return true
		}
		fact := row.Value.(*ast.CompositeLit).Elts[0].(*ast.BasicLit)
		names[row.Key.(*ast.SelectorExpr).Sel.Name], err = strconv.Unquote(fact.Value)
		if err != nil {
			t.Fatal(err)
		}
		return false
	})
	return names
}

func TestFunctionalLlvmOpcodeFactsMatchDefinitions(t *testing.T) {
	typeCodes := map[string]valuetypes.CxTypeCode{}
	for code := valuetypes.CxTypeCodeBool; code < valuetypes.CxTypeCodeCount; code++ {
		typeCodes[string(code.TypeName())] = code
	}
	facts := map[opcodetable.CXBuiltinName]OpcodeFact{}
	for _, fact := range opcodeFacts {
		if fact.OpcodeFactName != "" {
			facts[fact.OpcodeFactName] = fact
		}
	}
	imageOpcodes := opcodeFactNamesByImageOpcode(t)
	scalarCount := 0
	for _, row := range opcodetable.OpcodeDefinitionTable {
		imageOpcode, scalar := scalarImageOpcodeName(row.BuiltinName)
		if !scalar {
			continue
		}
		scalarCount++
		if imageOpcodes[imageOpcode] != string(row.BuiltinName) {
			t.Errorf("opcodeFacts has %q for ir.%s, it should be %q", imageOpcodes[imageOpcode], imageOpcode, row.BuiltinName)
		}
		typeName, operation, _ := strings.Cut(string(row.BuiltinName), ".")
		inputs, outputs := strings.Fields(string(row.Inputs)), strings.Fields(string(row.Outputs))
		// OfBits takes the bits of the float, an unsigned integer of its width.
		if operation == "OfBits" && len(inputs) == 1 {
			typeName = inputs[0]
		}
		if len(inputs) < 1 || len(inputs) > 2 || len(outputs) > 1 || inputs[0] != typeName {
			t.Errorf("%s takes one or two %s inputs and gives at most one output, not %q and %q", row.BuiltinName, typeName, row.Inputs, row.Outputs)
			continue
		}
		want := OpcodeFact{
			OpcodeFactName: row.BuiltinName, OpcodeFactOperation: OpcodeOperationName(operation), OpcodeFactType: typeCodes[typeName],
			OpcodeFactInputs: uint8(len(inputs)), OpcodeFactResult: valuetypes.CxTypeCodeUndefined, OpcodeFactTemplate: facts[row.BuiltinName].OpcodeFactTemplate,
		}
		if len(outputs) == 1 {
			want.OpcodeFactResult = typeCodes[outputs[0]]
		}
		if got := facts[row.BuiltinName]; got != want {
			t.Errorf("the fact of %s is %+v, it should be %+v", row.BuiltinName, got, want)
		}
	}
	if len(imageOpcodes) != scalarCount || len(facts) != scalarCount {
		t.Errorf("opcodeFacts has %d rows with %d names, OpcodeDefinitionTable has %d scalar opcodes", len(imageOpcodes), len(facts), scalarCount)
	}
}

// A template names its types with placeholders, so an operation has one template for
// all signed, all unsigned and all float types.
func TestFunctionalLlvmTemplateEqualForTypesOfAKind(t *testing.T) {
	first := map[string]OpcodeFact{}
	for _, fact := range opcodeFacts {
		if fact.OpcodeFactName == "" || scalarOperationNameParts[string(fact.OpcodeFactOperation)] == "" {
			continue
		}
		kind := strings.TrimRight(string(fact.OpcodeFactType.TypeName()), "0123456789") + " " + string(fact.OpcodeFactOperation)
		if other, found := first[kind]; !found {
			first[kind] = fact
		} else if other.OpcodeFactTemplate != fact.OpcodeFactTemplate {
			t.Errorf("the templates of %s and %s differ, %q and %q", other.OpcodeFactName, fact.OpcodeFactName, other.OpcodeFactTemplate, fact.OpcodeFactTemplate)
		}
	}
}
