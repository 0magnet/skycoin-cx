package opcodetable

// BuiltinFunctionNameTableRow is one row of BuiltinFunctionNameTable, the name a program calls a
// built-in by and its code, an opcode number or a LibraryFunctionKey.
type BuiltinFunctionNameTableRow struct {
	BuiltinFunctionNameTableRowText CXBuiltinName
	BuiltinFunctionNameTableRowCode int
}
