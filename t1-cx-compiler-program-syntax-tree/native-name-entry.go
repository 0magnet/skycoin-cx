package ast

import (
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// NativeNameEntry is one registered built-in name and its code.
type NativeNameEntry struct {
	NativeNameEntryText opcodetable.CXBuiltinName
	NativeNameEntryCode int
}
