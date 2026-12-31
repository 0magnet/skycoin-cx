package sourcechecks

import (
	"slices"
	"strings"
)

// hostPackageNames says which names of a Go package reach the host. A nil
// list means every name but those of hostPackageNamesPure.
var hostPackageNames = map[string][]string{
	"C":                              nil,
	"crypto/rand":                    nil,
	"io/ioutil":                      nil,
	"log":                            nil,
	"math/rand":                      nil,
	"math/rand/v2":                   nil,
	"net":                            nil,
	"net/http":                       nil,
	"os":                             nil,
	"os/exec":                        nil,
	"os/signal":                      nil,
	"os/user":                        nil,
	"plugin":                         nil,
	"runtime":                        nil,
	"runtime/debug":                  nil,
	"runtime/pprof":                  nil,
	"syscall":                        nil,
	"syscall/js":                     nil,
	"unsafe":                         nil,
	"golang.org/x/term":              nil,
	"golang.org/x/sys/unix":          nil,
	"golang.org/x/sys/windows":       nil,
	"go.etcd.io/bbolt":               nil,
	"github.com/0magnet/websh/shell": nil,
	"github.com/go-gl/gl/v3.2-compatibility/gl": nil,
	"github.com/go-gl/glfw/v3.3/glfw":           nil,
	"github.com/skycoin/gltext":                 nil,
	"golang.org/x/mobile/exp/audio/al":          nil,
	"path/filepath":                             {"Abs", "EvalSymlinks", "Glob", "Walk", "WalkDir"},
	// Parse and the decoders of a Time compare the offset with the time zone of
	// the host.
	"time": {"After", "AfterFunc", "Local", "NewTicker", "NewTimer", "Now", "Parse", "Since", "Sleep", "Tick", "Ticker", "Timer", "Until"},
	// The functions whose last bits differ by processor and C library.
	"math": {"Acos", "Acosh", "Asin", "Asinh", "Atan", "Atan2", "Atanh", "Cbrt", "Cos", "Cosh", "Erf", "Erfc", "Erfcinv", "Erfinv", "Exp", "Exp2", "Expm1", "Gamma", "Hypot", "J0", "J1", "Jn", "Lgamma", "Log", "Log10", "Log1p", "Log2", "Pow", "Sin", "Sincos", "Sinh", "Tan", "Tanh", "Y0", "Y1", "Yn"},
}

// hostFilesMemory are the starts of the paths of the host files that keep everything in memory.
// These files use nothing of the computer and import none of hostImportsMemoryRefused.
var hostFilesMemory = []string{
	"t2-cx-operating-system-access-abi-server-for-several-agents/cx-abi-host-files-in-memory",
}

// hostFileMemory reports whether the file at the path relative is one of hostFilesMemory.
func hostFileMemory(relative string) bool {
	return slices.ContainsFunc(hostFilesMemory, func(start string) bool { return strings.HasPrefix(relative, start) })
}

// hostImportsMemoryRefused are the standard packages, with those below them, that a
// file of hostFilesMemory does not import for any name.
var hostImportsMemoryRefused = []string{"net", "os", "plugin", "runtime", "syscall", "time", "unsafe"}

// hostPackageNamesPure are names of the packages above that reach no host.
var hostPackageNamesPure = map[string]bool{
	// The numbers follow from the seed that the caller gives.
	"math/rand/v2.ChaCha8":    true,
	"math/rand/v2.NewChaCha8": true,
	// Views of the memory of CX itself.
	"unsafe.Slice":      true,
	"unsafe.SliceData":  true,
	"unsafe.String":     true,
	"unsafe.StringData": true,
	"unsafe.Alignof":    true,
	"unsafe.Offsetof":   true,
	"unsafe.Sizeof":     true,
}

// hostPackagesOwn are the packages of this repository that hold files,
// sockets, the terminal, traces and profiles. Other compiler and runtime
// packages name none of them.
var hostPackagesOwn = map[string]bool{
	"t0-cx-runtime-commands-program-sends-to-host": true,
	"t0-cx-runtime-program-terminal":               true,
	// The module that go.mod requires still has the old names of its folders.
	"t0-cx-library-driver/t0-cx-core-filetable":                             true,
	"t0-cx-library-driver/t1-cx-core-sandbox":                               true,
	"t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system": true,
	"t0-cx-operating-system-access-files-with-call-log":                     true,
	"t1-cx-runtime-trace-of-commands-program-sends-to-host":                 true,
	"t1-cx-runtime-program-network-sockets":                                 true,
	"t1-cx-operating-system-access-cpu-and-memory-profile-files":            true,
	"t1-cx-runtime-file-command-executor":                                   true,
}

// hostHeadersPure are the C headers that reach no host.
var hostHeadersPure = map[string]bool{
	"errno.h":     true,
	"math.h":      true,
	"stdatomic.h": true,
	"stdint.h":    true,
	"stdlib.h":    true,
	"string.h":    true,
}
