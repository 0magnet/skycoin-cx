# CX host ABI

A program asks its host for work with commands. A command is one struct with a fixed
layout. The program writes the inputs, and the host writes the outputs into the same
struct. Each command is one opcode, `cx-host-abi.<object>_<verb>-<information>`.

A CX name cannot hold a hyphen, so the package is `cx_host_abi` and
`cx-host-abi.command-struct-test_calculate-i64-sum-and-product` is called as

    import "sys/cx_host_abi"

    sum, product, error := cx_host_abi.command_struct_test_calculate_i64_sum_and_product(3L, 4L)

A function takes the inputs of its command in order and returns the outputs and then
the error. The bytes of `string_create` are a `str`, which gives their count too. Those of
a command whose name ends in `command-struct` are a `ui8` array or a `[]ui8` slice.

## Struct

Every command has four parts in this order. Each field has a fixed offset, the same for
every command of one type.

| part | bytes | written by |
|---|---|---|
| HEADER | 16 | the program, and `output_error_code` by the host |
| INPUT | one `i64` for each input | the program |
| OUTPUT | one `i64` for each output | the host |
| BYTES | n, at most one field and always the last | the program for `input_`, the host for `output_` |

A name starts with `input_` when the program writes the field and with `output_` when the
host does. The fields of the header are

| offset | type | field | |
|---|---|---|---|
| 0 | `u32` | `command_struct_byte_count` | the whole struct |
| 4 | `u16` | `command_type` | the highest bit is 1 for a command with BYTES |
| 6 | `u16` | `command_reserved_zero_bits` | always 0 |
| 8 | `i64` | `output_error_code` | 0 for success |

All numbers are little endian. n is the count of bytes, rounded up to a multiple of 8.

With an error the other outputs are 0, except for the commands that read or write a
file. They return the count of bytes that they moved before the error.

## Commands

A number before a field is its offset.

<!-- table of the commands, compared by the tests of t0-cx-runtime-abi-between-program-and-host -->

| type | command | INPUT | OUTPUT | BYTES | size |
|---|---|---|---|---|---|
| `0x0001` | `command-struct-test_calculate-i64-sum-and-product` | 16 `input_i64_left_operand`, 24 `input_i64_right_operand` | 32 `output_i64_sum`, 40 `output_i64_product` | none | 48 |
| `0x8002` | `string_create` | 16 `input_string_byte_count` | 24 `output_string_gid` | 32 `input_string_bytes` | 32 + n |
| `0x0003` | `string_remove-reference` | 16 `input_string_gid` | none | none | 24 |
| `0x0004` | `byte-buffer_create` | 16 `input_byte_buffer_byte_count` | 24 `output_byte_buffer_gid`, 32 `output_byte_buffer_first_byte_offset_from_byte_buffer_memory_start` | none | 40 |
| `0x0005` | `byte-buffer_add-reference` | 16 `input_byte_buffer_gid` | none | none | 24 |
| `0x0006` | `byte-buffer_remove-reference` | 16 `input_byte_buffer_gid` | none | none | 24 |
| `0x8007` | `byte-buffer_write-bytes-from-command-struct` | 16 `input_byte_buffer_gid`, 24 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 32 `input_byte_buffer_byte_count_to_write` | none | 40 `input_byte_buffer_bytes_to_write` | 40 + n |
| `0x8008` | `byte-buffer_read-bytes-to-command-struct` | 16 `input_byte_buffer_gid`, 24 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 32 `input_byte_buffer_byte_count_to_read` | none | 40 `output_byte_buffer_bytes_read` | 40 + n |
| `0x0009` | `os-file_open-with-read-access` | 16 `input_os_file_path_string_gid` | 24 `output_os_file_descriptor` | none | 32 |
| `0x000A` | `os-file_open-with-write-access` | 16 `input_os_file_path_string_gid` | 24 `output_os_file_descriptor` | none | 32 |
| `0x000B` | `os-file_open-with-append-access` | 16 `input_os_file_path_string_gid` | 24 `output_os_file_descriptor` | none | 32 |
| `0x000C` | `os-file_create` | 16 `input_os_file_path_string_gid` | 24 `output_os_file_descriptor` | none | 32 |
| `0x000D` | `os-file-descriptor_close` | 16 `input_os_file_descriptor` | none | none | 24 |
| `0x000E` | `os-file-descriptor_read-bytes-to-byte-buffer` | 16 `input_os_file_descriptor`, 24 `input_os_file_read_first_byte_offset_from_file_start`, 32 `input_byte_buffer_gid`, 40 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 48 `input_os_file_byte_count_to_read` | 56 `output_os_file_byte_count_read` | none | 64 |
| `0x000F` | `os-file-descriptor_write-bytes-from-byte-buffer` | 16 `input_os_file_descriptor`, 24 `input_os_file_write_first_byte_offset_from_file_start`, 32 `input_byte_buffer_gid`, 40 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 48 `input_os_file_byte_count_to_write` | 56 `output_os_file_byte_count_written` | none | 64 |
| `0x0010` | `os-file-descriptor_read-file-byte-count` | 16 `input_os_file_descriptor` | 24 `output_os_file_byte_count` | none | 32 |
| `0x0011` | `os-file_remove` | 16 `input_os_file_path_string_gid` | none | none | 24 |
| `0x0012` | `os-directory-tree_create` | 16 `input_os_directory_path_string_gid` | none | none | 24 |
| `0x0013` | `os-directory_read-entry-names-to-byte-buffer` | 16 `input_os_directory_path_string_gid`, 24 `input_byte_buffer_gid`, 32 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 40 `input_os_directory_entry_names_byte_count_to_read` | 48 `output_os_directory_entry_count`, 56 `output_os_directory_entry_names_byte_count_read` | none | 64 |
| `0x001A` | `clock-monotonic_read-nanoseconds` | none | 16 `output_clock_monotonic_nanoseconds_since_run_start` | none | 24 |
| `0x001B` | `random-number_generate-i64` | none | 16 `output_random_number_i64` | none | 24 |
| `0x0029` | `clock-wall_read-nanoseconds` | none | 16 `output_clock_wall_nanoseconds_since_1970_utc` | none | 24 |
| `0x002A` | `clock-monotonic_wait-nanoseconds` | 16 `input_clock_monotonic_nanoseconds_to_wait` | none | none | 24 |
| `0x002B` | `os-file-descriptor_sync-written-bytes-to-disk` | 16 `input_os_file_descriptor` | none | none | 24 |
| `0x002C` | `os-file_open-with-read-write-access` | 16 `input_os_file_path_string_gid` | 24 `output_os_file_descriptor` | none | 32 |
| `0x002D` | `os-directory-tree_remove` | 16 `input_os_directory_path_string_gid` | none | none | 24 |
| `0x002E` | `os-working-directory_read-path-to-byte-buffer` | 16 `input_byte_buffer_gid`, 24 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 32 `input_os_working_directory_path_byte_count_to_read` | 40 `output_os_working_directory_path_byte_count`, 48 `output_os_working_directory_path_byte_count_read` | none | 56 |
| `0x802F` | `os-file-descriptor_write-bytes-from-command-struct` | 16 `input_os_file_descriptor`, 24 `input_os_file_write_first_byte_offset_from_file_start`, 32 `input_os_file_byte_count_to_write` | 40 `output_os_file_byte_count_written` | 48 `input_os_file_bytes_to_write` | 48 + n |
| `0x8030` | `os-file-descriptor_read-bytes-to-command-struct` | 16 `input_os_file_descriptor`, 24 `input_os_file_read_first_byte_offset_from_file_start`, 32 `input_os_file_byte_count_to_read` | 40 `output_os_file_byte_count_read` | 48 `output_os_file_bytes_read` | 48 + n |
| `0x0031` | `standard-input_read-bytes-to-byte-buffer` | 16 `input_byte_buffer_gid`, 24 `input_byte_buffer_first_byte_offset_from_byte_buffer_start`, 32 `input_standard_input_byte_count_to_read` | 40 `output_standard_input_byte_count_read` | none | 48 |
| `0x8032` | `standard-input_read-bytes-to-command-struct` | 16 `input_standard_input_byte_count_to_read` | 24 `output_standard_input_byte_count_read` | 32 `output_standard_input_bytes_read` | 32 + n |

<!-- end of the table -->

The commands are defined in `CxAbiDefinitionTable` in `t0-cx-runtime-abi-between-program-and-host`. A new command
goes by hand into the definition table, into the constants and the two tables of
[cx-abi-command-struct-offsets.go](../t0-cx-runtime-abi-between-program-and-host/cx-abi-command-struct-offsets.go)
and into the table above. `go test ./t0-cx-runtime-abi-between-program-and-host` compares the three and prints each
constant and each row that differs. [OpcodeAddition.md](OpcodeAddition.md) has the files of
its opcode. [CxHostAbiLlm.md](CxHostAbiLlm.md) has the host ABIs of the LLM.

## Where a struct lies

Commands run at once and in order, so one struct of 64 bytes in the state of the
run holds every command of fixed size, one after the other. A command with BYTES lies in
a ring of 16384 bytes at a multiple of 8 and never crosses its end. One that does not
fit gives the error 1.

Both belong to the host side, so a program cannot damage them. The outputs and
the error are cleared before the host sees a struct, and a struct of the ring is
cleared whole, so a program never sees the bytes of an older command.

## Strings and byte buffers

A string or byte buffer is named by a [gid](GidVariants.md) and has a reference
count. A gid is never 0. The gid of a freed one is refused, also when its place is used
again. A program holds at most 1024 strings and 256 byte buffers.

- `string_create` of the same bytes gives the same gid and adds one reference.
  `string_remove-reference` frees the string at 0.
- `byte-buffer_create` gives a cleared byte buffer with one reference.
- The bytes of all byte buffers are the global `cx_host_abi.byte_buffer_memory`, an array
  of 1048576 `ui8`. The first byte of a byte buffer lies at a multiple of 4096 and does
  not move, so a program fills it in place with
  `cx_host_abi.byte_buffer_memory[firstByteOffset + i]`. Only programs that import the
  package have this global, and a function that uses it starts with the line
  `global cx_host_abi.byte_buffer_memory`.

## Files

An OS file descriptor is the `i64` that the CX host returns when it opens a file. It is
not the number of the Linux kernel. The host refuses the descriptor of a closed file.

- The path rules are those of `sys/os`, see [Sandbox.md](Sandbox.md).
- `os-file_create` makes a file or empties it. The commands `os-file_open-with-write-access`,
  `os-file_open-with-append-access` and `os-file_open-with-read-write-access` keep the content
  and give the error 1001 for a missing file.
- A file opened with read access can be read, one opened with write access, append access or
  `os-file_create` can be written, and one opened with read write access both.
- At the end of the file fewer bytes are read than the program asked for, and the error
  is 0.
- `os-file-descriptor_write-bytes-from-command-struct` and
  `os-file-descriptor_read-bytes-to-command-struct` need no byte buffer and move at most 16336
  bytes at once. A read leaves the bytes of the array after the ones it read as they were.
- When the disk is full, the bytes that fit are written. The command returns their count
  with the error 1006, or 1012 for files in memory.
- A file opened with append access is written at its end, and
  `input_os_file_write_first_byte_offset_from_file_start` must be 0.
- A program holds at most 256 of these files open. They close when it ends.
- `sys/os` has other numbers for its open files. Do not pass one of them to a command, and
  no OS file descriptor to `sys/os`.
- A command takes its offset from its struct and does not use the position that
  `os.FileDescriptorSetOffset` sets. A read or write at an offset leaves this position as it
  is. `os-file-descriptor_read-file-byte-count` and a write to a file opened with append access
  move it to the end. Only a program that guesses the number of `sys/os` for the file sees
  this.
- `os-file-descriptor_sync-written-bytes-to-disk` returns when the disk has the bytes that were
  written. For files in memory it only checks the descriptor.

## Directories

- `os-directory-tree_create` makes the directory and each missing one above it. A directory
  that is already there gives the error 0.
- `os-directory-tree_remove` removes the directory with everything in it, or a single file. A
  missing path gives the error 0, and the sandbox itself the error 1003. It removes a link
  and nothing behind it.
- `os-directory_read-entry-names-to-byte-buffer` writes the sorted names, each with a new line
  (byte 10) after it, and with a slash before the new line for a directory. It writes only
  whole names. `output_os_directory_entry_count` counts all entries, so a program sees that its
  part of the byte buffer was too small.
- `os-working-directory_read-path-to-byte-buffer` writes the path of the working directory of
  cx, or its start when the part is too small.
  `output_os_working_directory_path_byte_count` counts the whole path. It is 0 for files in
  memory, which lie in no directory of the computer.

## Standard input

- `standard-input_read-bytes-to-command-struct` and `standard-input_read-bytes-to-byte-buffer`
  wait until there is at least one byte, and return the bytes that are there, at most as many
  as the program asks for. The first one moves at most 16352 bytes at once.
- `output_standard_input_byte_count_read` 0 with the error 0 is the end of the input. A
  program that asks for 0 bytes gets 0 at once.
- They read the same stream as `os.StandardInputReadLine` and `read()`, so a program can use
  both and loses no byte between them.
- To read lines, use `os.StandardInputReadLine`. Finding the new lines of a block in CX takes
  about 19 times as many instructions on the vm.
- What the program printed before is written before the command waits.
- They belong to the library `terminal`, which is enabled by default.

## Clock and random

- `clock-monotonic_read-nanoseconds` never goes back. Use it to measure.
- `clock-wall_read-nanoseconds` gives the same as `time.ClockWallReadNanosecondsSince1970`. It jumps when somebody
  sets the clock of the computer.
- `clock-monotonic_wait-nanoseconds` does not wait for 0, and a negative number gives the
  error 2. A stop of the run ends the wait. A replay does not wait. `time.ClockMonotonicWaitMilliseconds` uses this
  command and takes a negative time as 0.
- `random-number_generate-i64` gives 64 random bits. A run with a seed gives the same
  numbers each time, from the same source as `i64.rand`.

## Errors

| error | meaning |
|---|---|
| 0 | success |
| 1 | the command does not fit in the ring |
| 2 | an offset, byte count or time is negative or out of range |
| 3 | the gid names no string |
| 4 | too many strings |
| 5 | the gid names no byte buffer |
| 6 | too many byte buffers |
| 7 | no free part of `byte_buffer_memory` is large enough |
| 8 | the reference count is at its maximum |
| 9 | the host of this run does not execute the command |
| 10 | the OS file descriptor names no open file |
| 11 | too many open files |
| 12 | the file was not opened with this access |
| 19 to 25 | only for agents, see [CxAbiHostServer.md](CxAbiHostServer.md) |
| 26 | the host cannot read the standard input |
| 1001 | the file does not exist |
| 1002 | the system denies access |
| 1003, 1004 | the path is invalid or leaves the sandbox |
| 1005, 1006, 1008 | there is no sandbox, the system call failed, the file was closed |
| 1011, 1012 | too many files and directories, or too many bytes in files |

## Command output file and replay

    cx --enable=file,cx-host-abi --host-abi-record=run.cxabi program.cx
    cx --enable=file,cx-host-abi --host-abi-replay=run.cxabi program.cx

The command output file holds each command of the run with a checksum of its inputs, its
error, its outputs and the bytes it read from a file or the standard input. A replay takes the outputs
of the file, standard input, clock and random commands from it, opens no file and reads no input. It
computes the test, string and byte buffer commands again and compares them. The program then prints what
it printed in the run that wrote the file.

A replay stops with a runtime error at the first command that differs, and says
which one. It fails as well when the program ends before the file does. A
file that was cut off, because its run was killed, is refused.

`--host-abi-record` creates the file when the program starts. A program that does not
compile, or that `--executor=vm` refuses, leaves no file and does not change an older one.

Only commands of the host ABI are in the file. A program that also calls `sys/os`,
`sys/time` or the `rand` functions, or reads its input with `read()` or
`os.StandardInputReadLine`, depends on those too. The net
library has [its own record](Networking.md).

## Speed

Nanoseconds of one round, with the loop around it. Median of 5 builds with 5
runs each on an Intel i7-2600, at a load of 0.9 before the run.
`tests/benchmarks/hostabi/run.sh` measures them.

| work | old loop | vm |
|---|---|---|
| empty loop | 376 | 27 |
| fill the fields of a struct in CX, add and multiply | 1720 | 85 |
| `command-struct-test_calculate-i64-sum-and-product`, the same work as a command | 577 | 78 |
| `time.ClockWallReadNanosecondsSince1970`, the wall clock command | 516 | 106 |
| `i64.rand`, the random command | 513 | 83 |
| `string_create` and `string_remove-reference` | 790 | 237 |
| `byte-buffer_create` and `byte-buffer_remove-reference` | 669 | 159 |
| write 4096 bytes, `os-file-descriptor_write-bytes-from-byte-buffer` | 2852 | 1996 |
| write 4096 bytes, `os.FileDescriptorSetOffset` and `os.FileDescriptorWriteUi8Slice` | 2882 | 1872 |
| read 4096 bytes, `os-file-descriptor_read-bytes-to-byte-buffer` | 2858 | 2037 |
| read 4096 bytes, `os.FileDescriptorSetOffset` and `os.FileDescriptorReadUi8Slice` | 23786 | 23233 |

On the vm a command costs about 50 ns, as much as writing the same fields in
CX. On the old loop it costs about 200 ns, and the fields 1340. A read is about ten
times as fast as `os.FileDescriptorReadUi8Slice`, and a write is a little slower on the vm
than `os.FileDescriptorWriteUi8Slice`.

The vm copies the `i64` fields of a command straight between the variables of
the program and the struct. A command with bytes, `string_create` and those whose
name ends in `command-struct`, first copies its fields to a block on the
stack, which takes longer.

## Waiting

`clock-monotonic_wait-nanoseconds` only starts the wait in the host, which is a
`CxAbiHostClockWait` then. The run decides who waits.

- `ExecutorRun`, `ExecutorRunPlanRun` and `SourceFilesExecuteFon` wait in place, so a Go
  program that embeds cx changes nothing.
- The vm returns to its caller with `CxIrRunStopCodeTimeWait`. `CxIrVirtualMachine.CxIrVirtualMachineRunResumeFon` waits for
  the rest, so a caller that only resumes also works without a change.
- `ExecutorRunProgressStart` and `ExecutorRunProgressRunResumeFon` of
  `t3-cx-terminal-program-virtual-machine-or-interpreter-choice` give the run back at each wait of `main` on both
  loops. `ExecutorRunProgressWaitNanosecondsRead` says for how long. One
  goroutine, or a timer of a browser page, can then serve many runs. A wait
  inside `*init` or a callback of the old loop stays in place.

`ProgramStopRequest` ends a wait at once. The output file holds the command. The
replay host does not wait, so a replay takes no longer than its instructions.

## Where it runs

`--enable=cx-host-abi` enables the test, string and buffer commands. They reach
nothing outside the program. The file commands belong to the library `file`, so
a program that uses them runs with `--enable=file,cx-host-abi`, and the sandbox,
file log and trace of `sys/os` apply to them. In the same way the clock commands
belong to the library `clock`, `random-number_generate-i64` to `random` and those of the standard
input to `terminal`.

| target | commands | |
|---|---|---|
| old loop | yes | `cx --executor=old` |
| vm | yes | `cx --executor=vm` |
| output file and replay | yes | on both loops |
| host in memory | yes | both loops, `t2-cx-operating-system-access-abi-server-for-several-agents`, from Go only |
| `cx build` | yes | the files are those of the working directory |
| `cx build --target=llvm` | no, refused | the C runtime has no ring and no host |
| `cx build --target=image` | no, refused | `cx-core-image` executes only `time.ClockWallReadNanosecondsSince1970` and `time.ClockWallReadMillisecondsSince1970` |
| js/wasm | yes | both loops under Node, with the files in memory |

A refused program ends `cx build` with an error that names the host ABI or its
library, and no output is written. `TestIntegrationHostAbiTargets` runs the same
programs on every target of the table and compares what they print. It fails when a
target takes a command that the table says it refuses. The commands of the LLM are
not part of it.

## The host

`CxAbiHost` in `t0-cx-runtime-abi-between-program-and-host` is the one boundary between a program and
what executes its commands. It gets a struct and `byte_buffer_memory` and writes the
outputs.

## The host in memory

`CxAbiHostFilesInMemory` of `t2-cx-operating-system-access-abi-server-for-several-agents` executes every command of this page
and reaches nothing of the computer. A Go program that embeds cx picks it with
`SourceFilesExecuteOptionsCxAbiHost` of `SourceFilesExecuteFon`, a new one for each run. The `cx`
command has no flag for it.

Its state is one `CxAbiHostState`, an element of the array of a `CxAbiHostStateMng`.
The state holds the strings, buffers, files, clocks, random numbers and the program
run. `CxAbiHostFilesInMemoryCreateFon` takes a free element, and
`CxAbiHostStateRemoveFon` releases it after the run. A `CxAbiHostStateGid` names the
element. The gid of a removed state finds nothing, and every command on it gives the
error 9. One goroutine at a time makes and removes states, and the programs in
different states may run at the same time.

- Files lie in a `sandbox.FileSystemMemory`. The caller may give one with files in
  it and read it after the run. Two hosts must not share one.
- The monotonic clock starts at 0 and the wall clock at the time that the caller
  gives. Each reading of one of them moves both by a fixed step, 1000 ns by default.
  A wait moves both by its time and returns at once. Nothing else moves them.
- The random numbers follow from a seed of 32 bytes.
- The caller gives a reader for the standard input of the commands. Without one it is empty.
- By default a run has at most 1024 files and directories with 67108864 bytes
  together. A command over a limit gives the error 1011 or 1012 and changes
  nothing. A removed file counts until it is closed.

Two runs of one program with the same options and input give the same output and the
same command output file, byte for byte. Two hosts in one process share nothing.

Only commands go to this host. A program that also uses `sys/os` needs the same
`FileSystemMemory` in `SourceFilesExecuteOptionsFileSystem`, and the libraries `net` and
`osproc` still reach the computer when they are enabled.
`make check-hostseparation` fails when the package imports `os`, `net`, `time` or
`syscall`. The file system in memory takes its open flags from `os`
([HOST-012](HostDefects.md)) and calls nothing of it.
