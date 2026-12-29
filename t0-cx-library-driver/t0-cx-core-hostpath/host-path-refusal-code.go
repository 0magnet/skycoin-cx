package hostpath

// HostPathRefusalCode is the rule a host path broke.
type HostPathRefusalCode int

// The rules of the constructors of this package.
const (
	HostPathRefusalCodeEmpty HostPathRefusalCode = iota + 1
	HostPathRefusalCodeTooLong
	HostPathRefusalCodeNul
	HostPathRefusalCodeDirectory
	HostPathRefusalCodeElementUnsafe
	HostPathRefusalCodeByteOutsidePrintableAscii
)
