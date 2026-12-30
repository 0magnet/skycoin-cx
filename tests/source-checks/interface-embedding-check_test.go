package sourcechecks

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
)

// interfaceLiteralOwner stands for the name of an interface without one.
const interfaceLiteralOwner = "anonymous"

// TestIntegrationInterfaceEmbedding checks the rule of README.md that no
// interface embeds another interface.
func TestIntegrationInterfaceEmbedding(t *testing.T) {
	embeddings, err := interfaceEmbeddingsFind(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, embedding := range embeddings {
		t.Errorf("interface embeds an interface, list its methods instead: %s", embedding)
	}
}

// interfaceEmbeddingsFind returns one line per interface below root that
// embeds another one, as "<file> <interface> <embedded>".
func interfaceEmbeddingsFind(root string) ([]string, error) {
	var embeddings []string
	rootFiles := os.DirFS(root)
	err := fs.WalkDir(rootFiles, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (path == "vendor" || path == ".git" || path == ".claude") {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := fs.ReadFile(rootFiles, path)
		if err != nil {
			return err
		}
		fileEmbeddings, err := fileInterfaceEmbeddingsFind(path, source)
		embeddings = append(embeddings, fileEmbeddings...)
		return err
	})
	slices.Sort(embeddings)
	return embeddings, err
}

// fileInterfaceEmbeddingsFind lists the embedded interfaces of every interface
// type in source. Type set terms such as ~int or int | string are not
// interfaces and are skipped.
func fileInterfaceEmbeddingsFind(fileName string, source []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, fileName, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var embeddings []string
	owner := interfaceLiteralOwner
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.TypeSpec:
			owner = typed.Name.Name
		case *ast.FuncDecl:
			owner = interfaceLiteralOwner
		case *ast.InterfaceType:
			for _, method := range typed.Methods.List {
				if len(method.Names) > 0 || !interfaceNamed(method.Type) {
					continue
				}
				var embedded strings.Builder
				if err := printer.Fprint(&embedded, files, method.Type); err != nil {
					embedded.WriteString(err.Error())
				}
				embeddings = append(embeddings, fmt.Sprintf("%s %s %s", fileName, owner, embedded.String()))
			}
		}
		return true
	})
	return embeddings, nil
}

// interfaceNamed reports whether an element of an interface without a method
// name is another interface. A predeclared type other than error is not.
func interfaceNamed(element ast.Expr) bool {
	switch typed := element.(type) {
	case *ast.Ident:
		return !basicTypeNamed(typed.Name)
	case *ast.SelectorExpr, *ast.InterfaceType:
		return true
	case *ast.IndexExpr:
		return interfaceNamed(typed.X)
	case *ast.IndexListExpr:
		return interfaceNamed(typed.X)
	}
	return false
}

// basicTypeNamed reports whether typeName is a predeclared type such as int.
func basicTypeNamed(typeName string) bool {
	predeclared, found := types.Universe.Lookup(typeName).(*types.TypeName)
	if !found {
		return false
	}
	_, basic := predeclared.Type().Underlying().(*types.Basic)
	return basic
}
