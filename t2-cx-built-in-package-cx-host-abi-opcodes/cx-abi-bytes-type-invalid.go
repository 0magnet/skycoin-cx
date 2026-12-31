package cxabiopcodes

// cxAbiBytesTypeInvalid is the runtime error of bytes that are not a ui8
// array or a []ui8 slice.
type cxAbiBytesTypeInvalid struct{}

func (cxAbiBytesTypeInvalid) Error() string {
	return "a host ABI command takes its bytes as a ui8 array or a []ui8 slice"
}
