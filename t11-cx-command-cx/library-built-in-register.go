package cx

import (
	"fmt"
	"os"
	"sync"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
)

// VIOLATION: state outside a value passed in. Owner: t11-cx-command-cx; the
// libraries register once per process, before the first run.
var libraryBuiltInRegisterOnce sync.Once

// libraryBuiltInRegister registers the libraries of skycoin-cx that are Go
// packages registered as a binding module registers, in a browser sys/js.
func libraryBuiltInRegister() {
	libraryBuiltInRegisterOnce.Do(func() {
		for _, library := range libraryPlatformLibraries() {
			if err := extension.LibraryRegister(library); err != nil {
				fmt.Fprintf(os.Stderr, "cx: %s\n", err)
				os.Exit(valuetypes.CXInternalError)
			}
		}
	})
}
