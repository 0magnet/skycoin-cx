package main

import (
	"regexp"
	"slices"
	"strings"
)

// NameCheckOperationVerbs are verbs of commands and of CX functions that are not in
// NameCheckVerbs, which holds the verbs that may not lead a Go function.
var NameCheckOperationVerbs = map[NameWordText]bool{
	"accept": true, "bind": true, "compare": true, "compile": true, "concatenate": true, "connect": true,
	"count": true, "decapsulate": true, "decrypt": true, "derive": true, "draw": true, "encapsulate": true, "encrypt": true,
	"exit": true, "finish": true, "flush": true, "identify": true, "kill": true,
	"listen": true, "move": true, "receive": true, "recover": true, "rename": true, "seek": true,
	"send": true, "sync": true, "trim": true, "wait": true,
}

// NameCheckAbiRefusedWords are the words that rules R24, R26 and R27 of docs/NamingStandard.md
// refuse in a command or a field.
var NameCheckAbiRefusedWords = map[NameWordText]NameFindingText{
	"position":  "position, R24 takes an offset that says which byte and from where",
	"requested": "requested, R26 takes to_read or to_write",
	"completed": "completed, R26 takes read or written",
	"handle":    "handle, R27 takes os_file_descriptor",
	"handles":   "handles, R27 takes os_file_descriptor",
}

// NameCheckAbiQuantityWords are the words of rule R24 that must follow the thing they count,
// name or measure.
var NameCheckAbiQuantityWords = map[NameWordText]bool{
	"gid": true, "count": true, "offset": true, "address": true, "index": true, "number": true,
	"code": true, "seed": true, "bytes": true, "size": true,
	"seconds": true, "milliseconds": true, "microseconds": true, "nanoseconds": true,
}

// NameCheckAbiUnspecificWords say nothing of what a quantity belongs to, or only as a part
// of a longer name, so input_byte_count and context_create fail and input_string_byte_count passes.
var NameCheckAbiUnspecificWords = map[NameWordText]bool{
	"input": true, "output": true, "first": true, "second": true, "last": true, "total": true,
	"byte": true, "bytes": true, "token": true, "key": true, "error": true, "exit": true,
	"read": true, "write": true, "written": true, "wait": true, "start": true, "end": true,
	"buffer": true, "file": true, "context": true, "queue": true, "decode": true,
	"state": true, "clock": true, "memory": true, "source": true, "test": true, "run": true,
}

// The forms of a command (R21), of a field (R23) and of the end of an offset (R25).
var (
	NameCheckAbiCommandPattern     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*_[a-z0-9]+(-[a-z0-9]+)*$`)
	NameCheckAbiFieldPattern       = regexp.MustCompile(`^(input|output)(_[a-z0-9]+)+$`)
	NameCheckAbiOffsetPartsPattern = regexp.MustCompile(`_(first|last)_[a-z0-9]+_offset_from(_[a-z0-9]+)+_start$`)
)

// NameCheckAbiFindingReadFof returns why the name of a command or of a field breaks rules R21
// to R27 of docs/NamingStandard.md, or "".
func NameCheckAbiFindingReadFof(row NameRow) NameFindingText {
	words := NameWords(NameDeclaredIdentifier(strings.ReplaceAll(string(row.NameRowDeclaredName), "-", "_")))
	for _, word := range words {
		if finding := NameCheckAbiRefusedWords[word]; finding != "" {
			return finding
		}
		if NameCheckVagueWords[word] {
			return NameFindingText("vague word " + word)
		}
	}
	if index := slices.Index(words, "descriptor"); index >= 0 && (index < 2 || words[index-1] != "file" || words[index-2] != "os") {
		return "descriptor, R27 takes os_file_descriptor"
	}
	if row.NameRowDeclarationType == "abi_command" {
		return NameCheckAbiCommandFindingReadFof(row)
	}
	return NameCheckAbiFieldFindingReadFof(row, words)
}

// NameCheckAbiCommandFindingReadFof checks the form object_verb-information of rule R21.
func NameCheckAbiCommandFindingReadFof(row NameRow) NameFindingText {
	if !NameCheckAbiCommandPattern.MatchString(string(row.NameRowDeclaredName)) {
		return "command not object_verb-information, R21"
	}
	commandObject, operation, _ := strings.Cut(string(row.NameRowDeclaredName), "_")
	verb, _, _ := strings.Cut(operation, "-")
	if !NameCheckOperationVerbCheckFof(NameWordText(verb)) {
		return NameFindingText(verb + " is not a verb, R21 has the verb after the object")
	}
	if NameCheckAbiUnspecificWords[NameWordText(commandObject)] {
		return NameFindingText("object " + commandObject + " does not say of what, R21")
	}
	return ""
}

// NameCheckOperationVerbCheckFof reports whether word is a verb of a command or of a CX function.
func NameCheckOperationVerbCheckFof(word NameWordText) bool {
	return NameCheckVerbs[word] || NameCheckOperationVerbs[word]
}

// NameCheckAbiFieldFindingReadFof checks the rules of a field, R22 to R26.
func NameCheckAbiFieldFindingReadFof(row NameRow, words []NameWordText) NameFindingText {
	if !NameCheckAbiFieldPattern.MatchString(string(row.NameRowDeclaredName)) {
		return "field without the prefix input_ or output_, R23"
	}
	if (row.NameRowDeclarationType == "abi_field_input" && words[0] != "input") || (row.NameRowDeclarationType == "abi_field_output" && words[0] != "output") {
		return NameFindingText("prefix " + words[0] + "_ in the other group of fields, R23")
	}
	bytesWord := slices.Contains(words, "bytes")
	if bytesWord && row.NameRowDeclarationType != "abi_field_bytes" {
		return "bytes before the last field, R22"
	}
	if !bytesWord && row.NameRowDeclarationType == "abi_field_bytes" {
		return "last field without the word bytes, R22"
	}
	if len(words) == 2 {
		return NameFindingText(words[1] + " does not say of what, R24")
	}
	specific := false
	for wordIndex, word := range words {
		if NameCheckAbiQuantityWords[word] && !specific {
			return NameFindingText(word + " does not say of what, R24")
		}
		// A string and a byte buffer are objects of the host, though string, byte and buffer alone are not specific.
		hostObject := word == "string" || (word == "buffer" && words[wordIndex-1] == "byte")
		specific = specific || hostObject || (!NameCheckAbiUnspecificWords[word] && !NameCheckTypeWords[word])
	}
	if slices.Contains(words, "offset") && !NameCheckAbiOffsetPartsPattern.MatchString(string(row.NameRowDeclaredName)) {
		return "offset does not say which byte and from where, R25"
	}
	return ""
}
