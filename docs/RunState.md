# The state of a run

A run is one CX program that runs, from its first instruction to its last.
A server can have many runs in one process, some of them at the same time.
Two runs must not share anything that changes.
[ObjectModel.md](ObjectModel.md) gives the rules for the program as the
compiler sees it. This page gives the same rules for the program as it runs.

## Several runs of one program

A host that wants N runs of one program compiles it once.

1. `ast.CXProgramRunMakeFon(compiled)` gives a run with its own memory, stack,
   heap and call stack. The compiled program does not change after that.
2. The host sets the files, the writers and the step limit of the run in its
   `ProgramRun`. Nothing of the host of the compiled program is copied.
3. `programrun.ExecutorRunPlanBuild(run, executor)` prepares it. The host builds
   one plan at a time.
4. `programrun.ExecutorRunPlanRun(run, &plan, arguments)` runs it. The runs can go
   on at the same time, each on its own goroutine.
5. `ast.ProgramMemoryRelease(run)` gives the memory of a run that ended to the next one.

`TestFunctionalProgramRunsConcurrent` in `t3-cx-terminal-program-compiler-inside-go-program` does this, and
`make test-race` runs it under the race detector of Go.

## The four parts

* **One state struct.** `CxRunState` in `t1-cx-runtime-program-state-outside-memory` owns everything
  that a run makes. `CXProgram` holds it, and the old loop and the vm use the
  same one. No package variable holds state of a run.
* **One manager for each type of object.** `HashStateMng` owns every
  `HashState` of a run. Only its manager makes or releases an object.
* **An object struct.** `HashState` in `hash-state_def.go` holds data only.
* **A gid.** `HashStateGid` names one object. It holds the number of the type,
  the place of the object and how often that place was used before. A pointer to
  an object is not kept over a call. The gid is kept.

A gid that is too old, or that belongs to another type, finds nothing. Find gives
nil, and the library reports its own runtime error, because a CX program can pass
any number.

The gid file and the manager file have the form of
[ObjectModel.md](ObjectModel.md#managers-with-a-limit). A manager of a run has a
limit, so a run cannot take memory without end. Some opcodes give a program an
`i32` and not a gid. `HashStateIndexFindGid` turns that number into the gid of the
object.

## The state of a library

A package of the core cannot name a library, so `CxRunStateLibraries` has one
place for the state struct of each system library. The library makes its state
at first use. `CxRunStatePackages` is the same for a package without a library
number. `CxRunStateRelease` calls `LibraryStateRelease` of each one, which
releases its objects through its managers.

| State | Owner | Package |
| --- | --- | --- |
| hashes of the cipher library | `HashStateMng`, `HashTable` | `t0-cx-runtime-cipher-hash-states-in-use`, `t2-cx-built-in-package-cipher-opcodes` |
| environments of the host in memory | `CxAbiHostStateMng`, held by the Go program that embeds cx | `t0-cx-runtime-abi-between-program-and-host` |
| agents and runs of the server | `CxAbiHostServerState`, with `CxAbiHostConnectionMng` | `t2-cx-operating-system-access-abi-server-for-several-agents` |
| processes of `osproc.CommandStart` | `CommandRunMng` | `t2-cx-built-in-package-os-file-and-osproc-opcodes` |
| where the net library reads from | `NetSource` | `t1-cx-runtime-program-state-outside-memory` |
| types that reflect, serialize and meta read | `ReflectTableRunState` | `t1-cx-compiler-program-syntax-tree` |
| images of the cxir library | `LibraryState` | `t2-cx-built-in-package-cxir-opcodes` |
| source files, programs and errors of the compiler library | `LibraryState` | `t2-cx-built-in-package-compiler-opcodes` |
| compiled regular expressions | `CompiledMng`, `LibraryState` | `t2-cx-built-in-package-regexp-opcodes` |
| Go objects that a program holds by number | `objectReferenceTable` | `t2-cx-built-in-package-go-standard-library-bindings` |
| windows, events, fonts, pictures and callbacks | `RunState` | `t2-cx-built-in-package-graphics-and-sound-opcodes` |

The tables of the graphics library do not have the standard form yet. One text
buffer for the GL calls still belongs to the process.
The JavaScript library and the shell also have one state
for the process. No other such program runs before a program that calls one of
them ends. The compiler library and the Go compiler it calls have their state per
run, but the compiler reads the flags of cx, so its programs wait for each other too.

## What a run does

`CxRunState.CxRunStateCodeRead` says what a run does now. It is one number with one
name, not a state and a reason, so two values cannot disagree. Both loops write
the same field. Any goroutine may read it while the program runs. A host of
`SourceFilesExecuteFon` gives a `SourceFilesExecuteStateReader` in its options. The program cannot
read the state, as it would differ from run to run.

| Number | Name | The run |
| --- | --- | --- |
| 0 | `not-started` | has not run its first instruction |
| 1 | `instructions-execute` | executes instructions, the normal case |
| 2 | `host-command-execute` | stands while a function of the host works for it |
| 3 | `heap-collect` | stands while the collector works |
| 4 | `image-compile` | stands while the compiler library works |
| 5 | `host-answer-wait` | waits for the network, a process or a promise |
| 6 | `time-wait` | waits until the clock reaches a time |
| 7 | `input-wait` | waits for a line of the input |
| 8 | `screen-frame-wait` | waits until the screen shows the picture |
| 9 | `output-room-wait` | waits until its caller has taken the full output buffer |
| 10 | `output-written-wait` | waits until its output is written |
| 12 | `turn-wait` | waits for the next `RunCompiled` with a number of steps, old loop only |
| 13 | `image-end-wait` | waits for an image that it runs with `sys/cxir` |
| 14 | `library-turn-wait` | waits for another run that uses a library with one state for the process |
| 17 | `test-failure-report` | waits until its caller has printed a failed test |
| 18 | `ended-return` | has ended, `main` returned |
| 19 | `ended-exit` | has ended with `os.ProgramExitWithCode` |
| 20 | `ended-fault` | has ended with a runtime error |
| 21 | `ended-assert` | has ended with `panic`, `panicIf` or `panicIfNot` |
| 22 | `ended-stop-request` | was stopped by its host |
| 23 | `ended-limit` | reached a limit of its host, the steps of the old loop |
| 24 | `ended-replay-difference` | asked for something that its record does not hold |
| 25 | `ended-opcode-refused` | used an opcode that is not enabled or that its loop does not run |
| 26 | `decode-answer-wait` | waits for the answer of an LLM, see [CxHostAbiLlm.md](CxHostAbiLlm.md) |

A run in a state from 18 to 25 never goes on. Three states are planned and have a
number, but no run enters them yet. They are `ring-room-wait` (11, commands
that overlap), `permission-answer-wait` (15, the host asks before a command)
and `continue-wait` (16, a pause).

The loop never writes the state for an instruction. It writes it when it starts,
when it stops and around a slow operation. A command that only reaches memory,
the clock, random numbers or a drawing call takes about 50 ns, and two
writes would add 7 ns. The run shows such a short command as
`host-command-execute` only after somebody asked. The first read asks, so only
that first read can miss a short command.

An image of `sys/cxir` runs inside the run that started it. The state says
`image-end-wait` for it, or what the image waits for.

### Counts

A profile counts how often a run entered each state and how long it stayed.
`cx --debug-profile N program.cx` prints one line for each state after the time
of the run:

```
run : 665ms
run instructions-execute : 103 times, 543.133ms
run host-command-execute : 100 times, 0.802ms
run host-answer-wait : 1 times, 103.962ms
```

A Go program sets `SourceFilesExecuteStateReaderCounted` and calls
`SourceFilesExecuteStateReaderCountReadFof`. The time comes from the clock of the host, read
at each change of the state. It never reaches the program, its record or its
replay. Two clock reads take about 65 ns, so with a profile a short command
takes about twice as long. Without a profile no clock is read.
The clock of Windows can move in steps of half a millisecond, so a short stay may
count as 0 ns there.

## The two asserts

An assert checks something that must be true. There are two, in
`t0-cx-runtime-invariant-asserts`, and they share no code that chooses between them.

**`assert.RunInvariantTrue(run, condition, text)`** belongs to one run. `run`
is `CxIrState.CxIrStateRunInvariant` of its program. When the check fails, the
run ends with exit code 3 and an error that names the check. Its sockets,
files and library objects are released, and every other run goes on. The
failure is kept in `run`, and the code unwinds to `assert.RunInvariantCatch`
at the edge of the run.

**`assert.SharedInvariantTrue(condition, text)`** is for what all runs share
and no run can cause, such as a damaged opcode table. It ends the process. It
must never happen.

A check that a CX program or its input can make fail is always the first one.
`make check-assert-calls` counts every use of the second one, with its reason, in
`scripts-check/assert-calls-allowed.txt`.

## The check

`make check-package-level-variables` looks for package variables with state in the core,
the runtime and the libraries. It fails on a new one. `scripts-check/package-level-variables-allowed.txt` lists
those that are left, and the list only gets shorter.
