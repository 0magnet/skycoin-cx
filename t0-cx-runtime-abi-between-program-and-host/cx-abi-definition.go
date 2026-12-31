package cxabi

// CxAbiDefinition is one host ABI. No host ABI uses a command of another one.
type CxAbiDefinition struct {
	// CxAbiDefinitionNameText comes before the point in the name of an opcode.
	CxAbiDefinitionNameText                 string
	CxAbiDefinitionCommandStructDefinitions []CxAbiCommandStructDefinition
}
