package sourcechecks

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// TestIntegrationImportNames checks that every import of a package of this repository
// has a name. The checks of the source find the package that a name means by it.
func TestIntegrationImportNames(t *testing.T) {
	t.Chdir(repositoryRoot)
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (path == "vendor" || path != "." && strings.HasPrefix(entry.Name(), ".")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			importPath := strings.Trim(imported.Path.Value, `"`)
			folder, own := strings.CutPrefix(importPath, modulePath)
			// The module that go.mod requires still has the old names of its folders.
			if own && imported.Name == nil && !strings.HasPrefix(folder, "t0-cx-library-driver/") {
				t.Errorf("%s: import without a name, write the package name before it: %s", path, importPath)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
