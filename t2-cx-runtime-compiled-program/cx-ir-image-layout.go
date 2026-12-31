// Package ir holds the executable image of a CX program, the flat form the
// run time executes, see docs/IR.md and skycoin/skycoin-cx#408. An Image is
// plain data. It holds no pointer to an IR object, only indexes and offsets,
// and no string except its line and name tables.
package ir

import (
	"unsafe"

	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
)

// CxIrInstructionSizeBytes is the size of an Instr in bytes.
const CxIrInstructionSizeBytes = 32

// The build fails here when Instr is not CxIrInstructionSizeBytes bytes (#418).
var _ = [1]struct{}{}[unsafe.Sizeof(CxIrInstruction{})-CxIrInstructionSizeBytes]

// CxIrImageFunctionIndexNone is the entry id of a missing entry function.
const CxIrImageFunctionIndexNone = ^uint32(0)

// CxIrImageCallDepthMax is the deepest call nesting an image may reach, the size
// of the fixed frame array of a machine.
const CxIrImageCallDepthMax = uint32(opcodetable.CallStackFrameCount)

// OpcodeLibraryFirst and OpcodeLibraryLast bound the opcodes of the system
// libraries, which run on the block at sp (decision D119).
const (
	OpcodeLibraryFirst = OpcodeCipherHashStateNew
	OpcodeLibraryLast  = OpcodeHostAbiLast
)

// OpcodeReflectFirst and OpcodeReflectLast bound the opcodes of the reflect
// library, in the order of opcodetable.OpcodeReflectCxTypeOfValueGet on.
const (
	OpcodeReflectFirst = OpcodeReflectCxTypeOfValueGet
	OpcodeReflectLast  = OpcodeReflectCxStringPoolTextRead
)

// OpcodeSerializeFirst and OpcodeSerializeLast bound the opcodes of the
// serialize library, in the order of
// opcodetable.OpcodeSerializeCxSerializeEncodedSizeInBytesGet on.
const (
	OpcodeSerializeFirst = OpcodeSerializeCxSerializeEncodedSizeInBytesGet
	OpcodeSerializeLast  = OpcodeSerializeCxSerializeValueDecode
)

// OpcodeMetaFirst and OpcodeMetaLast bound the opcodes of the meta library,
// in the order of opcodetable.OpcodeMetaCxStructDefinitionBegin on.
const (
	OpcodeMetaFirst = OpcodeMetaCxStructDefinitionBegin
	OpcodeMetaLast  = OpcodeMetaCxStringPoolTextAppend
)

// OpcodeCxirFirst and OpcodeCxirLast bound the opcodes of the cxir library,
// in the order of opcodetable.OpcodeCxirCxProgramImageCurrentGet on.
const (
	OpcodeCxirFirst = OpcodeCxirCxProgramImageCurrentGet
	OpcodeCxirLast  = OpcodeCxirCxProgramImageRelease
)

// OpcodeCompilerFirst and OpcodeCompilerLast bound the opcodes of the
// compiler library, in the order of
// opcodetable.OpcodeCompilerCxCompilerSourceFileAppend on.
const (
	OpcodeCompilerFirst = OpcodeCompilerCxCompilerSourceFileAppend
	OpcodeCompilerLast  = OpcodeCompilerCxCompilerAstRelease
)

// OpcodeHostAbiFirst and OpcodeHostAbiLast bound the commands of the host
// ABI, in the order of opcodetable.OpcodeHostAbiFirst on.
const (
	OpcodeHostAbiFirst = OpcodeHostAbiCommandStructTestCalculateI64SumAndProduct
	OpcodeHostAbiLast  = OpcodeHostAbiStandardInputReadBytesToCommandStruct
)

// OpcodeStrFirst and OpcodeStrLast bound the str opcodes that allocate
// nothing, which have no native form yet.
const (
	OpcodeStrFirst = OpcodeStrLength
	OpcodeStrLast  = OpcodeStrParseF64
)

// OpcodeHostFirst and OpcodeHostLast bound the host opcodes, which have no
// native form.
const (
	OpcodeHostFirst = OpcodeTimeUnixNano
	OpcodeHostLast  = OpcodeOsExit
)

// OpcodeHeapFirst and OpcodeHeapLast bound the slice and heap opcodes, which
// need an image with a heap.
const (
	OpcodeHeapFirst = OpcodeAddressSliceIndexStatic
	OpcodeHeapLast  = OpcodeFormatPlan
)

// OpcodeFloatMathGoFirst and OpcodeFloatMathGoLast bound the float math whose
// result is that of Go's math package, which is not correctly rounded, so the
// C library of a native program can differ in the last bit.
const (
	OpcodeFloatMathGoFirst = OpcodeF32Pow
	OpcodeFloatMathGoLast  = OpcodeF64Tanh
)
