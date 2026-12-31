package opcodetable

// LibraryFunctionRename is one row of LibraryFunctionRenameTable.
type LibraryFunctionRename struct {
	LibraryCode    int
	FunctionCode   int
	BuiltinNameOld CXBuiltinName
	BuiltinNameNew CXBuiltinName
	Version        int64
}

// LibraryFunctionRenameTable is every rename of a live row of LibraryFunctionLifecycleTable, in
// version order. A row keeps its number and holds the new name. Read only.
var LibraryFunctionRenameTable = [...]LibraryFunctionRename{
	{LibraryCodeOsproc, 1, "os.Run", "osproc.Run", 2611290003},
	{LibraryCodeOsproc, 1, "osproc.Run", "osproc.CommandWithJoinedOutputExecuteFon", 2612290007},
	{LibraryCodeCxshell, 1, "cxshell.Run", "cxshell.ShellScriptExecuteFon", 2612290007},
	{LibraryCodeOsproc, 1, "osproc.CommandWithJoinedOutputExecuteFon", "osproc.CommandExecuteWithJoinedOutput", 2612300001},
	{LibraryCodeCxshell, 1, "cxshell.ShellScriptExecuteFon", "cxshell.ShellScriptExecute", 2612300001},
}

// LibraryFunctionRenamedFindFof returns the last rename of the library function with a former name.
func LibraryFunctionRenamedFindFof(formerName CXBuiltinName) (LibraryFunctionRename, bool) {
	var last LibraryFunctionRename
	found := false
	for _, rename := range LibraryFunctionRenameTable {
		sameFunction := rename.LibraryCode == last.LibraryCode && rename.FunctionCode == last.FunctionCode
		if rename.BuiltinNameOld == formerName || (found && sameFunction) {
			last, found = rename, true
		}
	}
	return last, found
}
