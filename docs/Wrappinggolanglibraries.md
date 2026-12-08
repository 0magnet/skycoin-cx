# Wrapping a Go library for CX

A Go library reaches CX in one of two ways. A library outside skycoin-cx lives
in its own Go module and registers its functions with a cx built from a small
main package, as a Caddy plugin is linked with xcaddy. This is the route for a
new library. A built-in package lives in skycoin-cx with an opcode row for each
function, the route the standard packages take, described after it.

## Libraries outside skycoin-cx

A binding module imports
[t4-cx-runtime-extension](../t4-cx-runtime-extension) and exports a function
that returns its `extension.Library`.

```go
func Library() extension.Library {
	return extension.Library{
		LibraryName: "toyhost",
		LibraryFunctions: []extension.Function{{
			FunctionName:    "toyhost.Greeting",
			FunctionInputs:  "str",
			FunctionOutputs: "str",
			FunctionRun: OpGreeting,
		}},
	}
}
```

1. **Name each function** as CX calls it, package then function. The package
   becomes importable as `sys/<package>`.

2. **Give its signature** as text, the CX types separated by spaces: an
   atomic type such as `i32` or `str`, a slice such as `[]ui8`, or a struct
   as `name:package.Struct`.

3. **Write the handler** with the signature
   `func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue)`.
   It reads its inputs and writes its outputs with the `CXValue` getters and
   setters, as the handlers of the built-in packages do.

4. **Gate it when it reaches the host.** A library with a `LibraryName` runs
   only when `--enable` names it. Without one its functions are always
   callable.

5. **Give back what a program leaves open** with a `LibraryRunEnd`, which
   cx calls after each run, such as a terminal screen a program did not
   close.

6. **Add structs** with a `LibraryPackageRegister` that calls
   `extension.PackageRegister` and then `StructAdd`, as `PackageRegister` of
   a built-in package does. Without one each package is registered empty.

A cx that calls the library is built from a main package in any module.

```go
package main

import (
	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	"example.com/cx-toyhost"
)

func main() { cx.MainWithLibraries(toyhost.Library()) }
```

`go build` of that package gives a cx with every built-in and the registered
functions. `cx.MainWithLibraries` registers each library before the command
runs and exits with an error when a name is taken or a type is unknown. There
is no `func init`.

A registered function gets an opcode number from 65536 up when it registers.
The compiler finds it by name as it finds a built-in. The opcode switch runs
the built-ins as before and a number it does not handle falls through to the
registered table, so built-ins run at the same speed. The numbers depend on
the order of registration, so a serialized program runs only on a cx that
registers the same libraries in the same order.

The old loop runs every registered function. vm runs one only through its vm
form, `FunctionVmRun`, a `func(memory []byte, block uint32)` for a
function of scalars that reads its inputs and then writes its outputs in the
block from `block`, packed in order. A function without one makes
`--executor=auto` run the program on the old loop, and `--executor=vm` stops
with `cannot run on vm: opcode outside subset <name>`. The LLVM executor, the
`cx build` cores and chain mode run no registered function.

The test in
[t11-cx-command-cx/extension-library_test.go](../t11-cx-command-cx/extension-library_test.go)
registers two small libraries and runs them on the old loop and on vm.

## Built-in packages

A CX built-in package wraps Go code as a set of native functions. The steps
below use [t4-cx-library-regexp](../t4-cx-library-regexp) as the worked example. It is small and has
every part. A library that reaches the operating system or links a module
outside the standard library is a system library instead, see
[Conventions.md](Conventions.md) rule 16.

1. **Give every function an opcode row.** Add a row for each function to
   `constants.OpcodeLifecycleTable` in
   [t1-cx-core-opcodetable/opcode-lifecycle-table.go](../t1-cx-core-opcodetable/opcode-lifecycle-table.go), taking the next
   number after the highest, and mirror it in [opcodes.csv](opcodes.csv).
   t4-cx-library-regexp has the `regexp.Compile` row and the rows after it. See
   [Conventions.md](Conventions.md) rules 7 and 8.

2. **Write the handlers.** A handler is an exported function with the
   signature
   `func(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue)`.
   It reads its inputs and writes its outputs with the `CXValue` getters
   and setters. `OpRegexpCompile` in [t4-cx-library-regexp/regexp-opcodes.go](../t4-cx-library-regexp/regexp-opcodes.go)
   reads a string with `inputs[0].StrGet(prgrm)` and writes its error
   with `outputs[1].StrSet(prgrm, ...)`.

3. **Define each function.** Add a row to `constants.OpcodeDefinitionTable`
   in [t1-cx-core-opcodetable/opcode-definitions.go](../t1-cx-core-opcodetable/opcode-definitions.go)
   with the number, name, handler, inputs and outputs, for example
   `{203, "regexp.Compile", "regexp.OpRegexpCompile", "str", "r:regexp.Regexp str", ""}`.
   A new handler package also needs its group in `constants.OpcodeGroup`, an
   entry in `goFunctionPackages` of t2-cx-core-opcodegen and, for a build tag,
   a pair of `opcodes_linked_*.go` files and a `dispatchGroups` entry. Run
   `make generate-opcodes`, which writes the signature tables and adds the
   handlers to the opcode switch (decision D21). There is no registration.
   A function that is one Go call on atomic operands can name that call as
   its handler instead, `"cxfx.gl.Clear(uint32(%0))"` with `%N` for input N,
   and its case makes the call inline, writing the value to the one output
   when there is one.

4. **Write `PackageRegister(prgrm *ast.CXProgram)`** when the package has
   types or structs. In [t4-cx-library-regexp/package-register.go](../t4-cx-library-regexp/package-register.go) it calls
   `ast.PackageMake(prgrm.CXProgramNameIntern("regexp"))`, then
   `prgrm.PackageAdd` and `StructAdd` for the `Regexp` struct. Call it from
   `PackagesRegister` in [t7-cx-runtime-libraries/library-package-register.go](../t7-cx-runtime-libraries/library-package-register.go), next to
   `regexp.PackageRegister(prgrm)`. There is no `func init`.

5. **Make it importable.** Add the package name to `DefaultPackages` in
   [t0-cx-core-syspackages/package-default-import.go](../t0-cx-core-syspackages/package-default-import.go). CX code then
   imports it as `sys/<name>`.

6. **Respect the tiers.** The package is named `t<N>-<name>`, where N is one
   more than the highest tier it imports, and it must sit below
   t5-cx-runtime-core, which holds the opcode switch. t4-cx-library-regexp imports
   t3-cx-core-ast, so it is tier 4.

To make the package optional, give its files a build tag and the
`PackageRegister` an empty stand in under the opposite tag, as t4-cx-library-regexp does
with `noregexp`. Pass concrete Go types to the wrapped library, not
interfaces. `make check` runs the tier, init, opcode table and object model
checks.

### System libraries

A system library function has no opcode row. It is called through
`LibraryCall`, and the run checks that its library is enabled first, see
[Conventions.md](Conventions.md) rule 16.

1. **Give it a number.** Add a row to `constants.LibraryFunctionLifecycleTable`
   in [t1-cx-core-opcodetable/library-table.go](../t1-cx-core-opcodetable/library-table.go), taking the
   next number of its library.

2. **Write the handler** as for an opcode, exported, in the package of the
   library: t5-cx-library-fileopcodes for file and process, t4-cx-library-netopcodes for net. The cipher
   library is opcodes instead, see Conventions.md rule 16. A function that reads and writes only scalars may also have a vm
   form, `func(memory []byte, block uint32)`, which reads its inputs and then
   writes its outputs in the block from `block`.

3. **Define it.** Add a row to `constants.LibraryFunctionDefinitionTable` in
   [t1-cx-core-opcodetable/library-function-definitions.go](../t1-cx-core-opcodetable/library-function-definitions.go),
   for example
   `{LibraryCodeOsproc, 1, "osproc.Run", "fileopcodes.OpOsprocRun", "str i32 i32 str", "i32 i32 str"}`.
   Run `make generate-opcodes`, which writes the signature tables and adds the
   handler to the switch of its library (decision D96). There is no
   registration. A new library also needs its number in `LibraryTable`, a
   `libraryDispatches` entry in t2-cx-core-opcodegen, and a call of
   `opcodes.LibraryLink` with its two switches from the `PackageRegister` of
   its package.
