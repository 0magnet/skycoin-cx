package opcodetable

// OpcodeGroup is the package that holds the handler of an opcode. It decides
// the build tags the opcode is linked under, see OpcodeLinked.
type OpcodeGroup uint8

// Opcode groups. OpcodeGroupNone is a number without a definition row.
const (
	OpcodeGroupNone OpcodeGroup = iota
	// OpcodeGroupCxLanguage is t2-cx-runtime-language-opcodes and t2-cx-runtime-program-error-printer, and the rows
	// without a handler.
	OpcodeGroupCxLanguage
	// OpcodeGroupOsWithoutFiles is the time opcodes and os.ProgramExitWithCode in
	// t2-cx-built-in-package-registration-of-minimum-packages, left out by the nocxos tag.
	OpcodeGroupOsWithoutFiles
	// OpcodeGroupRegexp is t2-cx-built-in-package-regexp-opcodes, left out by the noregexp tag.
	OpcodeGroupRegexp
	// OpcodeGroupCxfx is t2-cx-built-in-package-graphics-and-sound-opcodes, linked only with the cxfx tag.
	OpcodeGroupCxfx
	// OpcodeGroupCipher is the cipher library in t2-cx-built-in-package-cipher-opcodes, left out by the
	// nocipher tag.
	OpcodeGroupCipher
	// OpcodeGroupNet is the net library in t2-cx-built-in-package-net-opcodes, in every build of cx and
	// in the cores built with cxcorelibrarynet.
	OpcodeGroupNet
	// OpcodeGroupFile is the file library in t2-cx-built-in-package-os-file-and-osproc-opcodes, left out by the nocxos
	// tag.
	OpcodeGroupFile
	// OpcodeGroupTerminal is the terminal library in t2-cx-built-in-package-registration-of-minimum-packages, in
	// every build and every core.
	OpcodeGroupTerminal
	// OpcodeGroupReflect is the reflect library in t2-cx-built-in-package-reflect-opcodes, in
	// every build and every core (decision D150).
	OpcodeGroupReflect
	// OpcodeGroupSerialize is the serialize library in t2-cx-built-in-package-serialize-opcodes, in
	// every build and every core (decision D150).
	OpcodeGroupSerialize
	// OpcodeGroupMeta is the meta library in t2-cx-built-in-package-meta-opcodes, in every
	// build and every core (decision D151).
	OpcodeGroupMeta
	// OpcodeGroupCxir is the cxir library in t2-cx-built-in-package-cxir-opcodes, in every
	// build and every core (decision D153).
	OpcodeGroupCxir
	// OpcodeGroupCompiler is the compiler library in t2-cx-built-in-package-compiler-opcodes,
	// in every build of cx and in no core, as it drives the Go compiler (decision D152).
	OpcodeGroupCompiler
	// OpcodeGroupOsproc is the osproc library, whose handlers share
	// t2-cx-built-in-package-os-file-and-osproc-opcodes with the file library and which the nocxos tag
	// leaves out (decisions D119 and D170).
	OpcodeGroupOsproc
	// OpcodeGroupHostAbi is the host ABI in t2-cx-built-in-package-cx-host-abi-opcodes, in every
	// build and every core. The file commands are in OpcodeGroupFile.
	OpcodeGroupHostAbi
	OpcodeGroupCount
)
