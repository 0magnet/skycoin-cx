// Package compilehost gives the compiler what it needs of the computer, the
// files of imported packages, the timers of a profile and the target.
package compilehost

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	syspackages "github.com/skycoin/skycoin-cx/t0-cx-compiler-built-in-package-names"
	"github.com/skycoin/skycoin-cx/t0-cx-library-driver/t0-cx-core-hostpath"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	profiling "github.com/skycoin/skycoin-cx/t1-cx-operating-system-access-cpu-and-memory-profile-files"
	sourceargs "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-source-file-arguments"
)

// CompileHostProvide gives prgrm the files, timers and target of this
// computer where the caller set none of its own.
func CompileHostProvide(prgrm *ast.CXProgram) {
	host := &prgrm.CxIrState.CxIrStateCompileHost
	if host.CompileHostPackageRead == nil {
		host.CompileHostPackageRead = packageSourcesRead
	}
	if host.CompileHostStageBegin == nil && host.CompileHostStageEnd == nil {
		host.CompileHostStageBegin = func(stage ast.CompileStageText) { profiling.ProfileStart(profiling.ProfileTimedStepName(stage)) }
		host.CompileHostStageEnd = func(stage ast.CompileStageText) { profiling.ProfileStop(profiling.ProfileTimedStepName(stage)) }
	}
	target := &prgrm.CxIrState.CxIrStateCompileTarget
	if target.CompileTargetOS == "" {
		target.CompileTargetOS = ast.CompileTargetOperatingSystemName(runtime.GOOS)
	}
	if target.CompileTargetArch == "" {
		target.CompileTargetArch = ast.CompileTargetArchitectureName(runtime.GOARCH)
	}
}

// sourcePathDefault is the import directory of a program whose host set no
// ProgramSourcePath, the $CXPATH/src/ of an unset CXPATH.
const sourcePathDefault = "/src/"

// sourcePath is the directory the imports of prgrm resolve under.
func sourcePath(prgrm *ast.CXProgram) string {
	if prgrm.ProgramSourcePath == (hostpath.HostPath{}) {
		return sourcePathDefault
	}
	return prgrm.ProgramSourcePath.HostPathTextReadFof()
}

// packageSourcesRead reads the .cx files of the directory of importPath. The
// directory and every file are validated host paths.
func packageSourcesRead(prgrm *ast.CXProgram, importPath syspackages.PackageImportPathText) ([]ast.CompileSource, error) {
	directoryText := filepath.Join(sourcePath(prgrm), string(importPath))
	directory, err := hostpath.HostPathMakeFof(directoryText)
	if err != nil {
		return nil, importErrorShown(prgrm, directoryText, err)
	}
	_, sourceFiles, sourceCode, err := sourceargs.ProjectDirectoryParse([]string{directory.HostPathTextReadFof()}, false, hostpath.SourceFileInDirectoryNew)
	if err != nil {
		return nil, importErrorShown(prgrm, directoryText, err)
	}
	sources := make([]ast.CompileSource, len(sourceCode))
	var readError error
	for index, file := range sourceCode {
		sourceBytes, err := io.ReadAll(file)
		readError = errors.Join(readError, err, file.Close())
		sources[index] = ast.CompileSource{CompileSourcePath: sourcePathShown(prgrm, sourceFiles[index].HostPathTextReadFof()), CompileSourceText: string(sourceBytes)}
	}
	if readError != nil {
		return nil, importErrorShown(prgrm, directoryText, readError)
	}
	return sources, nil
}

// sourcePathShown is path relative to the working directory, or to the parent
// of the source path as $CXPATH/..., so errors do not depend on where the program is.
func sourcePathShown(prgrm *ast.CXProgram, path string) ast.CXSourceFilePathText {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, path); err == nil && filepath.IsLocal(rel) {
			return ast.CXSourceFilePathText(filepath.ToSlash(rel))
		}
	}
	if root, err := filepath.Abs(filepath.Dir(sourcePath(prgrm))); err == nil {
		if rel, err := filepath.Rel(root, path); err == nil && filepath.IsLocal(rel) {
			return ast.CXSourceFilePathText("$CXPATH/" + filepath.ToSlash(rel))
		}
	}
	return ast.CXSourceFilePathText(filepath.ToSlash(path))
}

// importErrorShown is err, which reading directoryText returned, with the
// directory as sourcePathShown prints it.
func importErrorShown(prgrm *ast.CXProgram, directoryText string, err error) error {
	shown := string(sourcePathShown(prgrm, directoryText))
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New(shown + ": source file or library not found")
	}
	return errors.New(strings.ReplaceAll(err.Error(), directoryText, shown))
}
