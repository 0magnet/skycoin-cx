//go:build !js

package sandboxfiles

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// FileSystemBackingDefault is the backing a host gets when it names none,
// the OS file system on a native build.
const FileSystemBackingDefault = sandbox.FileSystemBackingOs
