//go:build js

package sandboxfiles

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// FileSystemBackingDefault is the backing a host gets when it names none,
// the ram disk under js/wasm (decision D170). A js host that wants files to
// outlive the page implements FileSystem over its local storage and sets it
// as ast.CxIrRun.CxIrRunFileSystem.
const FileSystemBackingDefault = sandbox.FileSystemBackingMemory
