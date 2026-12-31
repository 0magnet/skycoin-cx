package valuetypes

type CxTypeCode int

const (
	CxTypeCodeUnused CxTypeCode = iota //reserve zero value, if this value appears, program should crash; should be assert

	CxTypeCodeBool

	CxTypeCodeI8
	CxTypeCodeI16
	CxTypeCodeI32
	CxTypeCodeI64

	CxTypeCodeUi8
	CxTypeCodeUi16
	CxTypeCodeUi32
	CxTypeCodeUi64

	CxTypeCodeF32
	CxTypeCodeF64

	CxTypeCodePointer
	CxTypeCodeText

	CxTypeCodeArray
	CxTypeCodeSlice
	CxTypeCodeStruct

	CxTypeCodeFunction
	CxTypeCodeAffordance

	CxTypeCodeUndefined
	CxTypeCodeIdentifier
	// CxTypeCodeInvalid types a placeholder for a value whose compile error is recorded.
	CxTypeCodeInvalid

	CxTypeCodeCount
)

// TypeName returns the CX source name of t.
func (t CxTypeCode) TypeName() CXTypeName {
	return definitions[t].cxTypeDescriptionName
}

// TypeNameBytes returns the bytes of TypeName without building a string, for
// printing on the run path (#412). The caller must not write to them.
func (t CxTypeCode) TypeNameBytes() []byte {
	return definitionNames[t]
}

func (t CxTypeCode) CxTypeCodeSizeInBytesReadFof() CxMemoryAddress {
	//	panicIf(!definitions[t].size.Valid(), CXRuntimeInvalidArgument)
	return definitions[t].sizeBytes
}

func (t CxTypeCode) CxTypeCodePrimitiveCheckFof() bool {
	return definitions[t].primitive
}
