package opcodetable

// LibraryFunctionDefinitionTable gives every live function of
// LibraryFunctionLifecycleTable its handler and signature, by library and
// then number. The signature tables of library-function-signatures.go and one
// switch per library follow from it, and the tests of this package compare them, so
// the library functions are fixed when cx is compiled (decision D96). Only
// osproc.CommandExecuteWithJoinedOutput and cxshell.ShellScriptExecute are left here, as the functions of the other
// libraries are opcodes (decision D119).
//
// GoFunction is the Go function the switch of the old loop calls,
// package.Function, with the package fileopcodes (t2-cx-built-in-package-os-file-and-osproc-opcodes,
// left out by the nocxos tag) for osproc and registry
// (t2-cx-built-in-package-registration-of-all-packages) for cxshell. Inputs and Outputs are spelled as in
// OpcodeDefinitionTable. Read only.
var LibraryFunctionDefinitionTable = [...]LibraryFunctionDefinition{
	// library, number, name, handler, inputs, outputs
	{LibraryCodeOsproc, 1, "osproc.CommandExecuteWithJoinedOutput", "fileopcodes.OpOsprocCommandExecuteWithJoinedOutput", "str i32 i32 str", "i32 i32 str"},
	{LibraryCodeCxshell, 1, "cxshell.ShellScriptExecute", "registry.OpCxshellShellScriptExecute", "str", "i32 str str"},
}

// LibraryFunctionDefinition is one row of LibraryFunctionDefinitionTable.
type LibraryFunctionDefinition struct {
	LibraryCode  int
	FunctionCode int
	BuiltinName  CXBuiltinName
	GoFunction   DefinitionGoFunctionText
	Inputs       DefinitionParameterTypesText
	Outputs      DefinitionParameterTypesText
}

// LibraryFunctionCallDefined reports whether library has a function called
// through OpLibraryCall, which runs only while the whole library is enabled.
func LibraryFunctionCallDefined(library int) bool {
	for _, row := range LibraryFunctionDefinitionTable {
		if row.LibraryCode == library {
			return true
		}
	}
	return false
}
