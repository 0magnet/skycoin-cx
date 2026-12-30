package sourcechecks

import (
	"slices"
	"strings"
)

// NameCheckOpcodeUncheckedPackages keep their names. gl, glfw and al have those of OpenGL, GLFW and
// OpenAL. builtin and the types hold the operators and the statements of CX, which have no object.
var NameCheckOpcodeUncheckedPackages = map[NamePackageName]bool{
	"gl": true, "glfw": true, "al": true, "builtin": true, "bool": true, "ptr": true,
	"i8": true, "i16": true, "i32": true, "i64": true, "f32": true, "f64": true,
	"ui8": true, "ui16": true, "ui32": true, "ui64": true,
}

// NameCheckOpcodeObjectPackages are the packages and types that are themselves the object of their
// functions, so string.Concatenate starts with its verb.
var NameCheckOpcodeObjectPackages = map[NamePackageName]bool{"string": true, "regexp.Regexp": true}

// NameCheckFileNameEndFinding is the finding of a function that ends with Fof or Fon, rule R29.
const NameCheckFileNameEndFinding NameFindingText = "Fof and Fon are ends of file names, C7"

// NameCheckFileNameEndPresent reports whether the last of words is Fof or Fon.
func NameCheckFileNameEndPresent(words []NameWordText) bool {
	return len(words) > 0 && (words[len(words)-1] == "fof" || words[len(words)-1] == "fon")
}

// NameCheckOpcodeReadFinding returns why a function of a CX library breaks concept C7, the order
// object, verb, information, or has a word of rule R2, or "".
func NameCheckOpcodeReadFinding(row NameRow) NameFindingText {
	// A command of a host ABI is an opcode too. Its row of the command table is checked.
	if NameCheckOpcodeUncheckedPackages[row.NameRowPackage] || strings.HasPrefix(string(row.NameRowPackage), "cx-host-abi") {
		return ""
	}
	functionName := strings.TrimPrefix(string(row.NameRowDeclaredName), string(row.NameRowPackage)+".")
	words := NameWords(NameDeclaredIdentifier(functionName))
	if NameCheckFileNameEndPresent(words) {
		return NameCheckFileNameEndFinding
	}
	verbIndex := slices.IndexFunc(words, NameCheckOperationVerbCheck)
	if verbIndex < 0 {
		return "no verb, C7 has object, verb, information"
	}
	if verbIndex == 0 && !NameCheckOpcodeObjectPackages[row.NameRowPackage] {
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
