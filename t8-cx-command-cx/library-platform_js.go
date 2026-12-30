package cx

import (
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-extension"
	javascript "github.com/skycoin/skycoin-cx/t5-cx-library-javascript"
)

// libraryPlatformLibraries are the libraries cx has only in a browser,
// sys/js, gated by --enable=js.
func libraryPlatformLibraries() []extension.RegisteredLibraryDefinition {
	return []extension.RegisteredLibraryDefinition{javascript.BrowserJavascriptLibraryMakeFof()}
}
