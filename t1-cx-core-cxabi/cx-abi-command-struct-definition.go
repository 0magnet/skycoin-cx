package cxabi

// CxAbiCommandStructDefinition describes one command: after the header come the inputs, the
// outputs and at most one field of bytes, so every field has a fixed offset.
type CxAbiCommandStructDefinition struct {
	CxAbiCommandStructDefinitionTypeCode CxAbiCommandStructTypeCode
	CxAbiCommandStructDefinitionNameText CxAbiCommandStructNameText
	// Each input and each output is an i64.
	CxAbiCommandStructDefinitionInputFieldNames  []CxAbiCommandStructFieldNameText
	CxAbiCommandStructDefinitionOutputFieldNames []CxAbiCommandStructFieldNameText
	// CxAbiCommandStructDefinitionBytesFieldName is the field of variable size, "" without one.
	// Its prefix input_ or output_ says who writes it.
	CxAbiCommandStructDefinitionBytesFieldName CxAbiCommandStructFieldNameText
}
