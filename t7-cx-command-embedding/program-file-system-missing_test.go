package embedding

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// A host that enables the file library and sets no ProgramFileSystem gives a
// program file commands that fail, and an empty working directory.
func TestFunctionalProgramFileSystemMissing(t *testing.T) {
	prgrm := CxAstWithPackagesMakeFof()
	prgrm.ProgramLibrariesEnabled = LibrariesDefault()
	prgrm.ProgramLibrariesEnabled[opcodetable.LibraryCodeFile] = true
	source := `package main
import "sys/os"
func main() {
	printf("create %d\n", os.FileCreateFon("a.txt"))
	printf("open %d\n", os.FileWithReadAccessOpenFon("a.txt"))
	printf("open read write %d\n", os.FileWithReadWriteAccessOpenFon("a.txt"))
	printf("remove %v\n", os.FileRemoveFon("a.txt"))
	printf("directory create %v\n", os.DirectoryTreeCreateFon("d"))
	printf("directory remove %v\n", os.DirectoryTreeRemoveFon("d"))
	names, listed := os.DirectoryEntryNamesReadFof(".")
	printf("directory list [%s] %v\n", names, listed)
	printf("directory [%s]\n", os.WorkingDirectoryPathReadFof())
}
`
	if errorLines, err := CxSourcesIntoCxAstCompileFon(prgrm, LibrariesConstantTableMakeFof(), []ast.CXSourceFilePathText{"file-system-missing.cx"}, []string{source}); err != nil {
		t.Fatalf("%v %q", err, errorLines)
	}
	const want = "create -1\nopen -1\nopen read write -1\nremove false\ndirectory create false\ndirectory remove false\ndirectory list [] false\ndirectory []\n"
	if code, printed := embeddingOldLoopRun(t, prgrm); code != 0 || printed != want {
		t.Errorf("code %d, printed %q", code, printed)
	}
}
