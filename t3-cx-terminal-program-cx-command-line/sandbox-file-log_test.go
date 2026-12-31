package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sandboxFileLogCase is one statement of a sandbox program and the texts its
// part of the output, file log included, must and must not hold.
type sandboxFileLogCase struct {
	sandboxFileLogStatement string
	sandboxFileLogWant      []string
	sandboxFileLogAbsent    []string
}

// sandboxFileLogOpen opens path with os.FileOpenWithReadAccess and prints the handle.
func sandboxFileLogOpen(path string, want ...string) sandboxFileLogCase {
	return sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileOpenWithReadAccess(" + sandboxCxQuote(path) + "))", sandboxFileLogWant: want}
}

// sandboxFileLogFixture makes dir/sandbox and dir/outside/secret.txt.
func sandboxFileLogFixture(t *testing.T) (sandbox string, outside string) {
	t.Helper()
	dir := t.TempDir()
	sandbox = filepath.Join(dir, "sandbox")
	outside = filepath.Join(dir, "outside")
	for _, d := range []string{sandbox, outside} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	return sandbox, outside
}

// sandboxFileLogOutsideCheck fails unless outside holds only secret.txt as
// the fixture wrote it.
func sandboxFileLogOutsideCheck(t *testing.T, outside string) {
	t.Helper()
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 1 {
		t.Errorf("outside holds %d entries, %v", len(entries), err)
	}
	if content, err := os.ReadFile(filepath.Join(outside, "secret.txt")); err != nil || string(content) != "secret" {
		t.Errorf("outside secret.txt is %q, %v", content, err)
	}
}

// sandboxFileLogSource is a program that turns the file log on and runs
// each case after a line naming it.
func sandboxFileLogSource(cases []sandboxFileLogCase) string {
	var source strings.Builder
	source.WriteString("package main\n\nimport \"sys/os\"\n\nfunc main() {\n\tvar text str\n\tvar ok bool\n\tvar file i32\n\tos.FileAccessLogSetEnabled(true)\n")
	for index, fileLogCase := range cases {
		fmt.Fprintf(&source, "\tprintf(\"case %d\\n\")\n\t%s\n", index, fileLogCase.sandboxFileLogStatement)
	}
	source.WriteString("\tprintf(\"case end\\n\")\n}\n")
	return source.String()
}

// sandboxFileLogCommand is the cx run of the program at programPath in
// sandbox, the cx that CX_EXECUTION_RECORDS_CX names or the test binary.
func sandboxFileLogCommand(sandbox string, programPath string, backing string) *exec.Cmd {
	executable, environment := programRunExecutable()
	cmd := exec.Command(executable, "--enable=file", "--file-system="+backing, "--sandbox", sandbox, programPath)
	cmd.Env = append(os.Environ(), environment...)
	return cmd
}

// sandboxFileLogCheck fails for each case whose part of output lacks a
// wanted text or holds an absent one.
func sandboxFileLogCheck(t *testing.T, cases []sandboxFileLogCase, output string) {
	t.Helper()
	for index, fileLogCase := range cases {
		start := strings.Index(output, fmt.Sprintf("case %d\n", index))
		end := strings.Index(output, fmt.Sprintf("case %d\n", index+1))
		if end < 0 {
			end = strings.Index(output, "case end\n")
		}
		if start < 0 || end < start {
			t.Fatalf("case %d (%s) has no output in:\n%s", index, fileLogCase.sandboxFileLogStatement, output)
		}
		part := output[start:end]
		for _, want := range fileLogCase.sandboxFileLogWant {
			if !strings.Contains(part, want) {
				t.Errorf("%s: want %q in\n%s", fileLogCase.sandboxFileLogStatement, want, part)
			}
		}
		for _, absent := range fileLogCase.sandboxFileLogAbsent {
			if strings.Contains(part, absent) {
				t.Errorf("%s: %q in\n%s", fileLogCase.sandboxFileLogStatement, absent, part)
			}
		}
	}
}

// sandboxFileLogRun runs cases in sandbox on the file system backing and
// checks their output.
func sandboxFileLogRun(t *testing.T, sandbox string, backing string, cases []sandboxFileLogCase) {
	t.Helper()
	programPath := filepath.Join(filepath.Dir(sandbox), "p.cx")
	if err := os.WriteFile(programPath, []byte(sandboxFileLogSource(cases)), 0o644); err != nil {
		t.Fatal(err)
	}
	output, err := sandboxFileLogCommand(sandbox, programPath, backing).CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, output)
	}
	sandboxFileLogCheck(t, cases, string(output))
}

// A program path is refused for the rule it breaks, and an accepted one is
// cleaned as path.Clean cleans it before the file system sees it.
func TestIntegrationProgramSandboxPathCleanAndRefusal(t *testing.T) {
	sandbox, outside := sandboxFileLogFixture(t)
	if err := os.WriteFile(filepath.Join(sandbox, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	refused := map[string]string{
		"":             "empty",
		"a\x00b":       "contains a NUL byte",
		`C:\x`:         `contains '\', use '/'`,
		`\\server\x`:   `contains '\', use '/'`,
		`a\b`:          `contains '\', use '/'`,
		"/etc/passwd":  "absolute",
		"//server/x":   "absolute",
		"C:/x":         "has a volume name",
		"c:x":          "has a volume name",
		"z:":           "has a volume name",
		"..":           "leaves the sandbox",
		"../x":         "leaves the sandbox",
		"a/../../x":    "leaves the sandbox",
		"./../x":       "leaves the sandbox",
		"a/b/../../..": "leaves the sandbox",
	}
	var cases []sandboxFileLogCase
	for path, reason := range refused {
		cases = append(cases, sandboxFileLogOpen(path, "program path rejected: program path "+fmt.Sprintf("%q", path)+": "+reason, "\n-1\n"))
	}
	cleaned := map[string]string{
		"a.txt":       "a.txt",
		"d/a.txt":     "d/a.txt",
		"./a.txt":     "a.txt",
		"a/../b.txt":  "b.txt",
		"d//e/./f":    "d/e/f",
		"..a":         "..a",
		"a..":         "a..",
		"...":         "...",
		"d/..x/y.txt": "d/..x/y.txt",
		"a/b/../../c": "c",
		"a/./":        "a",
		"x/..":        ".",
		"./.":         ".",
		"a//":         "a",
		".x/../y":     "y",
		"a/..b/../c":  "a/c",
		"1/../2/3/..": "2",
		"9:x":         "9:x",
		"ab/..":       ".",
		"ab/../c":     "c",
	}
	for path, want := range cleaned {
		cases = append(cases, sandboxFileLogOpen(path, "FileOpen: Opening '"+want+"' in "))
	}
	cases = append(cases,
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileOpenWithReadAccess(\"a/../b.txt\") >= 0)", sandboxFileLogWant: []string{"\ntrue\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "text, ok = os.FileReadAllText(\"./b.txt\")\n\tprintf(\"%v %s\\n\", ok, text)", sandboxFileLogWant: []string{"\ntrue b\n"}},
	)
	sandboxFileLogRun(t, sandbox, "os", cases)
	sandboxFileLogOutsideCheck(t, outside)
}

// sandboxFileLogSymlink makes link point at target, or skips the test where
// the platform cannot make symlinks.
func sandboxFileLogSymlink(t *testing.T, target string, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
}

// A symlink in the sandbox that points out is never followed by any file
// operation, and os.FileRemove removes the symlink itself.
func TestIntegrationProgramSandboxSymlinkOut(t *testing.T) {
	sandbox, outside := sandboxFileLogFixture(t)
	sandboxFileLogSymlink(t, filepath.Join(outside, "secret.txt"), filepath.Join(sandbox, "link.txt"))
	sandboxFileLogSymlink(t, outside, filepath.Join(sandbox, "linkdir"))
	sandboxFileLogSymlink(t, filepath.Join(outside, "new.txt"), filepath.Join(sandbox, "dangling.txt"))
	escape := "path escapes from parent"
	var cases []sandboxFileLogCase
	for _, path := range []string{"link.txt", "linkdir/secret.txt", "dangling.txt", "linkdir/new.txt"} {
		quoted := sandboxCxQuote(path)
		cases = append(cases,
			sandboxFileLogOpen(path, escape, "\n-1\n"),
			sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(" + quoted + "))", sandboxFileLogWant: []string{escape, "\n-1\n"}},
			sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileOpenWithReadWriteAccess(" + quoted + "))", sandboxFileLogWant: []string{escape, "\n-1\n"}},
			sandboxFileLogCase{sandboxFileLogStatement: "text, ok = os.FileReadAllText(" + quoted + ")\n\tprintf(\"%v\\n\", ok)", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		)
	}
	cases = append(cases,
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"linkdir/secret.txt\"))", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryRemoveWithContents(\"linkdir/secret.txt\"))", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "text, ok = os.DirectoryReadEntryNames(\"linkdir\")\n\tprintf(\"%v\\n\", ok)", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryCreateWithParents(\"linkdir/new\"))", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"link.txt\"))", sandboxFileLogWant: []string{"\ntrue\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"dangling.txt\"))", sandboxFileLogWant: []string{"\ntrue\n"}},
		sandboxFileLogCase{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryRemoveWithContents(\"linkdir\"))", sandboxFileLogWant: []string{"\ntrue\n"}},
	)
	sandboxFileLogRun(t, sandbox, "os", cases)
	for _, name := range []string{"link.txt", "linkdir", "dangling.txt"} {
		if _, err := os.Lstat(filepath.Join(sandbox, name)); !os.IsNotExist(err) {
			t.Errorf("symlink %s is still there: %v", name, err)
		}
	}
	sandboxFileLogOutsideCheck(t, outside)
}

// os.FileOpenWithReadWriteAccess creates a missing file and keeps the content of an
// existing one, os.FileCreate truncates, and the file and directory functions
// refuse what they must, alike on the os and the memory backing.
func TestIntegrationProgramSandboxFileAndDirectoryOperations(t *testing.T) {
	for _, backing := range []string{"os", "memory"} {
		t.Run(backing, func(t *testing.T) { sandboxFileLogOperationsRun(t, backing) })
	}
}

// sandboxFileLogOperationsRun runs the file and directory cases on backing.
func sandboxFileLogOperationsRun(t *testing.T, backing string) {
	sandbox, outside := sandboxFileLogFixture(t)
	cases := []sandboxFileLogCase{
		{sandboxFileLogStatement: "file = os.FileOpenWithReadWriteAccess(\"rw.bin\")\n\tprintf(\"%v\\n\", file >= 0 && os.FileDescriptorWriteUi8(file, 97UB) && os.FileDescriptorWriteUi8(file, 98UB) && os.FileDescriptorWriteUi8(file, 99UB) && os.FileDescriptorClose(file))", sandboxFileLogWant: []string{"FileOpenReadWrite: Opening 'rw.bin'", "\ntrue\n"}},
		{sandboxFileLogStatement: "file = os.FileOpenWithReadWriteAccess(\"./rw.bin\")\n\tprintf(\"%v\\n\", file >= 0 && os.FileDescriptorWriteUi8(file, 88UB) && os.FileDescriptorClose(file))", sandboxFileLogWant: []string{"\ntrue\n"}},
		{sandboxFileLogStatement: "text, ok = os.FileReadAllText(\"rw.bin\")\n\tprintf(\"%s\\n\", text)", sandboxFileLogWant: []string{"\nXbc\n"}},
		{sandboxFileLogStatement: "file = os.FileOpenWithReadAccess(\"rw.bin\")\n\tprintf(\"%d\\n\", os.FileDescriptorSetOffset(file, -1L, 0))\n\tvar first ui8\n\tfirst, ok = os.FileDescriptorReadUi8(file)\n\tprintf(\"%d %v %d\\n\", first, ok, os.FileDescriptorSetOffset(file, 2L, 0))\n\tok = os.FileDescriptorClose(file)", sandboxFileLogWant: []string{"\n-1\n88 true 2\n"}},
		{sandboxFileLogStatement: "file = os.FileCreate(\"rw.bin\")\n\tprintf(\"%v\\n\", file >= 0 && os.FileDescriptorClose(file))", sandboxFileLogWant: []string{"FileCreate: Creating 'rw.bin'", "\ntrue\n"}},
		{sandboxFileLogStatement: "text, ok = os.FileReadAllText(\"rw.bin\")\n\tprintf(\"%v [%s]\\n\", ok, text)", sandboxFileLogWant: []string{"\ntrue []\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"rw.bin\"))", sandboxFileLogWant: []string{"FileRemove: Removing 'rw.bin'", "\ntrue\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"rw.bin\"))", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryCreateWithParents(\"a//b/./c\"))", sandboxFileLogWant: []string{"DirectoryCreate: Creating 'a/b/c'", "\ntrue\n"}},
		{sandboxFileLogStatement: "file = os.FileCreate(\"a/z.txt\")\n\tprintf(\"%v\\n\", os.FileDescriptorClose(file))", sandboxFileLogWant: []string{"\ntrue\n"}},
		{sandboxFileLogStatement: "file = os.FileCreate(\"a/0.txt\")\n\tprintf(\"%v\\n\", os.FileDescriptorClose(file))", sandboxFileLogWant: []string{"\ntrue\n"}},
		{sandboxFileLogStatement: "text, ok = os.DirectoryReadEntryNames(\"a/\")\n\tprintf(\"%v\\n%s\", ok, text)", sandboxFileLogWant: []string{"DirectoryList: Listing 'a'", "\ntrue\n0.txt\nb/\nz.txt\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\"a\"))", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(\"missing/a.txt\"))", sandboxFileLogWant: []string{"\n-1\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryCreateWithParents(\"a/0.txt\"))", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryCreateWithParents(\"a/0.txt/x\"))", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(\"a\"))", sandboxFileLogWant: []string{"\n-1\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(\"a/0.txt/x\"))", sandboxFileLogWant: []string{"\n-1\n"}},
		{sandboxFileLogStatement: "text, ok = os.DirectoryReadEntryNames(\"a/0.txt\")\n\tprintf(\"%v\\n\", ok)", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "text, ok = os.DirectoryReadEntryNames(\"missing\")\n\tprintf(\"%v\\n\", ok)", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryRemoveWithContents(\"missing/x\"))", sandboxFileLogWant: []string{"\ntrue\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.FileRemove(\".\"))", sandboxFileLogWant: []string{"\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryRemoveWithContents(\"a/..\"))", sandboxFileLogWant: []string{"is the sandbox root", "\nfalse\n"}, sandboxFileLogAbsent: []string{"DirectoryRemove: Removing"}},
		{sandboxFileLogStatement: "printf(\"%v\\n\", os.DirectoryRemoveWithContents(\"a\"))", sandboxFileLogWant: []string{"DirectoryRemove: Removing 'a'", "\ntrue\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileOpenWithReadAccess(\"a/z.txt\"))", sandboxFileLogWant: []string{"\n-1\n"}},
	}
	sandboxFileLogRun(t, sandbox, backing, cases)
	entries, err := os.ReadDir(sandbox)
	if err != nil || len(entries) != 0 {
		t.Errorf("sandbox holds %d entries, %v", len(entries), err)
	}
	sandboxFileLogOutsideCheck(t, outside)
}

// A directory that a program has read through, swapped for a symlink to
// the outside while the program runs, is caught at the next call.
func TestIntegrationProgramSandboxDirectorySymlinkSwap(t *testing.T) {
	sandbox, outside := sandboxFileLogFixture(t)
	directory := filepath.Join(sandbox, "d")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "secret.txt"), []byte("inside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(sandbox, "probe")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	if err := os.Remove(filepath.Join(sandbox, "probe")); err != nil {
		t.Fatal(err)
	}
	escape := "path escapes from parent"
	cases := []sandboxFileLogCase{
		{sandboxFileLogStatement: "text, ok = os.FileReadAllText(\"d/secret.txt\")\n\tprintf(\"%v %s\\n\", ok, text)", sandboxFileLogWant: []string{"\ntrue inside\n"}},
		{sandboxFileLogStatement: "file = os.FileCreate(\"ready\")\n\tok = os.FileDescriptorClose(file)\n\tos.FileAccessLogSetEnabled(false)\n\tfile = os.FileOpenWithReadAccess(\"go\")\n\tfor file < 0 {\n\t\tfile = os.FileOpenWithReadAccess(\"go\")\n\t}\n\tok = os.FileDescriptorClose(file)\n\tos.FileAccessLogSetEnabled(true)", sandboxFileLogWant: nil},
		{sandboxFileLogStatement: "text, ok = os.FileReadAllText(\"d/secret.txt\")\n\tprintf(\"%v\\n\", ok)", sandboxFileLogWant: []string{escape, "\nfalse\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(\"d/secret.txt\"))", sandboxFileLogWant: []string{escape, "\n-1\n"}},
		{sandboxFileLogStatement: "printf(\"%d\\n\", os.FileCreate(\"d/new.txt\"))", sandboxFileLogWant: []string{escape, "\n-1\n"}},
	}
	programPath := filepath.Join(filepath.Dir(sandbox), "p.cx")
	if err := os.WriteFile(programPath, []byte(sandboxFileLogSource(cases)), 0o644); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	cmd := sandboxFileLogCommand(sandbox, programPath, "os")
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	deadline := time.Now().Add(time.Minute)
	for {
		if _, err := os.Stat(filepath.Join(sandbox, "ready")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the program did not write ready")
		}
		select {
		case err := <-waited:
			t.Fatalf("cx ended before ready: %v\n%s", err, output.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, directory); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sandbox, "go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := <-waited; err != nil {
		t.Fatalf("cx: %v\n%s", err, output.String())
	}
	sandboxFileLogCheck(t, cases, output.String())
	sandboxFileLogOutsideCheck(t, outside)
}
