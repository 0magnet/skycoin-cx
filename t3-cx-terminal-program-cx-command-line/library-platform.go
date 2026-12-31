//go:build !js

package cx

import (
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// libraryPlatformLibraries is empty outside a browser, where sys/js has no
// page to reach.
func libraryPlatformLibraries() []extension.RegisteredLibraryDefinition { return nil }
