package sourcechecks

import (
	"go/ast"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

// hostMemoryImportsFind returns the imports that a file of hostPackagesMemory
// must not have. Of this repository it imports core packages only, as any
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
		if own && !strings.Contains(ownPath, "-cx-core-") || slices.Contains(hostImportsMemoryRefused, first) {
			sites = append(sites, hostSite{siteFile: relative, siteLine: files.Position(imported.Pos()).Line, siteFunction: "import", siteUse: importPath})
		}
	}
	return sites
}
