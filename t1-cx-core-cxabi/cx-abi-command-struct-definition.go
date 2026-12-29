package cxabi

// CxAbiCommandStructDefinition describes one command. Every field is an i64 after the
// header, first the inputs, then the outputs, in the order listed here.
type CxAbiCommandStructDefinition struct {
	CxAbiCommandStructDefinitionTypeCode               CxAbiCommandStructTypeCode
	CxAbiCommandStructDefinitionNameText               CxAbiCommandStructNameText
	CxAbiCommandStructDefinitionInputFieldNames        []CxAbiCommandStructFieldNameText
	CxAbiCommandStructDefinitionOutputFieldNames       []CxAbiCommandStructFieldNameText
	CxAbiCommandStructDefinitionVariableBytesDirection CxAbiCommandStructVariableBytesDirection
}
