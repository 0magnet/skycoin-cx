package ast

import (
	"testing"

	stringpool "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-names-stored-once"
	reflecttable "github.com/skycoin/skycoin-cx/t1-cx-compiler-type-table-for-reflection"
)

// A member name has the form of a StringGid, docs/GidVariants.md.
func TestFunctionalMemberNameGidTypeNumber(t *testing.T) {
	if reflecttable.MemberNameGidTypeNumber != stringpool.StringGidTypeNumber {
		t.Errorf("a member name has type number %#x, a string %#x", reflecttable.MemberNameGidTypeNumber, stringpool.StringGidTypeNumber)
	}
}
