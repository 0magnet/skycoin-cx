package cxabi

// CxAbiHostProgramRunStateStart is a CxAbiHost that keeps the state of the run
// with its own state, so that one struct holds a whole environment.
type CxAbiHostProgramRunStateStart interface {
	// CxAbiHostProgramRunStateStartFon returns the state of a new run, nil when
	// the host has no place for it.
	CxAbiHostProgramRunStateStartFon() *CxAbiProgramRunState
}

// CxAbiHostProgramRunStateStartFon returns the state of a new run on host. Only
// the run holds it when the host does not keep it.
func CxAbiHostProgramRunStateStartFon(host CxAbiHost) *CxAbiProgramRunState {
	if start, keeps := host.(CxAbiHostProgramRunStateStart); keeps {
		if state := start.CxAbiHostProgramRunStateStartFon(); state != nil {
			return state
		}
	}
	return CxAbiProgramRunStateMakeFof()
}
