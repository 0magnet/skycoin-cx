package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// llvmFile is the generated opcode table of the LLVM target, decision D10.
const llvmFile generatedFilePathText = "t3-cx-compiler-llvm/llvm-opcode-facts_gen.go"

// llvmScalarIdents spells each scalar type as the ir.CxIrOpcode names do.
var llvmScalarIdents = map[valuetypes.CxTypeCode]goNamePartText{
	valuetypes.CxTypeCodeBool: "Bool", valuetypes.CxTypeCodeI8: "I8", valuetypes.CxTypeCodeI16: "I16", valuetypes.CxTypeCodeI32: "I32", valuetypes.CxTypeCodeI64: "I64",
	valuetypes.CxTypeCodeUi8: "UI8", valuetypes.CxTypeCodeUi16: "UI16", valuetypes.CxTypeCodeUi32: "UI32", valuetypes.CxTypeCodeUi64: "UI64", valuetypes.CxTypeCodeF32: "F32", valuetypes.CxTypeCodeF64: "F64",
}

// llvmOperationIdents spells each operation of the scalar opcode families of
// the image as the ir.CxIrOpcode names do. A row whose operation is not here and
// is not a conversion has no image opcode.
var llvmOperationIdents = map[cxOperationName]goNamePartText{
	"add": "Add", "sub": "Sub", "mul": "Mul", "div": "Div", "mod": "Mod", "neg": "Neg", "abs": "Abs",
	"max": "Max", "min": "Min", "eq": "Eq", "uneq": "Uneq", "lt": "Lt", "lteq": "Lteq", "gt": "Gt",
	"gteq": "Gteq", "bitand": "BitAnd", "bitor": "BitOr", "bitxor": "BitXor", "bitclear": "BitClear",
	"bitshl": "BitShl", "bitshr": "BitShr", "bitnot": "BitNot", "print": "Print", "not": "Not", "and": "And", "or": "Or",
	"Bits": "Bits", "OfBits": "OfBits", "isnan": "Isnan", "pow": "Pow", "acos": "Acos", "cos": "Cos", "asin": "Asin",
	"sin": "Sin", "sqrt": "Sqrt", "log": "Log", "log2": "Log2", "log10": "Log10", "exp": "Exp", "tan": "Tan", "atan": "Atan",
	"atan2": "Atan2", "tanh": "Tanh", "floor": "Floor",
}

// llvmRows finds the definition rows named type.operation or type.type
// whose image opcode the LLVM target compiles, in table order.
func llvmRows() ([]llvmRow, error) {
	codes := typeCodes()
	var rows []llvmRow
	for _, row := range opcodetable.OpcodeDefinitionTable {
		typeText, operationText, found := strings.Cut(string(row.BuiltinName), ".")
		typeName, operation := valuetypes.CXTypeName(typeText), cxOperationName(operationText)
		operationType := codes[valuetypes.CXTypeName(operation)]
		operand := codes[typeName]
		typeIdent, scalar := llvmScalarIdents[operand]
		if !found || !scalar {
			continue
		}
		var ident irOpcodeName
		conversion := false
		if operationIdent, known := llvmOperationIdents[operation]; known {
			ident = irOpcodeName("Opcode" + typeIdent + operationIdent)
		} else if target, scalar := llvmScalarIdents[operationType]; scalar && operand != valuetypes.CxTypeCodeBool && operationType != valuetypes.CxTypeCodeBool && operationType != operand {
			ident = irOpcodeName("Opcode" + typeIdent + "To" + target)
			conversion = true
		} else {
			continue
		}
		inputs := parameterTypeNames(row.Inputs)
		outputs := parameterTypeNames(row.Outputs)
		// OfBits takes the bits of the float, an unsigned integer of its width.
		if operation == "OfBits" && len(inputs) == 1 {
			operand = codes[inputs[0]]
			typeName = inputs[0]
		}
		if len(inputs) < 1 || len(inputs) > 2 || len(outputs) > 1 || inputs[0] != typeName {
			return nil, fmt.Errorf("definition %q: a scalar image opcode takes one or two %s inputs and gives at most one output", row.BuiltinName, typeName)
		}
		output := valuetypes.CxTypeCodeUndefined
		if len(outputs) == 1 {
			output = codes[outputs[0]]
			if _, scalar := llvmScalarIdents[output]; !scalar {
				return nil, fmt.Errorf("definition %q: output %q is not a scalar type", row.BuiltinName, outputs[0])
			}
		}
		rows = append(rows, llvmRow{ident: ident, row: row, operation: operation, operand: operand, output: output, conversion: conversion})
	}
	return rows, nil
}

// llvmFileSource writes the opcode table of the LLVM target.
func llvmFileSource(rows []llvmRow) []byte {
	var b bytes.Buffer
	b.WriteString(string(header))
	b.WriteString("package llvm\n\nimport (\n\t\"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes\"\n\t\"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir\"\n)\n\n")
	b.WriteString("// opcodeFacts describes each scalar image opcode by the row of\n// OpcodeDefinitionTable it lowers from. Read only.\n")
	b.WriteString("var opcodeFacts = [ir.OpcodeCount]OpcodeFact{\n")
	for _, row := range rows {
		fmt.Fprintf(&b, "\tir.%s: {%q, %q, %s, %d, %s, %q},\n", row.ident, row.row.BuiltinName, row.operation, typeConstant(row.operand),
			len(parameterTypeNames(row.row.Inputs)), typeConstant(row.output), llvmTemplate(row))
	}
	b.WriteString("}\n")
	return b.Bytes()
}
