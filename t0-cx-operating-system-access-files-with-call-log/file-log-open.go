// VIOLATION HOST-037: F, opens files outside the sandbox for the cx command and keeps one switch per process. It
// moves to a host package.

// Package filelog opens, creates and stats files, and prints each call and
// its failure while logging is enabled, by cx --log-file or os.FileAccessLogSetEnabled.
package filelog

import (
	"fmt"
	"os"
)

// validatedHostPath is a path type of t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths, such as
// hostpath.HostPath. Both packages are tier 0, so this one cannot import it.
type validatedHostPath interface {
	HostPathTextReadFof() string
}

// VIOLATION: state outside State. Owner: t0-cx-operating-system-access-files-with-call-log; moves to ConfigMng in phase 2.
var enabled bool

// HostFileAccessLogEnabledSetFon turns the logging of file calls on or off.
func HostFileAccessLogEnabledSetFon(enable bool) {
	enabled = enable
}

// HostFileAccessLogEnabledCheckFof reports whether file calls are logged.
func HostFileAccessLogEnabledCheckFof() bool {
	return enabled
}

// HostFileWithReadAccessOpenFon opens path for reading.
func HostFileWithReadAccessOpenFon[HostPath validatedHostPath](path HostPath) (*os.File, error) {
	if enabled {
		fmt.Printf("CXOpenFile: Opening '%s'\n", path.HostPathTextReadFof())
	}
	file, err := os.Open(path.HostPathTextReadFof())
	if enabled && err != nil {
		fmt.Printf("CXOpenFile: Failed to open '%s': %v\n", path.HostPathTextReadFof(), err)
	}
	return file, err
}

// HostFileCreateFon creates or truncates path.
func HostFileCreateFon[HostPath validatedHostPath](path HostPath) (*os.File, error) {
	if enabled {
		fmt.Printf("Creating file : '', '%s'\n", path.HostPathTextReadFof())
	}
	file, err := os.Create(path.HostPathTextReadFof())
	if enabled && err != nil {
		fmt.Printf("Failed to create file : '', '%s', err '%v'\n", path.HostPathTextReadFof(), err)
	}
	return file, err
}

// HostFileAttributesReadFof returns the file information of path.
func HostFileAttributesReadFof[HostPath validatedHostPath](path HostPath) (os.FileInfo, error) {
	if enabled {
		fmt.Printf("Stating file : '', '%s'\n", path.HostPathTextReadFof())
	}
	fileStat, err := os.Stat(path.HostPathTextReadFof())
	if enabled && err != nil {
		fmt.Printf("Failed to stat file : '', '%s', err '%v'\n", path.HostPathTextReadFof(), err)
	}
	return fileStat, err
}
