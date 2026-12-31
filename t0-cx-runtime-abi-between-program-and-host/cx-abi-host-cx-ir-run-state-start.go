package cxabi

// CxAbiHostWithCxIrRunState is a CxAbiHost that keeps the state of the run
// with its own state, so that one struct holds a whole environment.
type CxAbiHostWithCxIrRunState interface {
	// CxAbiHostCxIrRunStateStartFon returns the state of a new run, nil when
	// the host has no place for it.
	CxAbiHostCxIrRunStateStartFon() *CxAbiCxIrRunState
}

// CxAbiHostCxIrRunStateStartFon returns the state of a new run on host. Only
// the run holds it when the host does not keep it.
func CxAbiHostCxIrRunStateStartFon(host CxAbiHost) *CxAbiCxIrRunState {
	if start, keeps := host.(CxAbiHostWithCxIrRunState); keeps {
		if state := start.CxAbiHostCxIrRunStateStartFon(); state != nil {
			return state
		}
	}
	return CxAbiCxIrRunStateMakeFof()
}
