# Object model of the CX IR

This is the standard for how the compiler IR in `t1-cx-compiler-program-syntax-tree` and the packages
around it hold their objects. Every IR object type has a definition, a
manager that owns every object of that type, and a generational index that
names one object. One struct, `CxIrState`, owns every manager.
[RunState.md](RunState.md) gives the same rules for a program that runs.

The IR itself is described in [IR.md](IR.md). The migration to this standard
is tracked in [#299](https://github.com/skycoin/skycoin-cx/issues/299),
which replaces the earlier plan in #5 to #9. Every place in the code that does
not follow the standard yet is listed in
[objectmodel-sites.csv](objectmodel-sites.csv), see [Inventory](#inventory).

## Contents

* [The two files](#the-two-files)
* [Rules of a gid and a manager](#rules-of-a-gid-and-a-manager)
* [Managers with a limit](#managers-with-a-limit)
* [Object types](#object-types)
* [Files](#files)
* [Def, the object](#def-the-object)
* [Gid, the generational index](#gid-the-generational-index)
* [Mng, the manager](#mng-the-manager)
* [Fon and Fof, helper functions](#fon-and-fof-helper-functions)
* [CxIrState, the single owner](#cxirstate-the-single-owner)
* [Rules](#rules)
* [Teardown](#teardown)
* [Fixed size](#fixed-size)
* [Naming](#naming)
* [Errors](#errors)
* [Compile benchmark](#compile-benchmark)
* [Migration](#migration)
* [Inventory](#inventory)

## The two files

Each object type has its own gid file and its own manager file. Both are written
out in full, and neither imports anything. There is no package for gids, no
generator and no generic type. The two files of `CXArgument` are the example.
Another object type has the same two files with its own name and type number.

`cx-argument_gid.go` is

```go
package ast

// CXArgumentGid names one CXArgument.
type CXArgumentGid int64

const (
	CXArgumentGidTypeNumber      uint8         = 0x09
	CXArgumentGidGenerationFirst uint32        = 1
	CXArgumentGidGenerationLast  uint32        = 0x00FFFFFF
	CXArgumentGidNil             CXArgumentGid = 0
)

func CXArgumentGidMake(generation uint32, index uint32) CXArgumentGid {
	return CXArgumentGid(uint64(CXArgumentGidTypeNumber)<<56 | uint64(generation&CXArgumentGidGenerationLast)<<32 | uint64(index))
}

func CXArgumentGidReadTypeNumber(gid CXArgumentGid) uint8 {
	return uint8(uint64(gid) >> 56)
}

func CXArgumentGidReadGeneration(gid CXArgumentGid) uint32 {
	return uint32(uint64(gid)>>32) & CXArgumentGidGenerationLast
}

func CXArgumentGidReadIndex(gid CXArgumentGid) uint32 {
	return uint32(uint64(gid))
}
```

`cx-argument_mng.go` is

```go
package ast

// CXArgumentMng is the list of all CXArgument objects. The index in a gid is
// the position in both lists. An object never moves in memory.
type CXArgumentMng struct {
	CXArgumentMngObjects     []*CXArgument   // nil in a free place
	CXArgumentMngGids        []CXArgumentGid // of the object, or of the next object in a free place
	CXArgumentMngFreeIndexes []uint32
}

func (mng *CXArgumentMng) CXArgumentCreate() CXArgumentGid {
	if count := len(mng.CXArgumentMngFreeIndexes); count > 0 {
		index := mng.CXArgumentMngFreeIndexes[count-1]
		mng.CXArgumentMngFreeIndexes = mng.CXArgumentMngFreeIndexes[:count-1]
		mng.CXArgumentMngObjects[index] = &CXArgument{}
		return mng.CXArgumentMngGids[index]
	}
	gid := CXArgumentGidMake(CXArgumentGidGenerationFirst, uint32(len(mng.CXArgumentMngObjects)))
	mng.CXArgumentMngObjects = append(mng.CXArgumentMngObjects, &CXArgument{})
	mng.CXArgumentMngGids = append(mng.CXArgumentMngGids, gid)
	return gid
}

// CXArgumentFind returns nil when gid names no object.
func (mng *CXArgumentMng) CXArgumentFind(gid CXArgumentGid) *CXArgument {
	index := CXArgumentGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CXArgumentMngGids)) || mng.CXArgumentMngGids[index] != gid {
		return nil
	}
	return mng.CXArgumentMngObjects[index]
}

// CXArgumentRemove returns false when gid names no object.
func (mng *CXArgumentMng) CXArgumentRemove(gid CXArgumentGid) bool {
	if mng.CXArgumentFind(gid) == nil {
		return false
	}
	index, generation := CXArgumentGidReadIndex(gid), CXArgumentGidReadGeneration(gid)+1
	mng.CXArgumentMngObjects[index] = nil
	mng.CXArgumentMngGids[index] = CXArgumentGidMake(generation, index)
	if generation < CXArgumentGidGenerationLast {
		mng.CXArgumentMngFreeIndexes = append(mng.CXArgumentMngFreeIndexes, index)
	}
	return true
}
```

## Rules of a gid and a manager

1. A `_gid.go` and a `_mng.go` file have no import.
2. Each object has one type number, and no two objects have the same one. The
   numbers are in [GidVariants.md](GidVariants.md).
3. An object never moves in memory. A pointer from Find stays good until the object
   is removed.
4. A removed gid never names another object. Remove raises the generation of the
   place. A place whose generation reaches `<Obj>GidGenerationLast` is never used
   again.
5. The index in a gid is the position in both lists. The next Create takes the place
   that was removed last. Without a free place it takes the next new one.
6. Find gives nil and Remove gives false for a gid that names no object. That holds
   for gid 0, a negative gid, a gid of another object type, a gid from before a
   Remove and an index that no object had.
7. The zero value of a manager is empty and ready.

`make check-object-model` fails when a `_gid.go` or `_mng.go` file has an import, when
two objects have the same type number and when a number differs from the table in
GidVariants.md.

## Managers with a limit

The managers of a run and of the cx-agent server have a limit, so that a CX program
cannot take memory without end. They are the only variant of the manager. Their gid
files are the same as above, and so are Find and Remove, except that no list of
free indexes is needed.

* The two lists have their full length from the start. They are arrays when the limit
  is a constant, `HashStateMngObjectCountMaximum` for example, and slices when the
  Go program that makes the manager gives the limit.
* Create takes the lowest free place, and gives gid 0 when every place is taken. A CX
  program sees the place as the `i32` handle of `cipher.Blake3HashStateCreate`, so the
  order is part of the language.
* A place that was never used has gid 0. The first Create writes its gid.
* The lists never move, so programs that run in their own `CxAbiHostState` can call
  Find while the server creates another one.

| Object | Limit | Package |
| --- | --- | --- |
| `HashState` | 64 | `t0-cx-runtime-cipher-hash-states-in-use` |
| `CommandRun` | 16 | `t2-cx-built-in-package-os-file-and-osproc-opcodes` |
| `CxAbiHostState` | from the Go program | `t0-cx-runtime-abi-between-program-and-host` |
| `CxAbiHostConnection` | one for each agent key | `t2-cx-operating-system-access-abi-server-for-several-agents` |

## Object types

These are the managed object types of the compiler IR. Their type numbers are in
[GidVariants.md](GidVariants.md).

| Object | Held today | Index type today |
| --- | --- | --- |
| `CXProgram` | none, one per compile | `*CXProgram` |
| `CXPackage` | `CXProgram.CXPackages` | `CXPackageIndex` |
| `CXFunction` | `CxIrState.CXFunctionMng` since #351 | `CXFunctionGid` since #352 |
| `CXNativeFunction` | none, made by `ast.NativeFunctionOf` from `constants.OpcodeSignatureTable` and `constants.LibraryFunctionSignatureTable` | opcode number or library function key |
| `CXStruct` | `CXProgram.CXStructs`, and heap `*CXStruct` parameter lists | `CXStructIndex` |
| `CXExpression` | none, held by value in `CXFunction.Expressions` and `CXProgram.SysInitExpressions` | none |
| `CXAtomicOperator` | `CXProgram.CXAtomicOps` | `int` |
| `CXLine` | `CxIrState.CXLineMng` since #311 | `int`, the slot index |
| `CXArgument` | `CxIrState.CXArgumentMng` since #326 | `CXArgumentIndex`, the slot index |
| `CXArgumentDebug` | `CxIrState.CXArgumentDebugMng` since #306 | `CXArgumentDebugGid` |
| `CXTypeSignature` | `CxIrState.CXTypeSignatureMng` since #331 | `CXTypeSignatureIndex`, the slot index |
| `CXTypeSignatureArray` | `CxIrState.CXTypeSignatureArrayMng` since #316 | `int`, the slot index |
| `CXTypeSignatureStruct` | `CxIrState.CXTypeSignatureStructMng` since #321 | `int`, the slot index |
| `CXCall` | `CxIrRun.CxIrRunCallStack` | `types.Pointer` (`CxIrRunCallStackTop`) |
| `String` | `CxIrState.StringPool`, see [String pool](#string-pool) | `StringGid` |
| `SourceFile` | `CxIrState.SourceFileMng`, see [Source files](#source-files) | `SourceFileGid` |

Not managed, with the reason.

* `CXValue` is the VM's view of one operand during one call, rebuilt for
  every expression in a reused scratch slice. It is not part of the IR. Its
  pointer fields `TypeSignature` and `Expr` become Gids in the Gid phase of
  the objects they point at.
* `DereferenceStruct` (`t1-cx-compiler-program-syntax-tree/memory-offset-dereference.go`) lives on the stack of
  `FinalOffsetGet` only.
* The serializer (`t1-cx-compiler-program-syntax-tree/serialize-program.go`) writes the managers and arenas as
  bytes and reads them back slot for slot, so it holds no objects.
* `CXArgumentSlice`, `CXArgumentStruct` and `CXArgumentPointer` were
  unused and were removed with the Def files.

## Files

Each object type `<Obj>` has up to five files in the package that defines
it. `<obj>` is the words of the type name in lower case joined by hyphens, so
`CXTypeSignatureArray` is `cx-type-signature-array`.

| File | Holds | Required |
| --- | --- | --- |
| `<obj>_def.go` | The struct `<Obj>` and nothing else | yes |
| `<obj>_mng.go` | The manager `<Obj>Mng` with Create, Find and Remove, no import | yes |
| `<obj>_gid.go` | The index type `<Obj>Gid`, its constants and its four functions, no import | yes |
| `<obj>_fon.go` | Function-on, helpers that write to one object | no, may be empty |
| `<obj>_fof.go` | Function-of, helpers that only read one object | no, may be empty |

For example `cx-function_def.go`, `cx-function_mng.go`, `cx-function_gid.go`,
`cx-function_fon.go` and `cx-function_fof.go`.

None of the suffixes is a `GOOS` or `GOARCH` name, so Go never treats them
as build constraints. A file that needs a build constraint adds a
`//go:build` line, as `cx-argument-constant-pointer_ptr32.go` does. Code that works on
several object types, the compiler passes and the VM, stays in ordinary
files without these suffixes.

## Def, the object

`<obj>_def.go` holds the struct of the object. The struct keeps its plain
name, `CXArgument` and not `CXArgumentDef`, because a kind suffix on a type
is banned by the naming rules (#212, section 1.5). The file name says it is
the definition.

* A Def holds data only. Its methods live in the Fon and Fof files.
* A Def field that names another managed object is that object's `<Obj>Gid`,
  never a pointer and never a bare `int` index.
* A Def has no `Index` field of its own. The manager knows where an object
  is, and a Gid names it.
* A Def is never created outside its manager, see [Rules](#rules).

## Gid, the generational index

A Gid names one object of one type. It is an `int64`.

```
 63         56 55                  32 31                                  0
+-------------+----------------------+-------------------------------------+
| type number |      generation      |                index                |
|   8 bits    |       24 bits        |               32 bits               |
+-------------+----------------------+-------------------------------------+
```

* The index is the position of the object in the lists of its manager.
* The generation starts at 1 and goes up by one each time an object of that place is
  removed.
* The type number is from `0x01` to `0x7F`, so a gid of an object is never negative.
* Gid 0 names no object. It has generation 0, which no object has.

Each object type has its own Go type, so the compiler rejects a `CXFunctionGid`
where a `CXArgumentGid` is wanted.

The four functions of a gid file are `<Obj>GidMake`, `<Obj>GidReadTypeNumber`,
`<Obj>GidReadGeneration` and `<Obj>GidReadIndex`. Code that knows the object of a gid
uses them and no shift of its own.

## Mng, the manager

The manager is the only place that makes and removes objects of its type. It is a
list and holds nothing else.

* Create gives the gid of a new object with the zero value. The caller finds the
  object and fills it. No function takes field values.
* Find gives the object of a gid.
* Remove drops the object, and Go frees its memory.

Code that needs more than the three functions reads the two lists, for example the
serializer or a walk over all functions. It is in another file, such as
`t1-cx-compiler-program-syntax-tree/cx-ir-state.go`, and not in the manager file.

### A gid that names no object

A CX program must not end cx through a nil pointer. The compiler and the old loop call
`CxIrState.CxIrStateCXFunctionFindOrRunEnd` and its siblings, which end the run with
an error that names the type, the gid and the reason, see [Errors](#errors). Code
that just made the object calls Find of the manager. A function of a library that gets
a gid or a handle from a CX program checks the nil itself and reports the runtime
error of its library.

### The managers are not generated

The files are short, so each one is written by hand from the example. A change of
the standard changes the example here first and then every file.

## Fon and Fof, helper functions

`<obj>_fon.go` (function-on) holds helpers that write to one object, such as
`TypeSet` on a `CXArgument`. `<obj>_fof.go` (function-of) holds helpers that
only read one object, such as `PointerTyped` or a size computed from the
object's own fields.

* A function in a Fon or Fof file takes the object as a pointer from Find, or a value,
  plus plain values. It may be a method on the Def.
* It does not use any manager or `CxIrState`. It never calls Create, Find or
  Remove, of its own type or any other. In Go terms it names no `*Mng` type
  and no `CxIrState`, which is what "cannot import the manager" means inside
  one package. `make check-object-model` checks it on every `_fon.go` and
  `_fof.go`, and also that every `_def.go` holds one type and no function.
* A function in a Fof file does not write to the object or anything it reaches.
* Both files may be empty, or absent.

A function that needs a second object, or a manager, takes
`state *CxIrState` and lives in an ordinary file. Most of the compiler is
such code.

## CxIrState, the single owner

`CxIrState` (`t1-cx-compiler-program-syntax-tree/cx-ir-state.go`) holds one manager of each type and is
the only owner of every IR object.

```go
type CxIrState struct {
	CXProgramMng             CXProgramMng
	CXPackageMng             CXPackageMng
	CXFunctionMng            CXFunctionMng
	CXNativeFunctionMng      CXNativeFunctionMng
	CXStructMng              CXStructMng
	CXExpressionMng          CXExpressionMng
	CXAtomicOperatorMng      CXAtomicOperatorMng
	CXLineMng                CXLineMng
	CXArgumentMng            CXArgumentMng
	CXArgumentDebugMng       CXArgumentDebugMng
	CXTypeSignatureMng       CXTypeSignatureMng
	CXTypeSignatureArrayMng CXTypeSignatureArrayMng
	CXTypeSignatureStructMng CXTypeSignatureStructMng
	CXCallMng                CXCallMng
}

func (state *CxIrState) CxIrStateInit()
func (state *CxIrState) CxIrStateTeardown1()
func (state *CxIrState) CxIrStateTeardown2()
func (state *CxIrState) CxIrStateMngLens() []CxIrStateMngLen

type CxIrStateMngLen struct {
	ObjectTypeName valuetypes.CXTypeName
	LiveCount      int
}
```

* A manager is a value field of `CxIrState`, never a pointer, and no manager of
  the IR exists outside a `CxIrState`. The tests of a manager are the one exception.
* One `CxIrState` holds one program. A process that compiles several programs, such as
  the REPL or a test, makes one `CxIrState` for each.
* `*CxIrState` is passed down as a parameter, the way `prgrm *CXProgram` is
  passed today. A value that lives for one call, such as the lexer of one
  parse, may hold it for that call.
* The program's runtime data, `Memory`, the segments and the call stack,
  stays in `CXProgram`. Its arena slices become the managers.
* The opcode and library function tables are constant data in t1-cx-compiler-opcode-table
  (decisions D21 and D96). `ast.OpcodeDispatch` and `ast.LibraryDispatches`,
  which say which switches a binary links, are
  package state today. Moving them into
  `CxIrState` is part of the `CXNativeFunction` allocation phase.

### Until the program is managed

The compiler passes `prgrm *CXProgram` to almost every function today,
and stage 4 does not change that. Each program points at its state
through `CXProgram.CxIrState`, which `CxAstWithoutPackagesMakeFof`, `Deserialize`
and the test helpers that build a program set to a new, initialized
`CxIrState`. A site reaches its manager as `prgrm.CxIrState.<Obj>Mng`,
so stage 4 changes no signature except to give a constructor a program,
and two programs in one process never share a manager.

The field points at the state, not at a managed object, so rule 3 does not
apply to it. It goes in phase 5 of `CXProgram`, when `state *CxIrState`
replaces `prgrm *CXProgram` as the parameter and the program becomes the
one object in `state.CXProgramMng`. A builder that had no program in scope
takes one, so `ArgumentMake`, `FieldMake` and `GlobalMake` take `prgrm`
first. They allocate in `CXArgumentMng` and return the Gid and the pointer
from the one Find after the Create, like `CXArgumentAllocateFon`,
`CXTypeSignatureAllocateFon` and `CXTypeSignatureOfCXArgAlloc`. A builder that
ends up named by nothing is released. `Param` and `StructParameterMake` use
the heap builder `nativeArgument`, because the natives they make are shared
by every program until the `CXNativeFunction` allocation phase.

### The split of CXProgram

`CXProgram` holds the program and its run. It becomes two structs, so that
one compiled program serves several runs at the same time, each with its own
memory.

| Struct | Holds |
|---|---|
| `CxAst` | the parsed program and the options stored with it. It does not change after the compile. |
| `CxIrRun` | one run of a `CxAst`, with its memory, stack, heap, call stack and host. Its field `CxIrRunAst` is the program. |
| `CxCompileState` | what one compile knows besides the program it builds, such as the line it is at. It ends with the compile. |

The steps are pull requests of their own.

1. **Done.** The package variables of the compiler are fields of
   `astbuild.CxCompileState`. The functions of the compiler take it as their
   first parameter, and the actions of the grammars reach it through the lexer.
2. **Done.** The fields of a run are in the struct `CxIrRun`, which `CXProgram`
   holds as its field `ProgramRun`.
3. **Done.** The program keeps the first bytes of its data segment, and each run gets
   memory of its own. `ast.CXProgramRunMakeFon` makes a run. It is a `CXProgram`
   that shares the parsed parts, until step 4. No run changes those parts.
4. The opcode handlers take `*CxIrRun` and reach the program through it.
5. `CXProgram` is `CxAst`, `CxIrRun` gets a package of its own, and the
   names of `t1-cx-compiler-program-syntax-tree` follow.

### String pool

`StringPool` (`t1-cx-compiler-program-names-stored-once`, #413) interns the names of the IR.
It is the first field of `CxIrState` and is not a manager of the standard
form, because a string is never removed. `StringGid` has its own gid file
with type number `0x0F`, and every slot keeps `StringGidGenerationFirst`.
`StringGidNil` is the empty string.

The pool keeps one byte arena and an offset and a length per slot. No Go
string is stored. `StringPoolIntern(bytes)` returns the existing Gid for
equal bytes, through a map keyed by views of the arena that
`StringPoolFreeze` sets to nil. Intern asserts on a frozen pool.
`StringPoolBytes(gid)` returns a view into the arena, and
`StringPoolText(gid)` the same view as a string, so neither allocates.
Equal names have equal Gids, so comparing two names compares two
integers.

`cx`, the REPL's eval and the test harness freeze the pool when
compilation ends, before the program runs. The interactive REPL keeps
compiling between statements, so it does not freeze. `CxIrStateInit`
interns `main` and `*init`, so the compiler compares with them
after the freeze too.

Every name field of the IR is a `StringGid`: the names of packages,
functions, structs, arguments, type signatures, labels and local
variables, the line text, and the names of imports, imports into scope
and global statements. The maps of packages, imports, functions, structs
and methods are keyed by name Gids. The compiler finds a built-in opcode,
library function or constant by the name Gids of its parts with
`CXProgramNativeFind`, which compares the bytes once against the sorted
names of `ast.NativeNames` or the constant table of the compile and caches the result
by Gids. No map of the IR is keyed by text. The lexer's keyword tables and
the pool's own index, which `StringPoolFreeze` drops, read text.

### Source files

`SourceFileMng` (`t1-cx-compiler-program-syntax-tree`, #413) holds the path of every source file once,
as a `StringGid`. Like the string pool it has its own form, because a
file is never removed. `SourceFileGid` has its own gid file with type number
`0x10`, every slot keeps `SourceFileGidGenerationFirst`, and `SourceFileGidNil`
is no file. `SourceFileIntern(path)` returns the existing Gid for an equal path
Gid. A program has few files, so it scans the slots instead of keeping a
map.

`CXLine.FileName`, `CXArgumentDebug.FileName` and `CXFunction.FileName`
are `SourceFileGid`, and `CXLine.LineSourceTextGid` is a `StringGid`. The parsers
register a file once when they start it. Diagnostics, lowering, the
serializer and the REPL take the path as text through
`CXProgramSourceFileText`, and `StackPrint` appends its bytes from
`CXProgramSourceFileBytes`. The serialized format writes the string pool and
`SourceFileMng` as they are.

## Rules

1. **Every object is held by its manager.** Nothing else owns an object of a
   managed type, by pointer or by value.
2. **No New.** There is no `New<Obj>` or `Make<Obj>` constructor, no `&<Obj>{}`
   or `new(<Obj>)`, and no copy of a Def into a new variable that outlives
   the call. Every object comes from `<Obj>Create` and goes back through
   `<Obj>Remove`.
3. **No pointers at rest.** A pointer to a managed object is never stored in
   a struct field, a package variable, a map, a slice or a closure that
   outlives the call. It is stored as a Gid. A pointer from Find is borrowed.
   It may live in a local variable or a parameter until the end of the call,
   and never across a Remove of that Gid.
4. **One owner.** Each object has exactly one owner, the object or the state
   whose teardown releases it. Any other holder keeps a borrowed Gid and does
   not release it. The owners are listed in [Teardown](#teardown).
5. **One state.** Every manager lives in the one `CxIrState`.
6. **No interfaces.** Managers, Gids and helpers are concrete types, by the
   repository rule. There is no `Manager` interface and no generic manager
   type.
7. **No IR objects as temporaries.** A value that lives only within one call
   frame, is never stored and is never named by a Gid needs no manager. It
   is not part of `CxIrState` and never becomes IR. Building a whole IR
   object, such as a `CXArgument`, only to read or pass a few of its fields
   is a misuse. The code passes those fields as plain typed values, or does
   the work once at compile time and keeps the result in the IR. A pointer
   that may name no object is nil, never a pointer to an empty placeholder.

## Teardown

Teardown is the removal of every object, and it has two steps.

1. **Teardown1** (`CxIrStateTeardown1`) removes the program and, through it,
   every object it owns, by walking the owner relations below. Afterwards
   no manager may hold an object. Until #300 Teardown1 removes only the
   program, because the owner fields are not Gids yet.
2. **Teardown2** (`CxIrStateTeardown2`) checks that no manager holds an object and
   drops the lists.

Completion, the normal end of `cx` after a compile or a run, runs Teardown1
then Teardown2. A class B assert or a compile error that exits the process
does not tear down.

**Clean shutdown criterion.** After Teardown1, on every path that reaches
it, no manager holds an object. An object that is left belongs to nobody, a
leak, and that is a class B failure. The test helper
`CxIrStateMngLens` returns the object type and the object count of each manager,
and the teardown test asserts that all counts are 0 after compiling, and after running,
every program the compile benchmark uses and every test program that runs in
process. See [#300](https://github.com/skycoin/skycoin-cx/issues/300).

Owners, as intended. The teardown issue checks each one against the code
before Teardown1 is written.

| Object | Owned by |
| --- | --- |
| `CXProgram` | `CxIrState` |
| `CXPackage` | `CXProgram` |
| `CXFunction`, user | the `CXPackage` it is declared in |
| `CXFunction`, native copy | the `CXAtomicOperator` whose `Operator` it is |
| `CXNativeFunction` | `CxIrState` |
| `CXStruct`, declared | the `CXPackage` it is declared in |
| `CXStruct`, parameter list or globals | the `CXFunction`, `CXAtomicOperator` or `CXPackage` whose `Inputs`, `Outputs` or `Globals` it is |
| `CXExpression` | the `CXFunction` whose body it is in, or `CXProgram` for `SysInitExpressions` |
| `CXAtomicOperator`, `CXLine` | the `CXExpression` that names it |
| `CXTypeSignature` | the `CXStruct` whose `Fields` it is in |
| `CXTypeSignatureArray`, `CXTypeSignatureStruct` | the `CXTypeSignature` whose `Meta` names it |
| `CXArgument` | the `CXTypeSignature` whose `Meta` names it (`TYPE_CXARGUMENT_DEPRECATE`), or the `CXArgument` whose `Fields`, `Indexes`, `Inputs` or `Outputs` hold it |
| `CXArgumentDebug` | the `CXArgument` it was made for. A `CXTypeSignature` that names it borrows it, and owns it once that argument, a builder nothing else named, is released |
| `CXCall` | `CXProgram`, a fixed stack of `constants.CALLSTACK_SIZE` slots |

## Fixed size

A Def should be fixed size. A fixed size Def has nothing behind it, can be
copied, compared and serialized as bytes, and frees nothing but itself.

A Def field breaks this when it is a slice, a map, a string, a pointer, an
interface or a function value. The current violations are listed per Def in
[#301](https://github.com/skycoin/skycoin-cx/issues/301). They are
recorded and not fixed until the object model is in place. Pointers become
Gids in the Gid phase, which already makes them fixed size. Slices, maps and
strings stay until a later normalization, for example a list becomes a first
Gid and a count in a manager, and a string becomes an index into a string
table.

## Naming

Names follow the verbose, prefixed style of
[#212](https://github.com/skycoin/skycoin-cx/issues/212) and
[ErrorHandling.md](ErrorHandling.md#naming).

* Types are `<Obj>`, `<Obj>Mng` and `<Obj>Gid`.
* Manager fields are `<Obj>Mng<Field>`, so they sort together.
* Manager methods are `<Obj>Create`, `<Obj>Find` and `<Obj>Remove`.
* Gid functions are `<Obj>GidMake` and `<Obj>GidRead<Part>`. Gid constants are
  `<Obj>GidTypeNumber`, `<Obj>GidGenerationFirst`, `<Obj>GidGenerationLast` and
  `<Obj>GidNil`.
* `CxIrState` methods are `CxIrState<Verb>`.
* The functions of a Fon or Fof file start with the object they work on. A method keeps
  its current name until the naming pass of #212 renames it.

## Errors

Every object model failure is a programming error, class B in
[ErrorHandling.md](ErrorHandling.md), and ends the run through
`t0-cx-runtime-invariant-asserts`. A manager has no import, so it returns nil or false, and
`cxIrStateGidReport` in `t1-cx-compiler-program-syntax-tree/cx-ir-state-gid-report.go` reports it.

| Failure | Report |
| --- | --- |
| Gid is nil or negative, has another type number, or an index that no object had | `FindOrRunEnd` and `RemoveOrRunEnd` |
| Gid is from before a Remove, a stale Gid | `FindOrRunEnd` and `RemoveOrRunEnd` |
| Second Remove of an object | `RemoveOrRunEnd` |
| A manager holds an object at teardown | `CxIrStateTeardown2` and the teardown test |

No object model function returns an error value.

## Compile benchmark

`BenchmarkCompile` in `t3-cx-terminal-program-cx-command-line/compile-benchmark_test.go` compiles seven programs
from `tests/` with no run. It registers the opcodes once, as `cx` does.
Each iteration makes a fresh program with `registry.CxAstWithoutPackagesMakeFof` and
`cxinit.PackagesRegister` outside the timer, then times
`cxparsing.SourceStringsParse` (passes one and two) and
`cxparsing.SysInitFunctionAdd`. It reports ns/op,
B/op, allocs/op and `irobjects/op`, the number of objects in the arenas after
the compile.

```
go test -run '^$' -bench BenchmarkCompile -count=10 ./t3-cx-terminal-program-cx-command-line
```

Every phase PR runs it, compares with the baseline using `benchstat`, and
puts the comparison in the PR.

### Baseline

Measured on 2026-11-20 at `fb7a1243` (main before this standard), Go
1.27.3 linux/amd64, an Intel Core i7-3770S at 3.10 GHz with 8 threads, on
Linux 7.2. `-count=10`, times in milliseconds per compile.

| Program | Median ms | Min ms | Max ms | Spread | B/op | allocs/op | IR objects |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `hello-world.cx` | 0.345 | 0.298 | 0.373 | 21.5% | 134482 | 950 | 37 |
| `bubble-sort.cx` | 1.874 | 1.593 | 2.044 | 24.1% | 1109558 | 7731 | 732 |
| `fibonacci-recursive.cx` | 0.633 | 0.577 | 0.681 | 16.4% | 366694 | 2642 | 197 |
| `test-array.cx` | 3.859 | 3.523 | 4.083 | 14.5% | 1958511 | 16771 | 1692 |
| `test-slices.cx` | 15.225 | 12.097 | 16.284 | 27.5% | 9098722 | 58061 | 8546 |
| `test-gc.cx` | 15.464 | 13.632 | 16.841 | 20.8% | 10660948 | 64667 | 8291 |
| `testing-pointers-to-arrays-of-structs.cx` | 1.508 | 1.408 | 1.536 | 8.5% | 639370 | 4917 | 326 |

Spread is (max - min) / median. The machine was shared with other work
(load average 2.5 to 5.8 during the run), so times vary by up to 28%
between runs. IR objects were the same in all ten runs, and B/op and
allocs/op stayed within 1% and 3 allocations, so those are the steadier
signal. The table shows the last run's B/op and allocs/op. A phase PR
compares all three with `benchstat`, on an idle machine where it can.

### After the list managers

Measured on 2026-12-30, before and after each manager became the short list of this
document, on the same processor with Go 1.27.5. Each side has 4 builds with a
different layout of the code and 15 runs per build, in turn. Another load ran on the
machine. The times are medians.

| Program | Before ms | After ms | Before B/op | After B/op |
| --- | --- | --- | --- | --- |
| `hello-world.cx` | 0.41 | 0.27 | 103,491 | 91,751 |
| `fibonacci-recursive.cx` | 0.85 | 0.81 | 241,317 | 257,301 |
| `testing-pointers-to-arrays-of-structs.cx` | 1.33 | 1.30 | 318,716 | 374,391 |
| `bubble-sort.cx` | 2.05 | 2.18 | 528,659 | 654,533 |
| `test-array.cx` | 4.07 | 4.12 | 919,932 | 1,207,151 |
| `test-gc.cx` | 16.4 | 18.4 | 4,189,808 | 5,745,767 |
| `test-slices.cx` | 16.1 | 18.5 | 4,311,017 | 5,952,574 |

The two large programs are 12 and 15 percent slower, as each object is an allocation of its
own. The timer leaves out the fresh program. The old managers allocated about 3.5 MB for it,
and the new ones start empty. With the fresh program in the time, `hello-world.cx` went from
1.02 to 0.31 ms, `test-array.cx` from 4.63 to 3.87 ms and `test-slices.cx` from 17.8 to
19.4 ms, with fewer bytes for all seven programs. That was 3 builds of each side with 9 runs
per build.

## Migration

The phases run in this order, and every PR keeps `make check` green. The
detailed plan, its stages with entry and exit criteria, and the issue of each
object and phase are in
[#299](https://github.com/skycoin/skycoin-cx/issues/299).

1. **Def.** Each struct moves into its `<obj>_def.go`. No behavior change.
2. **Mng and Gid.** Each `<obj>_gid.go` and `<obj>_mng.go` with tests, and
   `CxIrState`. Nothing uses them yet.
3. **Comment.** Every site that breaks the standard gets a two line
   `// OBJMODEL:` comment naming its target call and its issue. Comments
   only. This phase is done first, right after the standard, so every
   later PR starts from marked sites.
4. **Allocation.** Each `New`, `Make`, `&<Obj>{}`, `Add*InArray` and
   `Remove*` site calls the manager. The arenas become the managers' arrays.
5. **Gid.** Each index type and each pointer at rest becomes a Gid.
6. **Teardown.** Teardown1, Teardown2 and the Len 0 test.

In phase 4 a field that names an object by an `int` index keeps the index,
which is the Gid's index bits, `int(CXLineGidReadIndex(gid))`. The
old getter, such as `CXLineReadFof`, reads the Gid of the slot from the
manager, so its callers wait for phase 5. A site that
fills an object may take the Find pointer right after its Create and keep it
in the same call.

The objects go through phases 4 and 5 in this order, contained objects
first, so an object's allocation moves before the objects whose
constructors create it.

| Step | Objects |
| --- | --- |
| 1 | `CXArgumentDebug`, `CXLine`, `CXTypeSignatureArray`, `CXTypeSignatureStruct` |
| 2 | `CXArgument`, `CXTypeSignature` |
| 3 | `CXStruct` |
| 4 | `CXAtomicOperator`, `CXExpression` |
| 5 | `CXFunction`, `CXNativeFunction` |
| 6 | `CXPackage`, `CXCall`, `CXProgram` |

`CXArgumentDebug` takes phases 4 and 5 in one step. Every allocation stores
the object in `ArgDetails`, a pointer field that a `CXArgument` and its
`CXTypeSignature` share and write through, so it cannot move into the manager
before that field is a `CXArgumentDebugGid` (#306, #307). A native parameter
made by `Param` or `StructParameterMake` belongs to no program, so its
`ArgDetails` is `CXArgumentDebugGidNil`, and `CXArgumentDebugFileLine`
reads it as an empty file name and line -1, as before.

Phases 1 and 2 add files and touch no existing site, 14 Def moves and 28
Mng and Gid files. Phase 3 comments
every site in the table, in one PR. Phase 6 adds the teardown functions and their test.

## Inventory

[objectmodel-sites.csv](objectmodel-sites.csv) has one row for every site
that breaks the standard today, plus one row for
`DereferenceStruct.arg`, which lives on the stack and needs no change. Its
columns are

* `site`, a stable id such as `S0123`, which the `// OBJMODEL:` comment at
  the site repeats,
* `object`, the managed type the site is about,
* `category`, the kind of site, below,
* `file` and `line`, where the site is. A site in a generated parser points
  at its `.y` grammar,
* `function`, the enclosing function, type or `package var`,
* `current_form`, the code at the site,
* `target`, the manager call or Gid type that replaces it,
* `phase`, 4 for allocation and release or 5 for Gid,
* `issue`, the issue of that object and phase,
* `depends_on`, the phase that must be done first.

`make check-object-model` fails when a row names a site that no comment
names, when a comment names a site that has no row, or when the file of a
row does not hold the comment. A site fixed by a PR loses its row and its
comment in that PR. The line numbers are not checked.

| Category | Meaning |
| --- | --- |
| `ctor-def` | a constructor, `Make*`, `CallMake`, `Param`, `Slice`, `nativeArgCopy`, `Deserialize`, `deserializeArgument`, `deserializeExpression` or the test generator `SampleProgramGenerate` |
| `ctor-call` | a call to one of those constructors |
| `arena-add` | a call that inserts into an arena, `Add*InArray`, `AddCXLine`, `CXAtomicOpAdd`, `PackageAdd` and the `astapi` wrappers |
| `arena-append` | an `append` to an arena slice inside those functions |
| `alloc-literal-heap` | `&<Obj>{...}` |
| `alloc-literal-value` | `<Obj>{...}` that becomes an object |
| `alloc-copy` | `*ptr` copied into a new object |
| `alloc-var` | a local `var x <Obj>` that becomes an object |
| `make-slice` | `make([]<Obj>...)`, `make([]*<Obj>...)` or a slice literal of objects |
| `release-call` | a `Remove*` call |
| `drop` | an object dropped for Go's garbage collector, a list field truncated or spliced, a `delete` from a name map, or a program replaced |
| `get-call` | an arena getter, `Get*FromArray`, `CXArgGet`, `CXAtomicOpGet`, `CXLineReadFof` |
| `get-addr-arena` | `&prgrm.<arena>[i]` |
| `ptr-field` | a struct field that holds a pointer to an object |
| `ptr-global` | a package variable that holds a pointer to an object |
| `value-field` | a struct field that holds a list of objects by value |

The list was made with a `go/ast` and `go/types` walk of every package,
generated parser sites mapped to their grammar through the `//line`
directives. The call counts agree with the codebase-memory call graph, for
example 30 `ArgumentMake` callers, 34 `CXTypeSignatureInArrayAdd` callers,
19 `CXArgInArrayAdd` callers and 90 `CXArgFromArrayGet` callers. GC here
means Go's garbage collector. `t1-cx-compiler-program-syntax-tree/garbage_collector.go` collects the CX
heap in `CXProgram.Memory`, which holds no IR objects.
