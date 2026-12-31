package cx

import (
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
	javascript "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-js-bindings"
)

// libraryPlatformLibraries are the libraries cx has only in a browser,
// sys/js, gated by --enable=js.
func libraryPlatformLibraries() []extension.RegisteredLibraryDefinition {
	return []extension.RegisteredLibraryDefinition{javascript.BrowserJavascriptLibraryMakeFof()}
}
