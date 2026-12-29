package astbuild

import "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"

// CompilerConstant is a constant of a built-in package, whose bytes PrimaryWrite takes.
type CompilerConstant struct {
	CompilerConstantBytes    []byte
	CompilerConstantTypeCode valuetypes.CxTypeCode
}
