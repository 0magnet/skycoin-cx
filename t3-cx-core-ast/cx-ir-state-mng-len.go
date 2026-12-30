package ast

import "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"

// CxIrStateMngLen is the object type of one manager and the count of its objects.
type CxIrStateMngLen struct {
	ObjectTypeName valuetypes.CXTypeName
	LiveCount      int
}
