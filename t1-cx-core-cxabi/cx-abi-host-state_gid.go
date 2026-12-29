package cxabi

import (
	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
)

// CxAbiHostStateGid names one CxAbiHostState, see docs/ObjectModel.md.
type CxAbiHostStateGid int64

// CxAbiHostStateGidNil names no state.
const (
	CxAbiHostStateGidTypeTag uint8             = gidtag.CxAbiHostState
	CxAbiHostStateGidNil     CxAbiHostStateGid = 0
)
