package ast

import (
	"testing"

	reflecttable "github.com/skycoin/skycoin-cx/t2-cx-core-reflecttable"
	stringpool "github.com/skycoin/skycoin-cx/t2-cx-core-stringpool"
)

// A member name has the form of a StringGid, docs/GidVariants.md.
func TestFunctionalMemberNameGidTypeNumber(t *testing.T) {
	if reflecttable.MemberNameGidTypeNumber != stringpool.StringGidTypeNumber {
		t.Errorf("a member name has type number %#x, a string %#x", reflecttable.MemberNameGidTypeNumber, stringpool.StringGidTypeNumber)
	}
}
