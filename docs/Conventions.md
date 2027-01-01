# Conventions

Every rule of this repository in one list. Each item links to its detailed
document or check script.

A new script that checks the source goes into
[scripts-check/](../scripts-check) next to its list, and a new script that
builds or runs cx goes into [scripts-test/](../scripts-test). The top folder
gets no new files.

1. **Tiers.** Every Go package sits one level below the root as
   `t<N>-cx-<system>-<subject>`. The systems are `compiler`, `runtime`,
   `operating-system-access`, `built-in-package` and `terminal-program`. The
   tier is a convention. A `t0` package imports no other CX package, `t1` is for
   the other shared packages, `t2` for the compiler, the runtime, operating
   system access and built-in packages, and `t3` for the terminal programs.
   A package imports its own tier or a lower one. A compiler or runtime package
   imports no operating system access and no built-in package. `make
   check-package-tiers` runs [package-tiers-check.sh](../scripts-check/package-tiers-check.sh). See the layout
   section of the [README](../README.md#repository-layout). The packages of
   the `t0-cx-runtime-file-system-go-module` and
   `t3-cx-terminal-program-cx-task-server-go-module` modules sit one
   level below their folder. An import of a package of this repository has a name,
   which `TestIntegrationImportNames` checks.
   A package that only one package of this repository uses, of up to about 500
   lines, moves into that package.
2. **Explicit Init.** No `func init()` outside package main. Setup is an
   exported Init function that the cx command (`t3-cx-terminal-program-cx-command-line`) calls in order. `make
   check-init-functions` runs [init-functions-check.sh](../scripts-check/init-functions-check.sh), which has no
   exceptions.
3. **No interface embedding.** An interface lists its methods and never
   embeds another interface. `make check-interface-embedding` checks it, with
   no exceptions.
4. **No recover.** No code outside `vendor/` calls `recover`. `make
   check-recover-calls` runs [recover-calls-check.sh](../scripts-check/recover-calls-check.sh) against
   [recover-calls-allowed.txt](../scripts-check/recover-calls-allowed.txt).
   `make check-panic-calls` runs [panic-calls-check.sh](../scripts-check/panic-calls-check.sh) against
   [panic-calls-allowed.txt](../scripts-check/panic-calls-allowed.txt), which only shrinks and
   gives the reason each remaining file still panics.
   `make check-assert-calls` runs [assert-calls-check.sh](../scripts-check/assert-calls-check.sh) against
   [assert-calls-allowed.txt](../scripts-check/assert-calls-allowed.txt) the same way for asserts.
5. **Two classes of error.** Path, file and network failures return their
   module's error struct, and every other failure is a crashing assert from
   `t0-cx-runtime-invariant-asserts`. See [ErrorHandling.md](ErrorHandling.md).
6. **Naming.** Self describing, hierarchical, lexicographically prefixed
   names in Java type name style. See the Naming section of
   [AGENTS.md](../AGENTS.md#naming) and
   [skycoin-cx#212](https://github.com/skycoin/skycoin-cx/issues/212).
   A Go file of a tier folder is named after what it declares, subject
   first, in lower case words joined by hyphens, with Go's suffixes such as
   `_test`, `_js` and `_tinygo` kept after an underscore. `make
   check-go-file-names` runs [go-file-names-check.sh](../scripts-check/go-file-names-check.sh),
   which has no exceptions. See
   [skycoin-cx#754](https://github.com/skycoin/skycoin-cx/issues/754).
   A Go file declares at most one package level type and is named after it,
   with the type's methods and its `<Type>...` functions beside it, so the
   files of a system sort together. `make check-go-file-one-type` checks it
   against
   [go-file-one-type-allowed.txt](../scripts-check/go-file-one-type-allowed.txt), which only
   shrinks. See
   [skycoin-cx#756](https://github.com/skycoin/skycoin-cx/issues/756).
7. **Opcode numbers are fixed.** Every opcode has a fixed number in
   `constants.OpcodeLifecycleTable` in
   [t1-cx-compiler-opcode-table/opcode-lifecycle-table.go](../t1-cx-compiler-opcode-table/opcode-lifecycle-table.go), mirrored in
   [opcodes.csv](opcodes.csv). A new opcode takes the next number after the
   highest. A deleted opcode keeps its row as deprecated, gets no handler, and
   its number is never reused before the row's reassignable version.
   Every live opcode also has a row in `constants.OpcodeDefinitionTable` in
   [t1-cx-compiler-opcode-table/opcode-definitions.go](../t1-cx-compiler-opcode-table/opcode-definitions.go)
   with its handler and signature. The signature tables and the opcode
   switches are written by hand, and the tests of t1-cx-compiler-opcode-table fail
   when they differ from it (decision D21). [OpcodeAddition.md](OpcodeAddition.md)
   lists every file that a new opcode changes.
8. **Opcode lifecycle.** Each row records the version the number was added,
   deprecated and becomes reassignable, 0 for the last two while live and 0
   added for opcodes older than versioning. Reassignable is the deprecated
   version plus one year (`OpcodeReassignmentIntervalYears`), same month and
   day, release 0001, so deprecated 2611200001 is reassignable from
   2711200001, and 29 February moves to 1 March. Every event is listed in
   order in [t1-cx-compiler-opcode-table/opcode-history-language-version.go](../t1-cx-compiler-opcode-table/opcode-history-language-version.go).
   A renamed opcode keeps its number and row, which takes the new name, and
   `constants.OpcodeRenameTable` records the old name and the version as a
   `renamed` event. An old name is a compile error and is never given to
   another opcode. A later rename may give it back to its own opcode, as
   2612300001 did with `string.ParseDecimalI8`.
   `go test ./t1-cx-compiler-opcode-table` fails when the table, the CSV and the history
   disagree.
9. **Language version.** The integer `yymmddnnnn`, the release date and the
   release number that day, for example 2611200001 is 2026-11-20 release
   0001. `constants.LanguageVersionCurrent` is stored in every serialized
   program and `Deserialize` rejects any other version. See the Language
   versions section of [LanguageGuide.md](../LanguageGuide.md#language-versions).
10. **Branching.** `main` is the only long-lived branch. One branch and one
    pull request per change, merged into `main` after the `check` jobs pass.
    See [CONTRIBUTING.md](../CONTRIBUTING.md#git-branching-model).
11. **Changelog.** Every user visible change adds a line under `Unreleased`
    in [CHANGELOG.md](../CHANGELOG.md) with its issue or pull request number.
12. **Compiler IR.** What the compiler emits, the in-memory program and its
    serialized form, is described in [IR.md](IR.md). A change to the IR or
    the serialized form updates it.
13. **Object model.** Every IR object type has a Def file, an `<Obj>Mng`
    manager that is the only place objects are allocated and released, and
    an `<Obj>Gid` generational index. One `CxIrState` owns every manager,
    no pointer to an object is kept at rest, and no manager holds an object
    after teardown. Files are named `<obj>_def.go`, `<obj>_mng.go`,
    `<obj>_gid.go`, `<obj>_fon.go` and `<obj>_fof.go`. The Gid and manager
    files are written by hand from one example and have no import, and `make
    check-object-model` runs [object-model-check.sh](../scripts-check/object-model-check.sh). See
    [ObjectModel.md](ObjectModel.md).
14. **Built-in libraries live under `sys/`.** A library implemented inside
    the compiler and runtime is a system library named `sys/<name>`, for
    example `sys/string`. It is marked as built in where it is documented,
    and a program must still import it explicitly (`import "sys/string"`).
    Using a `sys/` package without the import, or importing it without
    `sys/`, is a compile error. Its functions have verbose upper camel case
    names, for example `string.CompareBytesOrder`, and are never exposed
    as operators. `packages.DefaultPackages` in t0-cx-compiler-built-in-package-names lists them. See
    #380 and #379.
15. **GC reach.** The vm executor (`t2-cx-runtime-compiled-program-virtual-machine`) and the IR base
    (`t2-cx-runtime-compiled-program`) never import t1-cx-compiler-program-syntax-tree, which holds the collector.
    Every other place that
    allocates on the heap, ticks the collector or touches a GC root table
    has a two line `GCREACH:` comment above it or above its function. `make
    check-garbage-collector-access` runs [garbage-collector-access-check.sh](../scripts-check/garbage-collector-access-check.sh). See
    [GarbageCollector.md](GarbageCollector.md).
16. **System libraries.** File access, networking, processes and the hash and
    signatures of `sys/cipher` (see [CipherLibrary.md](CipherLibrary.md))
    are system libraries. Each function of a library that is hardcoded as
    opcodes, `file`, `net` and `cipher`, is its own row of the opcode table, in the
    opcode group of its library with the build tag of its package, named
    from the library down, `constants.OpcodeCipherHashStateNew`. Nothing is
    loaded or registered at run time (decision D119). The loader refuses a
    program that uses an opcode of a library its run does not enable, once
    before the run, so the run loop never checks a library. `osproc.CommandExecuteWithJoinedOutput` of the
    osproc library is still called through the opcode `LibraryCall` with a
    library number and a function number, and the run checks at every
    call that the library is enabled. The other osproc functions are
    opcodes 978 to 983 in `OpcodeGroupOsproc`, whose handlers share the
    package of the file library, so `OpcodeOsprocOf` tells them apart by number.
    Library numbers (`constants.LibraryTable`) and the function numbers of
    each library (`constants.LibraryFunctionLifecycleTable`) in
    [t1-cx-compiler-opcode-table/library-table.go](../t1-cx-compiler-opcode-table/library-table.go) follow rules 7
    and 8: fixed for life, a new one takes the next number, a deleted one is
    deprecated and not reused before its reassignable version, 0 is never
    assigned. `constants.LibraryPolicyEnabledWhenImported` is the default
    for a library `--enable` does not name. Each live function called
    through `LibraryCall` has a row of
    `constants.LibraryFunctionDefinitionTable` with its handler and
    signature, and a case in the switch of its library
    (decision D96). See the System libraries section
    of [LanguageGuide.md](../LanguageGuide.md#system-libraries) and #492.
17. **Variable scoping.** A name in a function body is a local, a
    parameter or result, or a global the function declares, and nothing
    else. Every function lists the globals it uses in a `global`
    statement at the top of its body, its own package's included, and
    reaches a global of another package as `package.name` or through an
    import into scope. No name may shadow another: a local, parameter,
    result, loop variable or `:=` name never has the name of a global, an
    imported package, a function or a type of its package, or a variable
    of an enclosing block. The compiler keeps the statements in
    `t2-cx-compiler-syntax-tree-builder/scope-global-declare.go`, checks each use where a body resolves
    a global (`GlobalSymbolGet`) and each declaration where it enters the
    symbol table (`SymbolTableSymbolAddFon`).
    `import "pkg"` reaches the members of `pkg` only as `pkg.name`. An
    import into scope, `import . "pkg"` or `import (a, b) "pkg"` for the
    package and `import file . "pkg"` or `import file (a, b) "pkg"` for
    its file, adds the names as shorthands that compile to `pkg.name`. A
    name brought into scope never masks a local, parameter, result,
    global, function, type, imported package or name of another import.
    Masking is a compile error, and a warning in a function under a
    `//cx:masking warning` directive on the line before it. The compiler
    keeps the imports in `t2-cx-compiler-syntax-tree-builder/scope-import-directive.go`, resolves a
    shorthand where a body names an identifier (`PrimaryIdentifier`) or
    a type (`DeclarationSpecifiersStruct`), and checks masking once the
    declarations of a package are known (`ImportScopedCheck`) and where a
    local enters the symbol table. See the Global variables, Scopes and
    shadowing and Imports into scope sections of
    [LanguageGuide.md](../LanguageGuide.md), #486 and #487.
18. **Strings on the run path.** The old loop does no string operation
    on its run path outside printing, failure branches and the boundaries
    to Go and the OS. See [StringsHotPath.md](StringsHotPath.md) and #412.
19. **Execution records.** Every program of `tests/` is either an execution
    record in [tests/execution-records.txt](../tests/execution-records.txt),
    its program, input and output hashes and exit code, or excluded there
    with a reason. `TestIntegrationExecutionRecords`, part of `make check`, runs each
    record on the old loop, vm, the round trip through the image and the
    built executable and fails on any other result. `make records` writes
    the file from the old loop and is never part of `make check`. See
    [ExecutionRecords.md](ExecutionRecords.md) and #507.
20. **Host separation.** Only the host reaches files, sockets, the clock,
    random numbers, processes, the terminal and windows. Every other place
    that does has a `VIOLATION HOST-nnn:` comment with the code and class of
    [host-use-codes.txt](../scripts-check/host-use-codes.txt), and `make check-hostseparation`
    fails on a new one. See [HostSeparation.md](HostSeparation.md).
21. **Limits are powers of two.** A limit that we choose for a count or a
    size is a power of two, such as 256 array elements or 1024 lines of a
    terminal. K always means 1024. The code writes a limit above 1024 as a
    product with 1024, such as `128 * 1024` for a file of 128K. This rule
    does not cover pixels and other measures of a layout, times, or a number
    that a protocol, a file format or a standard sets, such as the 66
    characters of a public key. A change that touches an older limit with
    another value corrects the value.
