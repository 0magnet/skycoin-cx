package embedding

import (
	"errors"
	"strings"
	"testing"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	parsing "github.com/skycoin/skycoin-cx/t2-cx-compiler-source-to-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
)

// The caller gives the compiler the files of an imported package, the names
// their errors print, the target and the timers, so none come from the disk.
func TestFunctionalCompileHostPackages(t *testing.T) {
	packageText := "package shape\n\nfunc Side() (side i32) {\n\tside = 4\n}\n"
	stages := 0
	compile := func() (*ast.CXProgram, []string, error) {
		prgrm := CxAstWithPackagesMakeFof()
		prgrm.ProgramLibrariesEnabled = LibrariesDefault()
		prgrm.CxIrState.CxIrStateCompileTarget.CompileTargetOS = "plan9"
		prgrm.CxIrState.CxIrStateCompileHost = ast.CompileHost{
			CompileHostPackageRead: func(_ *ast.CXProgram, importPath syspackages.PackageImportPathText) ([]ast.CompileSource, error) {
				if importPath != "memory/shape" {
					return nil, errors.New("no such package in memory")
				}
				return []ast.CompileSource{{CompileSourcePath: "memory/shape.cx", CompileSourceText: packageText}}, nil
			},
			CompileHostStageBegin: func(ast.CompileStageText) { stages++ },
			CompileHostStageEnd:   func(ast.CompileStageText) { stages-- },
		}
		source := "package main\n\nimport \"memory/shape\"\n\nfunc main() {\n\t#if cx.OS == \"plan9\" {\n\t\ti32.print(shape.Side())\n\t}\n}\n"
		lines, err := CxSourcesIntoCxAstCompileFon(prgrm, LibrariesConstantTableMakeFof(), []ast.CXSourceFilePathText{"main.cx"}, []string{source})
		return prgrm, lines, err
	}
	prgrm, lines, err := compile()
	if err != nil {
		t.Fatalf("%v, %q", err, lines)
	}
	if code, printed := embeddingOldLoopRun(t, prgrm); code != 0 || printed != "4\n" {
		t.Errorf("exit %d, printed %q", code, printed)
	}
	if stages != 0 {
		t.Errorf("%d more stages began than ended", stages)
	}
	packageText = "package shape\n\nfunc Side() (side i32) {\n\tside = missing\n}\n"
	if _, lines, err := compile(); err == nil || !strings.HasPrefix(lines[0], "error: memory/shape.cx:4") {
		t.Errorf("%v, %q", err, lines)
	}
}

// The compiler of a caller that gives it nothing reads no file and refuses
// to guess the system of the program.
func TestFunctionalCompileHostMissing(t *testing.T) {

	for source, want := range map[string]string{
		"package main\n\nimport \"shape\"\n\nfunc main() {\n}\n":              "the caller of the compiler reads no packages",
		"package main\n\nfunc main() {\n\t#if cx.OS == \"linux\" {\n\t}\n}\n": "the caller of the compiler gives no cx.OS",
	} {
		prgrm := CxAstWithPackagesMakeFof()
		compileState := astbuild.CxCompileStateMakeFof(prgrm, LibrariesConstantTableMakeFof())
		CompilerStateReset(compileState)
		prgrm.CxIrState.CxIrStateCompileHost, prgrm.CxIrState.CxIrStateCompileTarget = ast.CompileHost{}, ast.CompileTarget{}
		err := parsing.SourceStringsParseQuiet(compileState, []string{source}, []ast.CXSourceFilePathText{"main.cx"})
		if err == nil || !strings.Contains(strings.Join(compileErrorTexts(compileState.CxCompileStateAst), "\n"), want) {
			t.Errorf("%v, %q, want %q", err, compileErrorTexts(compileState.CxCompileStateAst), want)
		}
	}
}

// While one compile reads a package, another compile goes from start to end.
// Neither changes the other, as each has a compile state of its own.
func TestFunctionalCompileInsideCompile(t *testing.T) {
	constants := LibrariesConstantTableMakeFof()
	inside := CxAstWithPackagesMakeFof()
	inside.ProgramLibrariesEnabled = LibrariesDefault()
	outside := CxAstWithPackagesMakeFof()
	outside.ProgramLibrariesEnabled = LibrariesDefault()
	outside.CxIrState.CxIrStateCompileHost = ast.CompileHost{
		CompileHostPackageRead: func(*ast.CXProgram, syspackages.PackageImportPathText) ([]ast.CompileSource, error) {
			source := "package main\n\nvar count i32 = 8\n\nfunc main() { global count\n\tcount = count + 1\n\ti32.print(count)\n}\n"
			lines, err := CxSourcesIntoCxAstCompileFon(inside, constants, []ast.CXSourceFilePathText{"inside.cx"}, []string{source})
			if err != nil {
				t.Errorf("%v, %q", err, lines)
			}
			return []ast.CompileSource{{CompileSourcePath: "memory/shape.cx", CompileSourceText: "package shape\n\nfunc Side() (side i32) {\n\tside = 4\n}\n"}}, nil
		},
	}
	source := "package main\n\nimport \"memory/shape\"\n\nvar total i32 = 2\n\nfunc main() { global total\n\ttotal = total + shape.Side()\n\ti32.print(total)\n}\n"
	if lines, err := CxSourcesIntoCxAstCompileFon(outside, constants, []ast.CXSourceFilePathText{"outside.cx"}, []string{source}); err != nil {
		t.Fatalf("%v, %q", err, lines)
	}
	for prgrm, want := range map[*ast.CXProgram]string{outside: "6\n", inside: "9\n"} {
		if code, printed := embeddingOldLoopRun(t, prgrm); code != 0 || printed != want {
			t.Errorf("exit %d, printed %q, want %q", code, printed, want)
		}
	}
}
