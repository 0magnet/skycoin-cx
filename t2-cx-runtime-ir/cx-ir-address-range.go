package ir

// CxIrAddressRange is the byte range [CxIrAddressRangeStart, CxIrAddressRangeEnd) of absolute addresses.
type CxIrAddressRange struct {
	CxIrAddressRangeStart uint32
	CxIrAddressRangeEnd   uint32
}
