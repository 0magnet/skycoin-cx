package sourcechecks

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

// hostMemoryImportsFind returns the imports that a file of hostFilesMemory
// must not have. Of this repository it imports t0 and t1 packages only that are not
// operating system access, as any
// other one may use the computer.
func hostMemoryImportsFind(files *token.FileSet, file *ast.File, relative string) []hostSite {
	var sites []hostSite
	for _, imported := range file.Imports {
		importPath, err := strconv.Unquote(imported.Path.Value)
		if err != nil {
			continue
		}
		ownPath, own := strings.CutPrefix(importPath, modulePath)
		first, _, _ := strings.Cut(importPath, "/")
		if own && !hostMemoryImportAllowed(ownPath) || slices.Contains(hostImportsMemoryRefused, first) {
			sites = append(sites, hostSite{siteFile: relative, siteLine: files.Position(imported.Pos()).Line, siteFunction: "import", siteUse: importPath})
		}
	}
	return sites
}

// hostMemoryImportAllowed reports whether a host in memory may import the package
// folder. The module that go.mod requires still has the old names of its folders.
func hostMemoryImportAllowed(folder string) bool {
	if strings.HasPrefix(folder, "t0-cx-library-driver/") {
		return strings.Contains(folder, "-cx-core-")
	}
	return (strings.HasPrefix(folder, "t0-") || strings.HasPrefix(folder, "t1-")) && !strings.Contains(folder, "-cx-operating-system-access-")
}
