package astbuild

import valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

// CompilerConstant is a constant of a built-in package, whose bytes PrimaryWrite takes.
type CompilerConstant struct {
	CompilerConstantBytes    []byte
	CompilerConstantTypeCode valuetypes.CxTypeCode
}
