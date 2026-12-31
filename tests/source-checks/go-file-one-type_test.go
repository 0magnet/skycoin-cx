package sourcechecks

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// goFileOneTypeAllowlistFileName lists the files that are still to be split.
const goFileOneTypeAllowlistFileName = "scripts-check/go-file-one-type-allowed.txt"

// TestIntegrationGoFileOneType checks the rule of docs/Conventions.md that a
// Go file of a tier folder declares at most one package level type (#756).
func TestIntegrationGoFileOneType(t *testing.T) {
	t.Chdir(repositoryRoot)
	tierFiles, err := filepath.Glob("t[0-9]*-*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	// The packages of the t0-cx-runtime-file-system-go-module and t3-cx-terminal-program-cx-task-server-go-module modules.
	modulePackageFiles, err := filepath.Glob("t[0-9]*-*/t[0-9]*-*/*.go")
	if err != nil {
		t.Fatal(err)
	}
	tierFiles = append(tierFiles, modulePackageFiles...)
	if len(tierFiles) == 0 {
		t.Fatal("no Go file in a tier folder")
	}
	allowlist, err := os.ReadFile(goFileOneTypeAllowlistFileName)
	if err != nil {
		t.Fatal(err)
	}
	allowed := strings.Fields(string(allowlist))
	for _, tierFile := range tierFiles {
		typeCount, err := fileTypeCount(tierFile)
		if err != nil {
			t.Fatal(err)
		}
		tierFile = filepath.ToSlash(tierFile)
		index := slices.Index(allowed, tierFile)
		if typeCount > 1 && index < 0 {
			t.Errorf("file declares two or more types, give each type its own file named after it: %s", tierFile)
		}
		if typeCount > 1 && index >= 0 {
			allowed = slices.Delete(allowed, index, index+1)
		}
	}
	for _, tierFile := range allowed {
		t.Errorf("fixed, remove from %s: %s", goFileOneTypeAllowlistFileName, tierFile)
	}
}

// fileTypeCount counts the type declarations at package level, so a type
// declared inside a function or in a string literal is not counted.
func fileTypeCount(tierFile string) (int, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), tierFile, nil, parser.SkipObjectResolution)
	if err != nil {
		return 0, err
	}
	typeCount := 0
	for _, declaration := range parsed.Decls {
		if general, ok := declaration.(*ast.GenDecl); ok && general.Tok == token.TYPE {
			typeCount += len(general.Specs)
		}
	}
	return typeCount, nil
}
