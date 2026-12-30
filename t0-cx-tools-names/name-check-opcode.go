package main

import "strings"

// NameCheckOpcodeForeignPackages keep the names of OpenGL, GLFW and OpenAL, which their
// programs and documents use. builtin holds the operators and the statements of CX.
var NameCheckOpcodeForeignPackages = map[NamePackageName]bool{"gl": true, "glfw": true, "al": true, "builtin": true}

// NameCheckOpcodeFindingReadFof returns why a function of a CX library breaks question Q7, the
// verb last and then Fof or Fon, or has a word of rule R2, or "".
func NameCheckOpcodeFindingReadFof(row NameRow) NameFindingText {
	// A command of a host ABI is an opcode too. Its row of the command table is checked.
	if NameCheckOpcodeForeignPackages[row.NameRowPackage] || strings.HasPrefix(string(row.NameRowPackage), "cx-host-abi") {
		return ""
	}
	functionName := strings.TrimPrefix(string(row.NameRowDeclaredName), string(row.NameRowPackage)+".")
	words := NameWords(NameDeclaredIdentifier(functionName))
	last := len(words) - 1
	if last < 1 || (words[last] != "fof" && words[last] != "fon") {
		return "no Fof or Fon at the end, Q7"
	}
	if !NameCheckOperationVerbCheckFof(words[last-1]) {
		return NameFindingText(words[last-1] + " is not a verb, Q7 has the verb before Fof or Fon")
	}
	if last < 2 {
		return NameFindingText(words[0] + " does not say of what, Q1")
	}
	for _, word := range words {
		if NameCheckVagueWords[word] {
			return NameFindingText("vague word " + word)
		}
		if NameCheckAbbreviations[word] {
			return NameFindingText("abbreviation " + word)
		}
	}
	return ""
}
