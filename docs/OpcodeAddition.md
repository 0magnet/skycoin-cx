# Adding an opcode by hand

Nothing writes the opcode tables or switches. A person adds one row or one case to each
file below. The Go tests compare the files with each other, and each failure prints the
row or the case that is missing.

```
go test ./t1-cx-compiler-opcode-table
```

The example adds `i32.Double`, which takes one `i32` and gives one `i32`, as opcode 1081.

## Files of every opcode

Do the steps in this order and run the test after each one.

1. **Number.** Add a row at the end of `OpcodeLifecycleTable` in
   [opcode-lifecycle-table.go](../t1-cx-compiler-opcode-table/opcode-lifecycle-table.go) with the
   next number, the name and the language version. A number is never used twice, see
   [Conventions.md](Conventions.md) rules 7 and 8.

   ```go
   {1081, "i32.Double", 2612310001, 0, 0},
   ```

2. **Version.** Set `LanguageVersionCurrent` in
   [compiler-name-constants.go](../t1-cx-compiler-opcode-table/compiler-name-constants.go) and add
   the event to [opcode-history-language-version.go](../t1-cx-compiler-opcode-table/opcode-history-language-version.go).

   ```go
   // 2612310001  assigned      1081 i32.Double
   ```

3. **List.** Add the same row to [opcodes.csv](opcodes.csv).

   ```
   1081,i32.Double,2612310001,0,0,
   ```

4. **Handler.** Write an exported function in the package of the library, here
   [i32-opcodes.go](../t2-cx-runtime-language-opcodes/i32-opcodes.go).

   ```go
   func OpI32Double(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
   	outputs[0].I32Set(prgrm, 2*inputs[0].I32Get(prgrm))
   }
   ```

5. **Definition.** Add a row at the end of `OpcodeDefinitionTable` in
   [opcode-definitions.go](../t1-cx-compiler-opcode-table/opcode-definitions.go) with the handler,
   the inputs, the outputs and the operator. The comment above the table explains the
   columns.

   ```go
   {1081, "i32.Double", "opcodes.OpI32Double", "i32", "i32", ""},
   ```

6. **Signature.** [opcode-signatures.go](../t1-cx-compiler-opcode-table/opcode-signatures.go)
   has five places.
   - `OpcodeSignatureTableSize` is one more than the highest number, 1082.
   - `OpcodeParameterTable` gets one row at its end for each input and then for each
     output.

     ```go
     {OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
     {OpcodeParameterFormAtomic, valuetypes.CxTypeCodeI32, 0},
     ```

     A struct parameter also names its row of `OpcodeParameterStructTable`.
   - `OpcodeSignatureTable` gets the group, whether there is a handler, the index of the
     first parameter row, the count of inputs and the count of outputs. The test prints
     the index of the first free parameter row.

     ```go
     1081: {OpcodeGroupCxLanguage, true, 2396, 1, 1},
     ```

   - `OpcodeNameRowTable` gets the row of the opcode in `OpcodeLifecycleTable`, counted
     from 1. The test prints it.
   - `BuiltinFunctionNameTable` gets the name and the number, in name order. The compiler
     finds the name with a binary search. A name with a `-` has a `_` here.

     ```go
     {"i32.Double", 1081},
     ```

   When the last column of the definition names an operator, such as `"i32 add"`, the
   number also goes into `OpcodeOperatorTable`.

7. **Switch.** Add a case to the switch of the group. `opcodeDispatchFiles` in
   [opcode-dispatch_test.go](../t1-cx-compiler-opcode-table/opcode-dispatch_test.go) lists the
   file of each group. The core is
   [core-opcode-dispatch.go](../t2-cx-built-in-package-registration-of-minimum-packages/core-opcode-dispatch.go).

   ```go
   case 1081:
   	opcodes.OpI32Double(prgrm, inputs, outputs)
   ```

   An opcode of the groups `OpcodeGroupOsWithoutFiles`, `OpcodeGroupRegexp` and
   `OpcodeGroupTerminal` also goes into the long case of `core-opcode-dispatch.go` that
   calls the switch of the group. An opcode of `OpcodeGroupCxfx` goes into
   `cxfx-opcode-dispatch.go` and `cxfx-opcode-dispatch-webgl.go`.

8. **Test and text.** Add a CX program under `tests/functional`, describe the opcode in
   [LanguageGuide.md](../LanguageGuide.md) and add a line to the changelog.

## Files of some opcodes

- **An opcode the vm runs.** Without this the program runs on the old loop. Add the image
  opcode to [cx-ir-opcode.go](../t2-cx-runtime-compiled-program/cx-ir-opcode.go) and
  [opcode-name-table.go](../t2-cx-runtime-compiled-program/opcode-name-table.go), its row to
  [lower-opcode-table.go](../t2-cx-compiler-syntax-tree-to-compiled-program/lower-opcode-table.go) and its case to
  [machine-loop.go](../t2-cx-runtime-compiled-program-virtual-machine/machine-loop.go).
- **A scalar opcode of the LLVM target.** Add its row to
  [llvm-opcode-facts.go](../t2-cx-compiler-compiled-program-to-llvm/llvm-opcode-facts.go) and its runtime
  function to `runtime.c.txt`. A new operation also goes into
  `scalarOperationNameParts` of the test. `go test ./t2-cx-compiler-compiled-program-to-llvm` compares the rows.
- **A command of the CX host ABI.** [CxHostAbi.md](CxHostAbi.md) lists the files of the
  command struct. `go test ./t0-cx-runtime-abi-between-program-and-host` compares them.
- **A library that `--enable` names.** When the group has other opcodes too, add the
  opcode to `opcodeLibraryAssignmentTable` in
  [opcode-signature.go](../t1-cx-compiler-opcode-table/opcode-signature.go).
- **A new handler package.** Add its group to
  [opcode-group.go](../t1-cx-compiler-opcode-table/opcode-group.go), its switch file, a call of the
  switch, and its rows in `opcodeGroupByGoPackage` and `opcodeDispatchFiles` of the
  test. A build tag needs a second file with the opposite tag, as
  `cipher-opcode-dispatch_nocipher.go`, and a pair of `opcode-group-*-linked.go` files.

## A library function without an opcode

`osproc.CommandExecuteWithJoinedOutput` and `cxshell.ShellScriptExecute` are called through
`LibraryCall`. Such a function has its number in `LibraryFunctionLifecycleTable`, its row in
[library-function-definitions.go](../t1-cx-compiler-opcode-table/library-function-definitions.go),
its signature in
[library-function-signatures.go](../t1-cx-compiler-opcode-table/library-function-signatures.go),
its name in `BuiltinFunctionNameTable` and a case in the switch of its library. The same
test compares them.

## Deleting an opcode

Set the deprecated and the reassignable version of its row in `OpcodeLifecycleTable`, and add
the two events to the history and the versions to `opcodes.csv`. Then delete its definition
row, its signature row, its parameter rows, its two name rows and its case. The parameter
rows of later opcodes move up when a row in the middle goes away, so their first index
changes too. The test names each of them.
