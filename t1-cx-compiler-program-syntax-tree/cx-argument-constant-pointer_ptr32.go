//go:build !ptr64

package ast

import valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"

// VIOLATION: init chaining. Init 2: see cx-argument-constants.go.
// Pointer type, CXArg Constants
// VIOLATION: state outside State. Owner: t1-cx-compiler-program-syntax-tree; moves to CXArgumentMng in phase 1.
var ConstCXArgPtr = Param(valuetypes.CxTypeCodeI32) // TODO:PTR use right type when we have ptr alias in cx
