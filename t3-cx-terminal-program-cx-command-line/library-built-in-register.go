package cx

import (
	"fmt"
	"os"
	"sync"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
	gostd "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-standard-library-bindings"
)

// VIOLATION: state outside a value passed in. Owner: t3-cx-terminal-program-cx-command-line; the
// libraries register once per process, before the first run.
var libraryBuiltInRegisterOnce sync.Once

// libraryBuiltInRegister registers the libraries of skycoin-cx that are Go
// modules of their own: the bound Go standard library, and in a browser
// sys/js.
func libraryBuiltInRegister() {
	libraryBuiltInRegisterOnce.Do(func() {
		for _, library := range append([]extension.RegisteredLibraryDefinition{gostd.GoStandardLibraryMakeFof()}, libraryPlatformLibraries()...) {
			if err := extension.LibraryRegisterFon(library); err != nil {
				fmt.Fprintf(os.Stderr, "cx: %s\n", err)
				os.Exit(valuetypes.CXInternalError)
			}
		}
	})
}
