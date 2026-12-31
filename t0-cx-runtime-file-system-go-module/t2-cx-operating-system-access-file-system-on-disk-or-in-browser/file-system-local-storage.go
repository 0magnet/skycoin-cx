//go:build !js

package sandboxfiles

import sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"

// fileSystemLocalStorageOpen refuses the local storage backing, which only a
// js/wasm build has.
func fileSystemLocalStorageOpen() (sandbox.FileSystem, *sandbox.FileError) {
	return nil, &sandbox.FileError{FileErrorCode: sandbox.FileErrorCodeSandboxRootMissing, FileErrorOperation: sandbox.FileOperationSandboxRootOpen, FileErrorText: sandbox.FileErrorReportText("the localstorage file system needs a js/wasm build of cx")}
}
