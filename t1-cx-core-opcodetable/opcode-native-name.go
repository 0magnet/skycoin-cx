package opcodetable

import "strings"

// OpcodeNativeNameMakeFof returns the name a program calls the opcode by. A CX name has no
// hyphen, so cx-host-abi.os-file_create is cx_host_abi.os_file_create.
func OpcodeNativeNameMakeFof(opcodeName CXBuiltinName) CXBuiltinName {
	return CXBuiltinName(strings.ReplaceAll(string(opcodeName), "-", "_"))
}
