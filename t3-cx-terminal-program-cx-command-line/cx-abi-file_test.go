package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// hostAbiFileRun runs the CX program at path in sandbox and returns its output
// and exit code.
func hostAbiFileRun(t *testing.T, sandbox string, path string, arguments ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append(append([]string{"--sandbox", sandbox}, arguments...), path)...)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	out, err := cmd.CombinedOutput()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// Both loops and both file systems give the same output as before.
func TestIntegrationHostAbiFileDeterministic(t *testing.T) {
	for _, name := range []string{"host-abi-file", "host-abi-file-directory", "host-abi-file-bytes"} {
		path, err := filepath.Abs(testsProgramPathText("test-" + name + ".cx"))
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile("testdata/" + name + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		for _, arguments := range [][]string{
			{"--executor=old", "--file-system=os"},
			{"--executor=vm", "--file-system=os"},
			{"--executor=old", "--file-system=memory"},
			{"--executor=vm", "--file-system=memory"},
		} {
			out, code := hostAbiFileRun(t, t.TempDir(), path, append(arguments, "--enable=file,cx-host-abi")...)
			if out != string(want) || code != valuetypes.CXSuccess {
				t.Errorf("%s %v: exit %d and\n%s", name, arguments, code, out)
			}
		}
	}
}

// The file commands reach nothing outside the sandbox, as the functions of
// sys/os do not, see TestIntegrationProgramFileOpcodesStayInSandbox.
func TestIntegrationHostAbiFileStaysInSandbox(t *testing.T) {
	dir := t.TempDir()
	sandbox, outside := filepath.Join(dir, "sandbox"), filepath.Join(dir, "outside")
	for _, directory := range []string{sandbox, outside} {
		if err := os.Mkdir(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	rejected := []string{"../outside/secret.txt", "a/../../outside/secret.txt", "/etc/passwd", `C:\x`, `\\server\x`, "in\x00.txt", "../outside/new.txt", ""}
	symlinkErr := os.Symlink(secret, filepath.Join(sandbox, "link.txt"))
	if symlinkErr == nil {
		symlinkErr = os.Symlink(outside, filepath.Join(sandbox, "linkdir"))
	}
	if symlinkErr == nil {
		rejected = append(rejected, "linkdir/secret.txt", "linkdir/new.txt")
	} else {
		t.Logf("symlink cases skipped: %v", symlinkErr)
	}
	var source strings.Builder
	source.WriteString("package main\n\nimport \"sys/cx_host_abi\"\n\nfunc main() {\n\tvar path i64\n\tvar file i64\n\tvar written i64\n\tvar error i64\n\tbuffer, address, created := cx_host_abi.byte_buffer_create(100L)\n")
	for index, path := range rejected {
		number := strconv.Itoa(index)
		source.WriteString("\tpath, error = cx_host_abi.string_create(" + sandboxCxQuote(path) + ")\n\ttest(error, 0L, \"string_create " + number + "\")\n")
		for _, operation := range []string{"os_file_open_with_read_access", "os_file_open_with_write_access", "os_file_open_with_append_access", "os_file_open_with_read_write_access", "os_file_create"} {
			source.WriteString("\tfile, error = cx_host_abi." + operation + "(path)\n\ttest(file, 0L, \"" + operation + " " + number + "\")\n\ttest(error > 1000L, true, \"" + operation + " error " + number + "\")\n")
		}
		for _, operation := range []string{"os_file_remove", "os_directory_tree_create", "os_directory_tree_remove"} {
			source.WriteString("\ttest(cx_host_abi." + operation + "(path) > 1000L, true, \"" + operation + " " + number + "\")\n")
		}
		source.WriteString("\tfile, written, error = cx_host_abi.os_directory_read_entry_names_to_byte_buffer(path, buffer, 0L, 100L)\n\ttest(error > 1000L && file == 0L, true, \"os_directory_read_entry_names_to_byte_buffer " + number + "\")\n")
	}
	if symlinkErr == nil {
		// Only the link itself is in the sandbox, so os-file_remove may take it.
		source.WriteString("\tpath, error = cx_host_abi.string_create(\"link.txt\")\n")
		for _, operation := range []string{"os_file_open_with_read_access", "os_file_open_with_write_access", "os_file_open_with_append_access", "os_file_open_with_read_write_access", "os_file_create"} {
			source.WriteString("\tfile, error = cx_host_abi." + operation + "(path)\n\ttest(file, 0L, \"" + operation + " link.txt\")\n")
		}
	}
	if symlinkErr == nil {
		// This removes the link and nothing behind it, which the end of the test checks.
		source.WriteString("\tpath, error = cx_host_abi.string_create(\"linkdir\")\n\terror = cx_host_abi.os_directory_tree_remove(path)\n")
	}
	source.WriteString("}\n")
	program := filepath.Join(dir, "p.cx")
	if err := os.WriteFile(program, []byte(source.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, executor := range []string{"old", "vm"} {
		if out, code := hostAbiFileRun(t, sandbox, program, "--executor="+executor, "--file-system=os", "--enable=file,cx-host-abi"); code != valuetypes.CXSuccess {
			t.Errorf("%s: exit %d\n%s", executor, code, out)
		}
		if symlinkErr == nil {
			// The next executor needs the link that this one removed.
			if err := os.Symlink(outside, filepath.Join(sandbox, "linkdir")); err != nil {
				t.Errorf("%s: linkdir was not removed: %v", executor, err)
			}
		}
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 1 {
		t.Errorf("outside directory holds %d entries, %v, want only secret.txt", len(entries), err)
	}
	if content, err := os.ReadFile(secret); err != nil || string(content) != "secret" {
		t.Errorf("outside secret.txt is %q, %v", content, err)
	}
}

// The file commands belong to the library file, so --enable=cx-host-abi alone
// gives no access to files.
func TestIntegrationHostAbiFileNeedsLibraryFile(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "p.cx")
	source := "package main\n\nimport \"sys/cx_host_abi\"\n\nfunc main() {\n\tpath, stored := cx_host_abi.string_create(\"made.txt\")\n\tfile, error := cx_host_abi.os_file_create(path)\n}\n"
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, executor := range []string{"old", "vm"} {
		for _, refused := range []struct{ arguments, library string }{{"--enable=cx-host-abi", "library file is not enabled"}, {"--enable=file", "library cx-host-abi is not enabled"}} {
			out, code := hostAbiFileRun(t, dir, program, "--executor="+executor, refused.arguments)
			if code != valuetypes.CXRuntimeLibraryDisabled || !strings.Contains(out, refused.library) {
				t.Errorf("%s %s: exit %d\n%s", executor, refused.arguments, code, out)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "made.txt")); err == nil {
			t.Errorf("%s: a refused program made a file", executor)
		}
	}
}

// The file log of a run lies between the lines the program prints around the
// command, on both loops.
func TestIntegrationHostAbiFileLogOrder(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "p.cx")
	source := "package main\n\nimport \"sys/cx_host_abi\"\nimport \"sys/os\"\n\nfunc main() {\n\tos.FileAccessLogSetEnabled(true)\n\tprintf(\"before\\n\")\n\tpath, stored := cx_host_abi.string_create(\"../refused.txt\")\n\tfile, error := cx_host_abi.os_file_open_with_read_access(path)\n\tprintf(\"after %d\\n\", error)\n}\n"
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	outputs := map[string]string{}
	for _, executor := range []string{"old", "vm"} {
		out, code := hostAbiFileRun(t, dir, program, "--executor="+executor, "--enable=file,cx-host-abi")
		before, log, found := strings.Cut(out, "refused.txt")
		if code != valuetypes.CXSuccess || !found || !strings.HasPrefix(before, "before\n") || !strings.Contains(log, "after 1004\n") {
			t.Errorf("%s: exit %d\n%s", executor, code, out)
		}
		outputs[executor] = out
	}
	if outputs["old"] != outputs["vm"] {
		t.Errorf("old gave\n%s\nand vm\n%s", outputs["old"], outputs["vm"])
	}
}

// The commands with the bytes in their struct take a slice as they take an array. A function
// with such a call runs on the old loop.
func TestIntegrationHostAbiFileBytesOfSlice(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "p.cx")
	source := `package main

import "sys/cx_host_abi"

func main() {
	path, stored := cx_host_abi.string_create("made.txt")
	var written []ui8 = []ui8{65UB, 66UB, 67UB}
	var bytesRead []ui8 = []ui8{0UB, 0UB, 0UB, 9UB}
	var count i64
	var error i64
	file, created := cx_host_abi.os_file_create(path)
	count, error = cx_host_abi.os_file_descriptor_write_bytes_from_command_struct(file, 0L, 3L, written)
	printf("write %d %d\n", count, error)
	error = cx_host_abi.os_file_descriptor_close(file)
	file, error = cx_host_abi.os_file_open_with_read_access(path)
	count, error = cx_host_abi.os_file_descriptor_read_bytes_to_command_struct(file, 1L, 4L, bytesRead)
	printf("read %d %d: %d %d %d %d\n", count, error, bytesRead[0], bytesRead[1], bytesRead[2], bytesRead[3])
}
`
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := hostAbiFileRun(t, dir, program, "--enable=file,cx-host-abi"); code != valuetypes.CXSuccess || out != "write 3 0\nread 2 0: 66 67 0 9\n" {
		t.Errorf("exit %d\n%s", code, out)
	}
}
