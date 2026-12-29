package main

// function is a declared function of the module with its calls and sites.
type function struct {
	qualifiedName    functionQualifiedName
	calls            []functionQualifiedName
	sites            []site
	opcodeGoFunction bool
	// hostCommandExecute is a HostCommandExecutorCommandExecuteFon method, which the host
	// opcodes reach through hostcommand.HostCommandExecutor, so a root as well.
	hostCommandExecute bool
	// reporter is a function whose doc comment says STRHOT REPORTER. The
	// walk does not enter it, see docs/StringsHotPath.md.
	reporter bool
	// reporterProblem is why a reporter breaks the reporter rule, or "".
	reporterProblem reporterProblemText
	parent          functionQualifiedName // the caller it was first reached from
	// position is file:first line-last line of the declaration.
	position declarationPositionText
}
