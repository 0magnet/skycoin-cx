package opcodetable

import (
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory" // thin: only Code constants; core types, keep
)

// LibraryFunctionTableSize is one past the highest live function number of any library.
const LibraryFunctionTableSize = 2

// LibraryParameterTable holds the parameters of every library function signature. Read only.
var LibraryParameterTable = [...]OpcodeParameter{
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
	{OpcodeParameterFormAtomic, valuetypes.CxTypeCodeText, 0},
}

// LibraryFunctionSignatureTable is the signature of each library function by
// library and then number. Read only.
var LibraryFunctionSignatureTable = [LibraryCount][LibraryFunctionTableSize]LibraryFunctionSignature{
	LibraryCodeOsproc: {
		1: {true, 0, 4, 3},
	},
	LibraryCodeCxshell: {
		1: {true, 7, 1, 3},
	},
}
