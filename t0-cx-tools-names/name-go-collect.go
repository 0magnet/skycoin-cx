package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// GoCollector gathers the names of the Go files of one directory.
type GoCollector struct {
	GoCollectorRepository NameRepositoryName
	GoCollectorFileSet    *token.FileSet
	GoCollectorFile       NameFilePathText
	GoCollectorPackage    NamePackageName
	GoCollectorTestFile   bool
	GoCollectorRows       []NameRow
	GoCollectorSeen       map[*ast.Ident]bool
	// GoCollectorEnumTypes holds the local types that typed constants are declared with.
	GoCollectorEnumTypes map[NameDeclaredIdentifier]bool
}

// GoDirectoryNames parses the Go files of one directory. A directory's
// package row is emitted once, at the package clause of its first file.
func GoDirectoryNames(repository NameRepositoryName, root string, files []NameFilePathText) ([]NameRow, error) {
	slices.Sort(files)
	collector := &GoCollector{GoCollectorRepository: repository, GoCollectorFileSet: token.NewFileSet(), GoCollectorSeen: map[*ast.Ident]bool{}, GoCollectorEnumTypes: map[NameDeclaredIdentifier]bool{}}
	packages := map[NamePackageName]bool{}
	for _, file := range files {
		parsed, err := parser.ParseFile(collector.GoCollectorFileSet, filepath.Join(root, filepath.FromSlash(string(file))), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		if ast.IsGenerated(parsed) {
			continue
		}
		collector.GoCollectorFile = file
		collector.GoCollectorPackage = NamePackageName(parsed.Name.Name)
		collector.GoCollectorTestFile = strings.HasSuffix(string(file), "_test.go")
		if !packages[collector.GoCollectorPackage] {
			packages[collector.GoCollectorPackage] = true
			collector.GoCollectorNameAddFon(parsed.Name, "package", "", false)
		}
		collector.FileNames(parsed)
	}
	for i := range collector.GoCollectorRows {
		row := &collector.GoCollectorRows[i]
		if row.NameRowDeclarationType == "type" && row.NameRowParent == "" && collector.GoCollectorEnumTypes[row.NameRowDeclaredName] {
			row.NameRowDeclarationType = "enum"
		}
	}
	return collector.GoCollectorRows, nil
}

// GoCollectorNameAddFon records one identifier, once. The blank identifier is skipped.
func (c *GoCollector) GoCollectorNameAddFon(ident *ast.Ident, kind NameDeclarationTypeName, parent NameParentText, exported bool) {
	if ident == nil || ident.Name == "_" || c.GoCollectorSeen[ident] {
		return
	}
	c.GoCollectorSeen[ident] = true
	c.RowAdd(ident.Pos(), NameDeclaredIdentifier(ident.Name), kind, parent, exported && ast.IsExported(ident.Name))
}

// RowAdd records a name that is not an identifier, such as an import path.
func (c *GoCollector) RowAdd(position token.Pos, declaredName NameDeclaredIdentifier, kind NameDeclarationTypeName, parent NameParentText, exported bool) {
	resolved := c.GoCollectorFileSet.Position(position)
	c.GoCollectorRows = append(c.GoCollectorRows, NameRow{NameRowRepository: c.GoCollectorRepository, NameRowLanguage: NameLanguageGo, NameRowPackage: c.GoCollectorPackage, NameRowFile: c.GoCollectorFile, NameRowLine: resolved.Line, NameRowColumn: resolved.Column, NameRowDeclaredName: declaredName, NameRowDeclarationType: kind, NameRowParent: parent, NameRowExported: exported, NameRowTestFile: c.GoCollectorTestFile})
}

// FileNames records the imports and declarations of one file.
func (c *GoCollector) FileNames(file *ast.File) {
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			path = spec.Path.Value
		}
		c.RowAdd(spec.Path.Pos(), NameDeclaredIdentifier(path), "import", "", false)
		if spec.Name != nil && spec.Name.Name != "." {
			c.GoCollectorNameAddFon(spec.Name, "import_alias", "", false)
		}
	}
	c.AbiCommandNamesAddFon(file)
	for _, declaration := range file.Decls {
		switch typed := declaration.(type) {
		case *ast.GenDecl:
			c.GeneralDeclarationNames(typed, "")
			for _, spec := range typed.Specs {
				if valueSpecification, ok := spec.(*ast.ValueSpec); ok {
					for _, expression := range valueSpecification.Values {
						c.BodyNames(expression, NameParentText(valueSpecification.Names[0].Name))
					}
				}
			}
		case *ast.FuncDecl:
			c.FunctionDeclarationNames(typed)
		}
	}
}

// GeneralDeclarationNames records a type, const or var declaration. parent is the
// enclosing function, empty at package level.
func (c *GoCollector) GeneralDeclarationNames(declaration *ast.GenDecl, parent NameParentText) {
	topLevel := parent == ""
	switch declaration.Tok {
	case token.TYPE:
		for _, spec := range declaration.Specs {
			c.TypeSpecNames(spec.(*ast.TypeSpec), parent)
		}
	case token.CONST:
		var inheritedType ast.Expr
		inheritedIota := false
		for _, spec := range declaration.Specs {
			valueSpecification := spec.(*ast.ValueSpec)
			if valueSpecification.Type != nil || len(valueSpecification.Values) > 0 {
				inheritedType = valueSpecification.Type
				inheritedIota = ExpressionUsesIota(valueSpecification.Values)
			}
			kind := NameDeclarationTypeName("constant")
			if typeIdent, local := inheritedType.(*ast.Ident); local && types.Universe.Lookup(typeIdent.Name) == nil {
				c.GoCollectorEnumTypes[NameDeclaredIdentifier(typeIdent.Name)] = true
				kind = "enum_value"
			} else if inheritedIota {
				kind = "enum_value"
			}
			if !topLevel {
				kind = "local_" + kind
			}
			for _, identifier := range valueSpecification.Names {
				c.GoCollectorNameAddFon(identifier, kind, parent, topLevel)
			}
		}
	case token.VAR:
		for _, spec := range declaration.Specs {
			valueSpecification := spec.(*ast.ValueSpec)
			for i, identifier := range valueSpecification.Names {
				kind := NameDeclarationTypeName("local_variable")
				if topLevel {
					kind = "global_variable"
				}
				if FuncTyped(valueSpecification.Type) || (i < len(valueSpecification.Values) && FuncTyped(valueSpecification.Values[i])) {
					kind = "function_variable"
				}
				c.GoCollectorNameAddFon(identifier, kind, parent, topLevel)
			}
		}
	}
}

// TypeSpecNames records a type, its type parameters and its members.
func (c *GoCollector) TypeSpecNames(spec *ast.TypeSpec, parent NameParentText) {
	topLevel := parent == ""
	kind := NameDeclarationTypeName("type")
	switch spec.Type.(type) {
	case *ast.StructType:
		kind = "struct"
	case *ast.InterfaceType:
		kind = "interface"
	case *ast.FuncType:
		kind = "function_type"
	}
	if spec.Assign.IsValid() {
		kind = "type_alias"
	}
	c.GoCollectorNameAddFon(spec.Name, kind, parent, topLevel)
	owner := NameParentText(spec.Name.Name)
	if parent != "" {
		owner = parent + "." + owner
	}
	c.FieldListNames(spec.TypeParams, "type_parameter", owner)
	c.TypeExpressionNames(spec.Type, owner, topLevel)
}

// TypeExpressionNames records the fields and methods of struct and interface
// types, including anonymous ones nested in other types.
func (c *GoCollector) TypeExpressionNames(expression ast.Expr, owner NameParentText, exported bool) {
	ast.Inspect(expression, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.StructType:
			for _, field := range typed.Fields.List {
				kind := NameDeclarationTypeName("field")
				if FuncTyped(field.Type) {
					kind = "function_field"
				}
				if len(field.Names) == 0 {
					c.GoCollectorNameAddFon(EmbeddedIdent(field.Type), "embedded_field", owner, exported)
				}
				for _, identifier := range field.Names {
					c.GoCollectorNameAddFon(identifier, kind, owner, exported)
					c.TypeExpressionNames(field.Type, owner+"."+NameParentText(identifier.Name), exported)
				}
			}
			return false
		case *ast.InterfaceType:
			for _, method := range typed.Methods.List {
				if len(method.Names) == 0 {
					c.GoCollectorNameAddFon(EmbeddedIdent(method.Type), "embedded_interface", owner, exported)
				}
				for _, identifier := range method.Names {
					c.GoCollectorNameAddFon(identifier, "interface_method", owner, exported)
				}
			}
			return false
		case *ast.FuncType:
			return false
		}
		return true
	})
}

// FunctionDeclarationNames records a function or method and everything declared in it.
func (c *GoCollector) FunctionDeclarationNames(declaration *ast.FuncDecl) {
	owner := NameParentText(declaration.Name.Name)
	if declaration.Recv != nil && len(declaration.Recv.List) > 0 {
		receiverType := ReceiverTypeName(declaration.Recv.List[0].Type)
		c.GoCollectorNameAddFon(declaration.Name, "method", receiverType, true)
		owner = receiverType + "." + owner
		c.FieldListNames(declaration.Recv, "receiver", owner)
	} else {
		c.GoCollectorNameAddFon(declaration.Name, "function", "", true)
	}
	c.FuncTypeNames(declaration.Type, owner)
	if declaration.Body != nil {
		c.BodyNames(declaration.Body, owner)
	}
}

// FuncTypeNames records type parameters, parameters and named results.
func (c *GoCollector) FuncTypeNames(funcType *ast.FuncType, owner NameParentText) {
	c.FieldListNames(funcType.TypeParams, "type_parameter", owner)
	c.FieldListNames(funcType.Params, "parameter", owner)
	c.FieldListNames(funcType.Results, "result", owner)
}

// FieldListNames records every name of a field list as kind.
func (c *GoCollector) FieldListNames(list *ast.FieldList, kind NameDeclarationTypeName, owner NameParentText) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, identifier := range field.Names {
			c.GoCollectorNameAddFon(identifier, kind, owner, false)
		}
	}
}

// BodyNames records the locals, labels, closures and local types of a body.
func (c *GoCollector) BodyNames(body ast.Node, owner NameParentText) {
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			if typed.Tok != token.DEFINE {
				return true
			}
			for i, expression := range typed.Lhs {
				ident, ok := expression.(*ast.Ident)
				if !ok || ident.Obj == nil || ident.Obj.Decl != typed {
					continue
				}
				kind := NameDeclarationTypeName("local_variable")
				if i < len(typed.Rhs) && len(typed.Lhs) == len(typed.Rhs) && FuncTyped(typed.Rhs[i]) {
					kind = "function_variable"
				}
				c.GoCollectorNameAddFon(ident, kind, owner, false)
			}
		case *ast.ForStmt:
			if assign, ok := typed.Init.(*ast.AssignStmt); ok && assign.Tok == token.DEFINE {
				for _, expression := range assign.Lhs {
					if ident, ok := expression.(*ast.Ident); ok {
						c.GoCollectorNameAddFon(ident, "loop_variable", owner, false)
					}
				}
			}
		case *ast.RangeStmt:
			if typed.Tok == token.DEFINE {
				for _, expression := range []ast.Expr{typed.Key, typed.Value} {
					if ident, ok := expression.(*ast.Ident); ok {
						c.GoCollectorNameAddFon(ident, "loop_variable", owner, false)
					}
				}
			}
		case *ast.TypeSwitchStmt:
			if assign, ok := typed.Assign.(*ast.AssignStmt); ok && len(assign.Lhs) == 1 {
				if ident, ok := assign.Lhs[0].(*ast.Ident); ok {
					c.GoCollectorNameAddFon(ident, "local_variable", owner, false)
				}
			}
		case *ast.DeclStmt:
			if declaration, ok := typed.Decl.(*ast.GenDecl); ok {
				c.GeneralDeclarationNames(declaration, owner)
			}
			return true
		case *ast.LabeledStmt:
			c.GoCollectorNameAddFon(typed.Label, "label", owner, false)
		case *ast.FuncLit:
			c.FuncTypeNames(typed.Type, owner)
		}
		return true
	})
}

// ReceiverTypeName returns the base type name of a method receiver.
func ReceiverTypeName(expression ast.Expr) NameParentText {
	for {
		switch typed := expression.(type) {
		case *ast.StarExpr:
			expression = typed.X
		case *ast.IndexExpr:
			expression = typed.X
		case *ast.IndexListExpr:
			expression = typed.X
		case *ast.ParenExpr:
			expression = typed.X
		case *ast.Ident:
			return NameParentText(typed.Name)
		default:
			return ""
		}
	}
}

// EmbeddedIdent returns the type name identifier of an embedded field.
func EmbeddedIdent(expression ast.Expr) *ast.Ident {
	for {
		switch typed := expression.(type) {
		case *ast.StarExpr:
			expression = typed.X
		case *ast.SelectorExpr:
			return typed.Sel
		case *ast.IndexExpr:
			expression = typed.X
		case *ast.IndexListExpr:
			expression = typed.X
		case *ast.Ident:
			return typed
		default:
			return nil
		}
	}
}

// FuncTyped reports whether an expression is a func type or a func literal.
func FuncTyped(expression ast.Expr) bool {
	switch expression.(type) {
	case *ast.FuncType, *ast.FuncLit:
		return true
	}
	return false
}

// ExpressionUsesIota reports whether any of the expressions mentions iota.
func ExpressionUsesIota(expressions []ast.Expr) bool {
	found := false
	for _, expression := range expressions {
		ast.Inspect(expression, func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok && ident.Name == "iota" {
				found = true
			}
			return !found
		})
	}
	return found
}
