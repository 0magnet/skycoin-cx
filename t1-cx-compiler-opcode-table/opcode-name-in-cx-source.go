package opcodetable

import "strings"

// OpcodeNameInCxSourceMakeFof returns the name a program calls the opcode by. A CX name has no
// hyphen, so cx-host-abi.os-file_create is cx_host_abi.os_file_create.
func OpcodeNameInCxSourceMakeFof(opcodeName CXBuiltinName) CXBuiltinName {
	return CXBuiltinName(strings.ReplaceAll(string(opcodeName), "-", "_"))
}
