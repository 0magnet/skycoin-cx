# Gid variants

Every handle in CX is an `int64`. Bits 0 to 31 are the index, bits 32 to 55 the
generation and bits 56 to 63 the type number. Type number `0x00` is never used, so gid 0
names nothing, and bit 63 stays 0, so every gid of an object is positive.

Each object has its own gid file, `<object>_gid.go`, in the package of the object. It is
the file of the example in [ObjectModel.md](ObjectModel.md#the-two-files), written out in
full with the name and the number of the object. There is no shared package and no
generator. The rules are

1. A gid file has no import.
2. Each object has one type number, the one in the table below. No two objects have the
   same one.
3. A number is fixed forever. An object that goes away keeps its number.
4. A gid that was removed never names another object.

`make check-object-model` reads the table and every gid file, and fails when they differ.

* [Type numbers](#type-numbers)
* [Variants](#variants)
* [Ranges](#ranges)
* [Adding an object](#adding-an-object)

## Type numbers

| Number | Object | Variant | Package | Names |
| --- | --- | --- | --- | --- |
| `0x01` | `CXProgram` | object | `t1-cx-compiler-program-syntax-tree` | program |
| `0x02` | `CXPackage` | object | `t1-cx-compiler-program-syntax-tree` | package |
| `0x03` | `CXFunction` | object | `t1-cx-compiler-program-syntax-tree` | function |
| `0x04` | `CXNativeFunction` | object | `t1-cx-compiler-program-syntax-tree` | function of the runtime |
| `0x05` | `CXStruct` | object | `t1-cx-compiler-program-syntax-tree` | struct type |
| `0x06` | `CXExpression` | object | `t1-cx-compiler-program-syntax-tree` | expression |
| `0x07` | `CXAtomicOperator` | object | `t1-cx-compiler-program-syntax-tree` | operator with its inputs and outputs |
| `0x08` | `CXLine` | object | `t1-cx-compiler-program-syntax-tree` | source line of an expression |
| `0x09` | `CXArgument` | object | `t1-cx-compiler-program-syntax-tree` | argument |
| `0x0A` | `CXArgumentDebug` | object | `t1-cx-compiler-program-syntax-tree` | source place of an argument |
| `0x0B` | `CXTypeSignature` | object | `t1-cx-compiler-program-syntax-tree` | type of a variable |
| `0x0C` | `CXTypeSignatureArray` | object | `t1-cx-compiler-program-syntax-tree` | array or slice type |
| `0x0D` | `CXTypeSignatureStruct` | object | `t1-cx-compiler-program-syntax-tree` | struct type of a variable |
| `0x0E` | `CXCall` | object | `t1-cx-compiler-program-syntax-tree` | call on the call stack |
| `0x0F` | `String` | interned | `t1-cx-compiler-program-names-stored-once` | name in the string pool |
| `0x10` | `SourceFile` | interned | `t1-cx-compiler-program-syntax-tree` | path of a source file |
| `0x11` | `ReflectTypeName` | interned | `t1-cx-compiler-type-table-for-reflection` | type name, `reflect.CxTypeReadNameGid` |
| `0x12` | `CxIrImageName` | interned | `t2-cx-runtime-compiled-program` | name in the image store of sys/cxir |
| `0x20` | `CommandRun` | object with a limit | `t2-cx-built-in-package-os-file-and-osproc-opcodes` | process, `osproc.CommandStart` |
| `0x21` | `CxAbiString` | reused | `t0-cx-runtime-abi-between-program-and-host` | string, `cx-host-abi.string_create` |
| `0x22` | `CxAbiBuffer` | reused | `t0-cx-runtime-abi-between-program-and-host` | buffer, `cx-host-abi.byte-buffer_create` |
| `0x23` | `CxAbiOsFileDescriptor` | reused | `t0-cx-runtime-abi-between-program-and-host` | open file, `cx-host-abi.os-file_open-with-read-access` |
| `0x24` | `HashState` | object with a limit | `t0-cx-runtime-cipher-hash-states-in-use` | hash, `cipher.Blake3HashStateCreate` |
| `0x25` | `cxAbiLlmContext` | reused | `t3-cx-terminal-program-cx-command-line` | context, `cx-host-abi-llm-context.llm-context_create` |
| `0x26` | `cxAbiLlmDecode` | reused | `t3-cx-terminal-program-cx-command-line` | decode, `cx-host-abi-llm-asynchronous.llm-decode-queue_add-llm-context` |
| `0x27` | `CxAbiHostState` | object with a limit | `t0-cx-runtime-abi-between-program-and-host` | environment of the host in memory |
| `0x28` | `CxAbiHostConnection` | object with a limit | `t2-cx-operating-system-access-abi-server-for-several-agents` | agent that is connected to the server |
| `0x40` | `ReflectType` | type | `t1-cx-compiler-type-table-for-reflection` | type, `reflect.CxValueReadType` |
| `0x41` | `ReflectFunction` | interned | `t1-cx-compiler-type-table-for-reflection` | function, `reflect.CxStructReadMethodFunction`, `meta.CxFunctionDefinitionStart` |
| `0x42` | `MetaPackage` | interned | `t1-cx-compiler-type-table-for-reflection` | package, `meta.CxPackageDefinitionStart` |
| `0x43` | `CxIrImage` | reused | `t2-cx-runtime-compiled-program` | image, `cxir.CxIrRunReadImageGid`, `cxir.CxIrImageCreate` |
| `0x44` | `CompilerAst` | reused | `t2-cx-built-in-package-compiler-opcodes` | AST, `compiler.CxCompilerParseSourceFiles` |

The member names of sys/reflect, which are fields, methods, functions and packages, also
have number `0x0F`. They have the form of a `StringGid`, but index the member name pool of
the reflect table and not the string pool of the IR. A member name gid and a `StringGid`
with the same index name different strings. The constant is
`reflecttable.MemberNameGidTypeNumber`, and a test compares it with the string pool.

## Variants

All variants have the same bits and the same gid file. They differ in the use of the
generation.

* **Object.** A manager of [ObjectModel.md](ObjectModel.md) makes and removes the
  objects. The generation goes up by one on each Remove, and a place whose generation
  reaches `0xFFFFFF` is never used again.
* **Object with a limit.** The same, for the managers of a run and of the server, see
  [Managers with a limit](ObjectModel.md#managers-with-a-limit).
* **Interned.** The generation is always 1, since nothing is ever removed. Equal content
  has an equal gid, so a compare is one integer compare. The function and package handles
  of sys/reflect and sys/meta have this form too.
* **Reused.** A table of a library or of the host holds the rows. The generation goes up
  on each release, and after `0xFFFFFF` it starts again at 1. The image that runs is index
  0, generation 1, and a writable image is its slot in the store plus 1.
* **Type.** The gid of a type of sys/reflect (decision D153). The low 8 bits of the
  generation, bits 32 to 39 of the gid, are the `reflecttable.CxTypeKind*` of the type, so
  a program reads the kind with a shift and a mask. The upper 16 bits stay 1.
  `reflecttable.ReflectTableTypeGidMakeFof` makes one, and
  `reflecttable.ReflectTableTypeIndexReadFof` refuses a gid whose kind differs from its
  record.

Files, sockets and cxfx windows are not gids today. They are `i32` handles into fixed
tables.

## Ranges

| Range | Use |
| --- | --- |
| `0x01` to `0x1F` | compiler and IR objects, interned pools |
| `0x20` to `0x3F` | resources of the system libraries and of the host |
| `0x40` to `0x5F` | sys/reflect, sys/meta, sys/cxir and sys/compiler |
| `0x60` to `0x7F` | reserved |

`0x80` to `0xFF` are never used.

## Adding an object

1. Take the next free number of its range and add a row to the table.
2. Copy the gid file of the example into the package of the object, and write the name of
   the object and the number.
3. If objects are made and removed, copy the manager file too.
4. Run `make check-object-model`.
