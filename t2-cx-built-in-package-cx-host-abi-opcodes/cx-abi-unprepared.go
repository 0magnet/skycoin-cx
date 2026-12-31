package cxabiopcodes

// cxAbiUnprepared is the runtime error of a command in a run whose executor
// made no host ABI state.
type cxAbiUnprepared struct{}

func (cxAbiUnprepared) Error() string {
	return "this run has no host ABI"
}
