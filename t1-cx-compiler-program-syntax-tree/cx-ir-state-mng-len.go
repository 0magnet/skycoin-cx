package ast

import valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

// CxIrStateMngLen is the object type of one manager and the count of its objects.
type CxIrStateMngLen struct {
	ObjectTypeName valuetypes.CXTypeName
	LiveCount      int
}
