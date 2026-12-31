package ast

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
)

// AffordanceLiteral is an aff literal whose value the compiler writes once
// every function body is compiled, at AffordanceLiteralOffset of the data
// segment, so that var can name a variable declared after the literal.
type AffordanceLiteral struct {
	AffordanceLiteralOffset    valuetypes.CxMemoryAddress
	AffordanceLiteralPackage   CXPackageIndex
	AffordanceLiteralFile      SourceFileGid
	AffordanceLiteralClauses   [AffordanceClauseCount]AffordanceClauseArgument
	AffordanceLiteralFirstLine int
}
