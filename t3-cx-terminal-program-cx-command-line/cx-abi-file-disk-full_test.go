package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

const hostAbiFileDiskFullSource = `package main

import "sys/cx_host_abi"

func main() {
	path, error1 := cx_host_abi.string_create("full.bin")
	file, error2 := cx_host_abi.os_file_create(path)
	buffer, address, error3 := cx_host_abi.byte_buffer_create(20000L)
	count, error4 := cx_host_abi.os_file_descriptor_write_bytes_from_byte_buffer(file, 0L, buffer, 0L, 20000L)
	printf("write %d, error %d\n", count, error4)
}
`

// A file that cannot grow stands for a full disk. The bytes that fit are written, and the
// command returns their count with the error.
func TestIntegrationHostAbiFileDiskFull(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the shell of this system may not limit the size of a file")
	}
	program := hostAbiProgramWrite(t, hostAbiFileDiskFullSource)
	for _, executor := range []string{"old", "vm"} {
		directory := t.TempDir()
		command := exec.Command("sh", "-c", `ulimit -f 8 && exec "$0" "$@"`, os.Args[0], "--sandbox="+directory, "--executor="+executor, "--enable=file,cx-host-abi", program)
		command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		output, err := command.CombinedOutput()
		file, statErr := os.Stat(filepath.Join(directory, "full.bin"))
		if err != nil || statErr != nil {
			t.Fatalf("%s: %v, %v\n%s", executor, err, statErr, output)
		}
		// The unit of ulimit depends on the shell, so the file says how much fits.
		if want := fmt.Sprintf("write %d, error 1006\n", file.Size()); string(output) != want || file.Size() == 0 || file.Size() == 20000 {
			t.Errorf("%s: printed %q, want %q", executor, output, want)
		}
	}
}
