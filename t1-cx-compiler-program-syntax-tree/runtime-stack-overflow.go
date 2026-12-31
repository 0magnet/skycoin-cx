package ast

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// RuntimeStackOverflow is the value of a call that does not fit the stack.
type RuntimeStackOverflow struct{}

func (RuntimeStackOverflow) Error() string {
	return opcodetable.StackOverflowError
}
