package parsing

import (
	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
)

// globalsInitializerReference is a global that an initializer or a function
// refers to, through the functions of globalsInitializerReferenceVia.
type globalsInitializerReference struct {
	globalsInitializerReferenceKey globalDeferredKey
	globalsInitializerReferenceVia []stringpool.StringGid
}
