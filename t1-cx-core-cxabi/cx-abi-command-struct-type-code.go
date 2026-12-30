package cxabi

// CxAbiCommandStructTypeCode is the number of a command in its header. A number is fixed for
// life. The highest bit is set when the struct has a variable size.
type CxAbiCommandStructTypeCode uint16

// cxAbiCommandStructTypeCodeVariable is the bit of a command with a variable size.
const cxAbiCommandStructTypeCodeVariable CxAbiCommandStructTypeCode = 0x8000

// CxAbiCommandStructTypeCodeVariableSizeCheckFof reports whether commands of this type hold bytes.
func (commandType CxAbiCommandStructTypeCode) CxAbiCommandStructTypeCodeVariableSizeCheckFof() bool {
	return commandType&cxAbiCommandStructTypeCodeVariable != 0
}

// CxAbiCommandStructTypeCodeInputBytesCheckFof reports whether the program writes the bytes
// after the fields.
func (commandType CxAbiCommandStructTypeCode) CxAbiCommandStructTypeCodeInputBytesCheckFof() bool {
	switch commandType {
	case CxAbiCommandStructTypeCodeStringCreate, CxAbiCommandStructTypeCodeByteBufferWriteBytesFromCommandStruct, CxAbiCommandStructTypeCodeOsFileDescriptorWriteBytesFromCommandStruct:
		return true
	}
	return false
}

// CxAbiCommandStructTypeCodeTableIndexReadFof returns the number without the variable size bit.
func (commandType CxAbiCommandStructTypeCode) CxAbiCommandStructTypeCodeTableIndexReadFof() int {
	return int(commandType &^ cxAbiCommandStructTypeCodeVariable)
}

// cxAbiCommandStructTypeCodeLlmFirst is where the numbers of the host ABIs of the LLM start.
const cxAbiCommandStructTypeCodeLlmFirst = 0x0100

// CxAbiCommandStructTypeCodeLlmCheckFof reports whether the command works on token_memory.
func (commandType CxAbiCommandStructTypeCode) CxAbiCommandStructTypeCodeLlmCheckFof() bool {
	return commandType.CxAbiCommandStructTypeCodeTableIndexReadFof() >= cxAbiCommandStructTypeCodeLlmFirst
}
