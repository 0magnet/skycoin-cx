package hostpath

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// pathRefusalCodeOf returns the code of the HostPathRefusal in err, or 0.
func pathRefusalCodeOf(err error) HostPathRefusalCode {
	var refusal *HostPathRefusal
	if errors.As(err, &refusal) {
		return refusal.HostPathRefusalCode
	}
	return 0
}

// Every constructor refuses an empty path, a NUL byte, a path over 255 bytes
// and any byte that is not printable ASCII, and accepts 255 printable bytes.
func TestFunctionalHostPathConstructorsRefuse(t *testing.T) {
	constructors := []struct {
		constructorName string
		construct       func(string) error
	}{
		{"HostPathMakeFof", func(pathText string) error { _, err := HostPathMakeFof(pathText); return err }},
		{"DatabaseFileNew", func(pathText string) error { _, err := DatabaseFileNew(pathText); return err }},
		{"ProfileFileNew", func(pathText string) error { _, err := ProfileFileNew(pathText); return err }},
		{"CxBuildOutputFileMakeFof", func(pathText string) error { _, err := CxBuildOutputFileMakeFof(pathText); return err }},
		{"SourceFileNew", func(pathText string) error { _, err := SourceFileNew(pathText); return err }},
		{"NetCommandOutputFileMakeFof", func(pathText string) error { _, err := NetCommandOutputFileMakeFof(pathText); return err }},
		{"CxRuntimeExecutableDirectoryMakeFof", func(pathText string) error { _, err := CxRuntimeExecutableDirectoryMakeFof(pathText); return err }},
		{"HostTraceFileNew", func(pathText string) error { _, err := HostTraceFileNew(pathText); return err }},
		{"HostPathFileMakeFof", func(pathText string) error { _, err := HostPathFileMakeFof(pathText); return err }},
		{"ShellScriptFileNew", func(pathText string) error { _, err := ShellScriptFileNew(pathText); return err }},
		{"OutputDirectoryNew", func(pathText string) error { _, err := OutputDirectoryNew(pathText); return err }},
		{"SandboxRootNew", func(pathText string) error { _, err := SandboxRootNew(pathText); return err }},
		{"HostPathElementNameMakeFof", func(pathText string) error { _, err := HostPathElementNameMakeFof(pathText); return err }},
	}
	cases := []struct {
		caseName  string
		pathText  string
		wantCode  HostPathRefusalCode
		emptyOkay bool
	}{
		{"empty", "", HostPathRefusalCodeEmpty, true},
		{"NUL byte", "a\x00b", HostPathRefusalCodeNul, false},
		{"of 256 bytes", strings.Repeat("a", 256), HostPathRefusalCodeTooLong, false},
		{"of 255 bytes", strings.Repeat("a", 255), 0, false},
		{"with an accent", "café", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"in CJK", "日本", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with an emoji", "a\U0001f600", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with a tab", "a\tb", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x01", "a\x01b", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x1f", "a\x1fb", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with DEL", "a\x7fb", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with byte 0x80", "a\x80b", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"of 255 accented bytes", strings.Repeat("é", 127) + "a", HostPathRefusalCodeByteOutsidePrintableAscii, false},
		{"with a space and tildes", "my file~ (2) !#$%&'+,;=@[]^_`{}~", 0, false},
	}
	for _, constructor := range constructors {
		for _, testCase := range cases {
			wantCode := testCase.wantCode
			switch {
			case constructor.constructorName == "SandboxRootNew" && testCase.emptyOkay:
				wantCode = 0
			case constructor.constructorName == "HostPathElementNameMakeFof" && testCase.emptyOkay:
				wantCode = HostPathRefusalCodeElementUnsafe
			}
			if gotCode := pathRefusalCodeOf(constructor.construct(testCase.pathText)); gotCode != wantCode {
				t.Errorf("%s with a path %s: refusal code %d, want %d", constructor.constructorName, testCase.caseName, gotCode, wantCode)
			}
		}
	}
	_, err := HostPathMakeFof("ab/cé")
	if want := `path "ab/cé" holds byte 0xc3 at offset 4, a path below the project, working or system directory holds only printable ASCII, 0x20 to 0x7e`; err == nil || err.Error() != want {
		t.Errorf("HostPathMakeFof of a non-ASCII path: %v, want %s", err, want)
	}
	_, err = HostPathMakeFof(strings.Repeat("a", 256))
	if want := "path of 256 bytes is longer than 255"; err == nil || err.Error() != want {
		t.Errorf("HostPathMakeFof of 256 bytes: %v, want %s", err, want)
	}
}

// A file path refuses a path that names a directory, and an element refuses
// anything that is not one plain name, such as "..".
func TestFunctionalHostPathFileAndElementRefuse(t *testing.T) {
	fileConstructors := map[string]func(string) error{
		"DatabaseFileNew":          func(pathText string) error { _, err := DatabaseFileNew(pathText); return err },
		"ProfileFileNew":           func(pathText string) error { _, err := ProfileFileNew(pathText); return err },
		"CxBuildOutputFileMakeFof": func(pathText string) error { _, err := CxBuildOutputFileMakeFof(pathText); return err },
		"SourceFileNew":            func(pathText string) error { _, err := SourceFileNew(pathText); return err },
		"NetCommandOutputFileMakeFof": func(pathText string) error {
			_, err := NetCommandOutputFileMakeFof(pathText)
			return err
		},
		"HostTraceFileNew":    func(pathText string) error { _, err := HostTraceFileNew(pathText); return err },
		"HostPathFileMakeFof": func(pathText string) error { _, err := HostPathFileMakeFof(pathText); return err },
		"ShellScriptFileNew":  func(pathText string) error { _, err := ShellScriptFileNew(pathText); return err },
	}
	for constructorName, construct := range fileConstructors {
		for _, pathText := range []string{"out/", "out/.", "out/..", ".", ".."} {
			if err := construct(pathText); pathRefusalCodeOf(err) != HostPathRefusalCodeDirectory {
				t.Errorf("%s(%q): %v, want a directory refusal", constructorName, pathText, err)
			}
		}
		if err := construct("out/program.cximage"); err != nil {
			t.Errorf("%s of a plain file path: %v", constructorName, err)
		}
	}
	for _, elementText := range []string{"", "..", ".", "a/b", `a\b`, "/a", "../up"} {
		_, err := HostPathElementNameMakeFof(elementText)
		if pathRefusalCodeOf(err) != HostPathRefusalCodeElementUnsafe || !strings.Contains(err.Error(), "unsafe name") {
			t.Errorf("HostPathElementNameMakeFof(%q): %v, want an unsafe name refusal", elementText, err)
		}
	}
	outputDirectory, err := OutputDirectoryNew("saved")
	if err != nil {
		t.Fatal(err)
	}
	element, err := HostPathElementNameMakeFof("main.cx")
	if err != nil {
		t.Fatal(err)
	}
	sourceDirectory, err := outputDirectory.SourceDirectoryJoin()
	if err != nil {
		t.Fatal(err)
	}
	filePath, err := sourceDirectory.ChildFileJoin(element)
	if err != nil || filePath.HostPathTextReadFof() != filepath.Join("saved", "src", "main.cx") {
		t.Errorf("ChildFileJoin: %q %v, want %q", filePath.HostPathTextReadFof(), err, filepath.Join("saved", "src", "main.cx"))
	}
	coreDirectory, err := CxRuntimeExecutableDirectoryMakeFof("bin")
	if err != nil {
		t.Fatal(err)
	}
	corePath, err := coreDirectory.CxRuntimeExecutableFilePathJoinFof("cxcore-cipher")
	if err != nil || corePath.HostPathTextReadFof() != filepath.Join("bin", "cxcore-cipher") {
		t.Errorf("CxRuntimeExecutableFilePathJoinFof: %q %v, want %q", corePath.HostPathTextReadFof(), err, filepath.Join("bin", "cxcore-cipher"))
	}
	if _, err := coreDirectory.CxRuntimeExecutableFilePathJoinFof(strings.Repeat("c", 252)); pathRefusalCodeOf(err) != HostPathRefusalCodeTooLong {
		t.Errorf("CxRuntimeExecutableFilePathJoinFof over 255 bytes: %v, want a length refusal", err)
	}
}

// The workspace comes from the flag, else CXPATH, else cx in the home
// directory. An unset CXPATH never gives a root of "/", so the source
// directory is never "/src". A home that is not printable ASCII is a system
// path above the workspace, so it is allowed.
func TestFunctionalHostPathWorkspaceRootResolve(t *testing.T) {
	home := t.TempDir()
	homeRead := func() (string, error) { return home, nil }
	noHomeRead := func() (string, error) { return "", errors.New("$HOME is not defined") }
	emptyHomeRead := func() (string, error) { return "", nil }
	flagDirectory := t.TempDir()
	nonAsciiHome := filepath.Join(t.TempDir(), "jos\u00e9")
	baseTableTestReset(t, "")

	cases := []struct {
		caseName        string
		flagText        string
		environmentText string
		homeRead        func() (string, error)
		wantSource      string
	}{
		{"flag before CXPATH", flagDirectory, "/environment", homeRead, filepath.Join(flagDirectory, "src")},
		{"CXPATH before home", "", "/environment", homeRead, filepath.Join("/environment", "src")},
		{"home when CXPATH is unset", "", "", homeRead, filepath.Join(home, "cx", "src")},
		{"no home", "", "", noHomeRead, ""},
		{"empty home", "", "", emptyHomeRead, ""},
		{"NUL in CXPATH", "", "a\x00b", homeRead, ""},
		{"non-ASCII home", "", "", func() (string, error) { return nonAsciiHome, nil }, filepath.Join(nonAsciiHome, "cx", "src")},
	}
	for _, testCase := range cases {
		workspaceRoot, err := WorkspaceRootResolve(testCase.flagText, testCase.environmentText, testCase.homeRead)
		if testCase.wantSource == "" {
			if err == nil {
				t.Errorf("%s: resolved %q, want an error", testCase.caseName, workspaceRoot.parts.text())
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", testCase.caseName, err)
			continue
		}
		sourceDirectory, err := workspaceRoot.SourceDirectoryJoin()
		if err != nil || sourceDirectory.HostPathTextReadFof() != testCase.wantSource {
			t.Errorf("%s: source directory %q %v, want %q", testCase.caseName, sourceDirectory.HostPathTextReadFof(), err, testCase.wantSource)
		}
	}
}

// The zero SandboxRoot and an empty --sandbox are the working directory.
func TestFunctionalHostPathSandboxRootWorkingDirectory(t *testing.T) {
	sandboxRoot, err := SandboxRootNew("")
	if err != nil || sandboxRoot.HostPathTextReadFof() != "." || (SandboxRoot{}).HostPathTextReadFof() != "." {
		t.Errorf("SandboxRootNew(\"\"): %q %v, want \".\"", sandboxRoot.HostPathTextReadFof(), err)
	}
	sandboxRoot, err = SandboxRootNew("box")
	if err != nil || sandboxRoot.HostPathTextReadFof() != "box" {
		t.Errorf("SandboxRootNew(\"box\"): %q %v", sandboxRoot.HostPathTextReadFof(), err)
	}
}

// baseTableTestReset empties the base table for one test, with
// workingDirectoryText as the working directory, and returns the warnings it
// prints. The table is restored when the test ends.
func baseTableTestReset(t *testing.T, workingDirectoryText string) *strings.Builder {
	t.Helper()
	baseTable.lock.Lock()
	savedRows, savedGidOfRow, savedWarnedText := baseTable.rows, baseTable.gidOfRow, baseTable.warnedText
	savedWarningWriter, savedWorkingDirectoryRead := baseTable.warningWriter, baseTable.workingDirectoryRead
	warnings := &strings.Builder{}
	baseTable.rows, baseTable.gidOfRow, baseTable.warnedText = []baseRow{{}}, map[baseRow]HostPathBaseDirectoryGid{}, map[string]bool{}
	baseTable.warningWriter = warnings
	baseTable.workingDirectoryRead = func() (string, error) { return workingDirectoryText, nil }
	baseTable.lock.Unlock()
	t.Cleanup(func() {
		baseTable.lock.Lock()
		baseTable.rows, baseTable.gidOfRow, baseTable.warnedText = savedRows, savedGidOfRow, savedWarnedText
		baseTable.warningWriter, baseTable.workingDirectoryRead = savedWarningWriter, savedWorkingDirectoryRead
		baseTable.lock.Unlock()
	})
	return warnings
}

// A path is split at the project or working folder it is below, else at its
// system directory. The part below is printable ASCII of at most 255 bytes,
// and the part above may hold any byte but NUL, with one warning per
// non-ASCII prefix (Synth, dev group 2026-12-09, docs/HostPaths.md).
func TestFunctionalHostPathBaseSplit(t *testing.T) {
	root := t.TempDir()
	working := filepath.Join(root, "wörk")
	workspace := filepath.Join(root, "höme", "cx")
	system := filepath.Join(root, "tmpé")
	cache := filepath.Join(root, "cäche", "cx", "cores", "key")
	project := filepath.Join(root, "prøject")
	warnings := baseTableTestReset(t, working)
	if _, err := WorkspaceRootResolve("", workspace, nil); err != nil {
		t.Fatalf("a workspace below a non-ASCII home: %v", err)
	}
	coreDirectory, err := CxRuntimeExecutableDirectoryMakeFof(cache)
	if err != nil {
		t.Fatalf("a non-ASCII cores cache: %v", err)
	}

	cases := []struct {
		caseName string
		pathText string
		wantCode HostPathRefusalCode
		wantBase string
	}{
		{"relative", filepath.Join("sub", "main.cx"), 0, ""},
		{"relative with a non-ASCII directory", filepath.Join("dé", "main.cx"), HostPathRefusalCodeByteOutsidePrintableAscii, ""},
		{"below the working folder", filepath.Join(working, "sub", "main.cx"), 0, working},
		{"non-ASCII below the working folder", filepath.Join(working, "süb", "main.cx"), HostPathRefusalCodeByteOutsidePrintableAscii, ""},
		{"the working folder itself", working, 0, working},
		{"a sibling that shares a prefix", working + "er" + string(filepath.Separator) + "main.cx", 0, working + "er"},
		{"below the workspace", filepath.Join(workspace, "src", "library", "a.cx"), 0, workspace},
		{"non-ASCII below the workspace", filepath.Join(workspace, "src", "lïb", "a.cx"), HostPathRefusalCodeByteOutsidePrintableAscii, ""},
		{"a system file", filepath.Join(system, "cx-llvm-1"), 0, system},
		{"a second system file", filepath.Join(system, "cx-llvm-2"), 0, system},
		{"a non-ASCII system file name", filepath.Join(system, "fïle"), HostPathRefusalCodeByteOutsidePrintableAscii, ""},
		{"255 bytes below the workspace", filepath.Join(workspace, strings.Repeat("a", 255)), 0, workspace},
		{"256 bytes below the workspace", filepath.Join(workspace, strings.Repeat("a", 256)), HostPathRefusalCodeTooLong, ""},
		{"a system file of 255 bytes", filepath.Join(system, strings.Repeat("s", 255)), 0, system},
		{"a system file of 256 bytes", filepath.Join(system, strings.Repeat("s", 256)), HostPathRefusalCodeTooLong, ""},
		{"a NUL in the system part", filepath.Join(system+"\x00", "a"), HostPathRefusalCodeNul, ""},
	}
	for _, testCase := range cases {
		path, err := HostPathMakeFof(testCase.pathText)
		if gotCode := pathRefusalCodeOf(err); gotCode != testCase.wantCode {
			t.Errorf("%s: HostPathMakeFof(%q): %v, want code %d", testCase.caseName, testCase.pathText, err, testCase.wantCode)
			continue
		}
		if err != nil {
			continue
		}
		if path.HostPathTextReadFof() != testCase.pathText || baseTextOf(path.parts.baseGid) != testCase.wantBase {
			t.Errorf("%s: HostPathMakeFof(%q) is %q below %q, want below %q", testCase.caseName, testCase.pathText, path.HostPathTextReadFof(), baseTextOf(path.parts.baseGid), testCase.wantBase)
		}
	}

	if _, err := HostPathMakeFof(filepath.Join(working, "süb", "main.cx")); err == nil || !strings.Contains(err.Error(), "at offset "+strconv.Itoa(len(working)+2)) {
		t.Errorf("non-ASCII below the working folder: %v, want the offset of the byte in the whole path", err)
	}
	if _, err := HostPathMakeFof(filepath.Join(workspace, strings.Repeat("a", 256))); err == nil || !strings.Contains(err.Error(), "is 256 bytes below "+strconv.Quote(workspace)) {
		t.Errorf("256 bytes below the workspace: %v, want the length below the workspace", err)
	}
	corePath, err := coreDirectory.CxRuntimeExecutableFilePathJoinFof("cxcore-cipher")
	if err != nil || corePath.HostPathTextReadFof() != filepath.Join(cache, "cxcore-cipher") || baseTextOf(corePath.parts.baseGid) != cache {
		t.Errorf("CxRuntimeExecutableFilePathJoinFof in the cache: %q %v, want %q below the cache", corePath.HostPathTextReadFof(), err, filepath.Join(cache, "cxcore-cipher"))
	}
	if _, err := coreDirectory.CxRuntimeExecutableFilePathJoinFof("cöre"); pathRefusalCodeOf(err) != HostPathRefusalCodeByteOutsidePrintableAscii {
		t.Errorf("CxRuntimeExecutableFilePathJoinFof of a non-ASCII core: %v, want a refusal", err)
	}

	// The directory a source argument names is the project folder, so a
	// non-ASCII directory below it is refused.
	if sourceFile, err := SourceFileInDirectoryNew(project, filepath.Join(project, "sub", "a.cx")); err != nil || sourceFile.HostPathTextReadFof() != filepath.Join(project, "sub", "a.cx") {
		t.Errorf("a file below a source directory: %q %v", sourceFile.HostPathTextReadFof(), err)
	}
	if _, err := SourceFileInDirectoryNew(project, filepath.Join(project, "süb", "a.cx")); pathRefusalCodeOf(err) != HostPathRefusalCodeByteOutsidePrintableAscii {
		t.Errorf("a non-ASCII directory below a source directory: %v, want a refusal", err)
	}
	if _, err := SourceFileInDirectoryNew("", filepath.Join(project+"2", "süb", "a.cx")); err != nil {
		t.Errorf("a file argument outside every project: %v, want its directory taken as a system path", err)
	}
	sandboxRoot, err := SandboxRootNew(filepath.Join(system, "box"))
	if err != nil || sandboxRoot.HostPathTextReadFof() != filepath.Join(system, "box") {
		t.Errorf("a sandbox below a non-ASCII system directory: %q %v", sandboxRoot.HostPathTextReadFof(), err)
	}
	if _, err := HostPathMakeFof(filepath.Join(system, "box", "dé", "a")); pathRefusalCodeOf(err) != HostPathRefusalCodeByteOutsidePrintableAscii {
		t.Errorf("non-ASCII below the sandbox root: %v, want a refusal", err)
	}

	// A core name with a directory stays below the cache, so its non-ASCII
	// directory is refused, while a path in the cache that no core directory
	// joins is a system path of its own.
	if _, err := coreDirectory.CxRuntimeExecutableFilePathJoinFof(filepath.Join("süb", "core")); pathRefusalCodeOf(err) != HostPathRefusalCodeByteOutsidePrintableAscii {
		t.Errorf("CxRuntimeExecutableFilePathJoinFof of a non-ASCII directory: %v, want a refusal", err)
	}
	if path, err := HostPathMakeFof(filepath.Join(cache, "süb", "core")); err != nil || baseTextOf(path.parts.baseGid) != filepath.Join(cache, "süb") {
		t.Errorf("a file below the cache by its whole path: %v, want its directory as the base", err)
	}
	outputDirectory, err := OutputDirectoryNew(filepath.Join(system, "out"))
	if err != nil {
		t.Fatal(err)
	}
	if path, err := HostPathMakeFof(filepath.Join(system, "out", "süb", "a")); err != nil || baseTextOf(path.parts.baseGid) != filepath.Join(system, "out", "süb") {
		t.Errorf("a file below an output directory by its whole path: %v, want its directory as the base", err)
	}
	if path, err := outputDirectory.SourceDirectoryJoin(); err != nil || path.HostPathTextReadFof() != filepath.Join(system, "out", "src") {
		t.Errorf("SourceDirectoryJoin below a system directory: %q %v", path.HostPathTextReadFof(), err)
	}
	// Each base is one row, however many paths are split against it.
	if rowCount := len(baseTable.rows); rowCount != 12 {
		t.Errorf("the base table has %d rows, want 12", rowCount)
	}
	var wantWarnings strings.Builder
	for _, prefix := range []string{working, filepath.Join(root, "h\u00f6me"), filepath.Join(root, "c\u00e4che"), working + "er", system, project, project + "2"} {
		fmt.Fprintf(&wantWarnings, "warning: host path %q holds bytes that are not printable ASCII, which are allowed only above the project and working folder, see docs/HostPaths.md\n", prefix)
	}
	if warnings.String() != wantWarnings.String() {
		t.Errorf("warnings\n%s\nwant\n%s", warnings.String(), wantWarnings.String())
	}
}

// A working directory is a base of its own, also inside a project base
// registered before it.
func TestFunctionalHostPathBaseSplitWorkingDirectory(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "ws")
	baseTableTestReset(t, root)
	if _, err := WorkspaceRootResolve("", workspace, nil); err != nil {
		t.Fatal(err)
	}
	working := filepath.Join(workspace, "wörk")
	baseTable.lock.Lock()
	baseTable.workingDirectoryRead = func() (string, error) { return working, nil }
	baseTable.lock.Unlock()
	if path, err := HostPathMakeFof(filepath.Join(working, "a.cx")); err != nil || baseTextOf(path.parts.baseGid) != working {
		t.Errorf("a file below a working directory inside the workspace: %v, want the working directory as the base", err)
	}
}

// A file directly in a root directory is split after the root separator, so
// a name of 255 bytes there is within the limit. A root working directory
// holds every absolute path of its volume.
func TestFunctionalHostPathBaseSplitRootFile(t *testing.T) {
	volumeRoot := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)
	baseTableTestReset(t, "")
	pathText := volumeRoot + strings.Repeat("r", 255)
	if path, err := HostPathMakeFof(pathText); err != nil || path.HostPathTextReadFof() != pathText || baseTextOf(path.parts.baseGid) != volumeRoot {
		t.Errorf("a file of 255 bytes in %q: %v, want it accepted below the root", volumeRoot, err)
	}
	baseTable.lock.Lock()
	baseTable.workingDirectoryRead = func() (string, error) { return volumeRoot, nil }
	baseTable.lock.Unlock()
	if _, err := HostPathMakeFof(volumeRoot + filepath.Join("s\u00fcb", "a")); pathRefusalCodeOf(err) != HostPathRefusalCodeByteOutsidePrintableAscii {
		t.Errorf("non-ASCII below a root working directory: %v, want a refusal", err)
	}
}
