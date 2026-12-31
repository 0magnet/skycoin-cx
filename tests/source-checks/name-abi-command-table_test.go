package sourcechecks

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// NameAbiCommandDefinitionTypeName is the struct type of t0-cx-runtime-abi-between-program-and-host whose
// values define the commands of a host ABI.
const NameAbiCommandDefinitionTypeName = "CxAbiCommandStructDefinition"

// AbiCommandNamesAdd records the commands and fields of every table of commands in a
// file. They are strings, so the walk over the identifiers does not see them.
func (c *GoCollector) AbiCommandNamesAdd(file *ast.File) {
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if NameAbiCommandDefinitionTypeCheck(literal.Type) {
			c.AbiCommandRowAdd(literal)
			return false
		}
		table, ok := literal.Type.(*ast.ArrayType)
		if !ok || !NameAbiCommandDefinitionTypeCheck(table.Elt) {
			return true
		}
		for _, element := range literal.Elts {
			if row, ok := element.(*ast.CompositeLit); ok {
				c.AbiCommandRowAdd(row)
			} else {
				c.AbiCommandTextAdd(element, "abi_command", "")
			}
		}
		return false
	})
}

// NameAbiCommandDefinitionTypeCheck reports whether typeExpression is the definition of a command.
func NameAbiCommandDefinitionTypeCheck(typeExpression ast.Expr) bool {
	if selector, ok := typeExpression.(*ast.SelectorExpr); ok {
		typeExpression = selector.Sel
	}
	identifier, ok := typeExpression.(*ast.Ident)
	return ok && identifier.Name == NameAbiCommandDefinitionTypeName
}

// NameAbiCommandDefinitionFieldNames are the fields of a row in their order. A field without a
// value in a keyed row is left out of the names.
var NameAbiCommandDefinitionFieldNames = []string{"TypeCode", "NameText", "InputFieldNames", "OutputFieldNames", "BytesFieldName"}

// AbiCommandRowAdd records one row. A form of row that it cannot read is recorded as a
// name that the check refuses.
func (c *GoCollector) AbiCommandRowAdd(row *ast.CompositeLit) {
	if len(row.Elts) == 0 {
		return
	}
	expressions := map[string]ast.Expr{}
	for elementIndex, element := range row.Elts {
		if keyed, ok := element.(*ast.KeyValueExpr); ok {
			expressions[strings.TrimPrefix(types.ExprString(keyed.Key), NameAbiCommandDefinitionTypeName)] = keyed.Value
		} else if elementIndex < len(NameAbiCommandDefinitionFieldNames) {
			expressions[NameAbiCommandDefinitionFieldNames[elementIndex]] = element
		}
	}
	if expressions["NameText"] == nil {
		c.AbiCommandTextAdd(row, "abi_command", "")
		return
	}
	commandName := c.AbiCommandTextAdd(expressions["NameText"], "abi_command", "")
	c.AbiCommandFieldsAdd(expressions["InputFieldNames"], "abi_field_input", commandName)
	c.AbiCommandFieldsAdd(expressions["OutputFieldNames"], "abi_field_output", commandName)
	if bytesField := expressions["BytesFieldName"]; bytesField != nil && types.ExprString(bytesField) != `""` {
		c.AbiCommandTextAdd(bytesField, "abi_field_bytes", commandName)
	}
}

// AbiCommandFieldsAdd records the names of a list of fields. nil is a command without them.
func (c *GoCollector) AbiCommandFieldsAdd(fieldNames ast.Expr, kind NameDeclarationTypeName, commandName NameParentText) {
	if fieldNames == nil || types.ExprString(fieldNames) == "nil" {
		return
	}
	fields, ok := fieldNames.(*ast.CompositeLit)
	if !ok {
		c.AbiCommandTextAdd(fieldNames, kind, commandName)
		return
	}
	for _, field := range fields.Elts {
		c.AbiCommandTextAdd(field, kind, commandName)
	}
}

// AbiCommandTextAdd records a string literal, or the Go text of any other expression, which
// no rule of the names accepts.
func (c *GoCollector) AbiCommandTextAdd(expression ast.Expr, kind NameDeclarationTypeName, commandName NameParentText) NameParentText {
	declaredText := types.ExprString(expression)
	if literal, ok := expression.(*ast.BasicLit); ok && literal.Kind == token.STRING {
		if unquoted, err := strconv.Unquote(literal.Value); err == nil {
			declaredText = unquoted
		}
	} else {
		declaredText = "expression " + declaredText
	}
	c.RowAdd(expression.Pos(), NameDeclaredIdentifier(declaredText), kind, commandName, true)
	return NameParentText(declaredText)
}
