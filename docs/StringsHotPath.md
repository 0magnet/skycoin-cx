# Strings on the run path

## Purpose

The interpreter uses no string operations on its run path, only fixed size
integers and Gids (#407, #411 rule 5). Strings appear at the boundaries:
error text, printing, and the Go and OS calls of the system libraries. A
review keeps this rule. The check that gave each string operation a code was
removed on 2026-12-30.

## The run path

The run path is `RunCxAst` in t2-cx-runtime-syntax-tree-interpreter and every opcode handler, a
function with the `OpcodeGoFunction` signature, and every `HostCommandExecutorCommandExecuteFon`
method, which the host opcodes call through the `hostcommand.HostCommandExecutor`
interface (docs/Sandbox.md), with everything they call in this module.

A string operation is a comparison, concatenation, switch, index, slice or
range on a string, a conversion between a string and bytes, a lookup in a
map keyed by strings, a call into `fmt`, `strings`, `errors` or `log`, and a
call that passes or returns a string.

The str to f32 and f64 opcodes pass a view of the program bytes to
strconv.ParseFloat. Printing appends to the format buffer of the program,
names viewed from the string pool and the byte tables of the type, built-in
and library function names, and numbers with `strconv.Append*`.

## Boundaries

D139 sets how the system libraries hold text. Each library has one state
struct, a single global, that holds managers with fixed size slots in a
backing array, like the managers of t1-cx-compiler-program-syntax-tree. A string field is a
`stringpool.StringGid`, never a Go string, and every allocation names the
pool it goes to. The pool keeps the bytes of every string in one arena with
the offset and length of each slot, and finds a string by a hash table over
those bytes, so interning takes no Go string either.

An opcode passes Gids, fixed structs and byte views of program memory. A Go
string exists only at the call into Go or the OS that takes one, such as
`os.Root.Open` or `net.Dial`. It is a view of the pool or program bytes made
with `unsafe.String` and held for that call only, so it does not allocate.
Where Go has a `[]byte` API the call uses it.

## Reporters

A failure branch hands the integers, Gids and byte views of the failure to
a reporter, a function that builds the text and ends the process, or the run
with `ast.RuntimeFaultRaise`, so the text is built only after the run has
failed. Its callers pass no text.

```go
object := state.CXLineMng.CXLineFind(gid)
if object == nil {
	cxIrStateGidReport(&state.CxIrStateRunInvariant, CXLineGidTypeNumber, int64(gid), len(state.CXLineMng.CXLineMngObjects))
}
```

The Gid checks of t1-cx-compiler-program-syntax-tree and of the string pool report this
way, and only reporters call the asserts of t0-cx-runtime-invariant-asserts from the run
path. A failure that a CX program or its caller gets back, such as
`CXProgramLookupError`, `RuntimeLibraryDisabled` or a serializer error, is
a struct of integers or byte views whose `Error` method builds the text when
it is printed. A runtime error of a CX program is data in
`RuntimeErrorRecord` until the loop has returned, see [ErrorHandling.md](ErrorHandling.md#cx-programs).
