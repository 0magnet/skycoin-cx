# Requirements for the ways to run a CX host

Synth asked for this document on 2026-12-29. It says what each way to run a
host must do. [CxHostAbi.md](CxHostAbi.md) describes the commands and
[HostSeparation.md](HostSeparation.md) the rule that CX reaches the computer
through the host only.

A CX program asks for work with commands. The host does the work. There are
five ways to put the two together, and a server that offers many hosts.

| | way | struct of the ABI | process of the host | memory of the buffers | state |
|---|---|---|---|---|---|
| A | native function without the ABI | no | same | shared | only in the C runtime of the LLVM target, to be replaced by B or C |
| B | one function per ABI command | no | same | shared | not built |
| C | ABI struct in the same process | yes | same | shared | built, used by both loops, `cx build` and js/wasm |
| D | ABI struct to another process on the same computer | yes | other | copied over loopback | not built |
| E | ABI struct to a remote computer | yes | other | copied | not built |
| F | CX ABI host server | yes | same | shared | not built |

## All ways

1. The source of a CX program is the same for B to F. The caller that starts
   the program picks the way, and the program cannot ask which one it has.
2. B to F have the same commands with the same inputs, outputs and error
   numbers. The table in `t1-cx-core-cxabi` is the only place that defines
   them, and the code of every way is generated from it or reads it.
3. The same commands on the same host give the same results in B to F. One test
   program runs on every way, and the test compares the outputs.
4. One function checks the permissions, in front of the host. A host does not
   check them itself, and no way goes around the check.
5. Command output files and their replay work in B to F. A file made with one way replays with
   every other one.
6. A command that a host cannot execute returns an error. It does not end the
   program and it does not wait for ever.
7. The state of a run lies in its state struct. Two runs in one process share
   nothing.

## A. Native function without the ABI

The compiled program calls the operating system or the C library itself, as
the C runtime of `cx build --target=llvm` does today.

1. This way has no permission check for each command, no output file and no replay.
   It is therefore only for a trusted program on the computer of its user.
2. No new library uses it. HOST-064 of `host-codes.txt` lists the calls that
   are left, and the list only shrinks.
3. `cx build` says so when an executable contains such calls.

## B. One function per ABI command

The compiled program calls one function for each command. The inputs of the
command are the arguments, the outputs and the error are the results.

1. The function has the inputs and outputs of the command in the order of the
   table. It has no other argument than the state of the run.
2. No struct is written, so the call costs no more than a function call and
   the work.
3. Bytes are passed as an address and a count in the memory of the program.
   The host does not keep the address after the call.
4. It is for the native target. The build picks B or C, and a program cannot
   mix them.
5. A writer in front of the function writes the same output file as for C.

## C. ABI struct in the same process

The CX executor fills the struct and calls `CxAbiHostCommandExecuteFon` of the host.

1. The host reads the inputs in place and writes the outputs and the error in
   place. No field is copied a second time.
2. The host does not keep the address of the struct after the call.
3. The program cannot reach the struct.
4. A command that waits gives the run back to the caller, so one thread can
   serve many runs.

## D. ABI struct to another process on the same computer

The host runs as a daemon and listens on a TCP port of 127.0.0.1. An error or a
crash of the host does not reach the memory of the program. Synth chose writes
over loopback on 2026-12-29, without shared memory and without a futex.

1. The bytes on the connection are those of E, and the same code sends them.
   Only the address differs.
2. The processes share no memory.
3. No thread blocks on a read or a write. The executor writes a command and
   runs other programs until the output is there.
4. A program can send many commands in one write. The outputs come back in the
   same order.
5. Only a program that needs a result is suspended, and it goes on when the
   result arrives.
6. The connection starts with the language version and a checksum of the
   command table. A host with another table refuses the connection.
7. Every user of the computer can reach a port of 127.0.0.1. So the host
   accepts a connection only with a key that its caller gave to the program.
8. When the host process ends, the run ends with a runtime error that says so.
   When the program ends, the host closes its files and frees its strings and
   buffers.

## E. ABI struct to a remote computer

The structs go over a network connection, such as TCP or a skywire connection.

1. The bytes on the connection are the struct as it lies in memory, little
   endian, followed by the bytes of the command. There is no second format.
2. No memory is shared. Before a command that reads a buffer, the changed bytes
   of that buffer are sent. After a command that writes one, the written bytes
   come back.
3. As in D, no thread blocks. Several structs can be sent together when none needs a result of another
   one before it.
4. Both sides check the key of the other one, and the connection is encrypted.
   Plain TCP is for tests on one computer.
5. Each struct has a sequence number on the connection. After a lost
   connection the program asks for the result of the last number. The host
   does no command twice.
6. A time limit decides when a connection is lost. The run then waits or ends,
   as its caller chose.
7. The host limits the size of a struct, of the buffers and of the commands
   per second, because it does not trust the other side.
8. Permissions belong to the key of the other side, and the remote host checks
   them.

## F. CX ABI host server

The server is one process, `cx-abi-host-server`. It runs the CX code of the
agents itself, each in an environment with its own state. It is not built yet.

1. A command of the CX code stays a function call inside of the server. It
   crosses no connection and is as fast as in C.
2. An agent connects over TCP on 127.0.0.1 and only for the commands of the
   server itself. Nothing is shared by memory, there is no futex, and no read
   or write blocks. The arrival of an output is the event that lets the run
   that needs it go on.
3. `CxAbiHostServerState` is the only state. It holds `CxAbiHostStateMng` with
   one `CxAbiHostState` for each environment, and `CxAbiHostConnectionMng` with
   one `CxAbiHostConnection` for each agent that is connected.
4. A `CxAbiHostState` has the strings, buffers, files, clock, random seed and
   run state of its environment. Nothing in it can be reached from another one.
5. A `CxAbiHostStateGid` names an environment. An agent has the gids of one or
   more environments and reaches only these. The server checks this for every
   command with `CxAbiHostConnectionHostStateAllowedFof`.
6. The caller sets the largest number of agents and of environments.
7. The commands of the server are an ABI of their own. The CX code in an
   environment does not have them.
8. Each environment names its host, for example `cx-abi-host.operating-system`
   or `cx-abi-host.files-in-memory`.
9. An environment over its limit ends alone. The others go on.
10. An environment can be saved and loaded, and goes on with the same results.
    Saving, loading and teardown act on one `CxAbiHostState`.
11. Each environment has its own command output file. A run that reads it does not need
    the others.
12. Two agents may share an environment only when the caller allows it. The
    order of their commands is then part of the command output file.
13. An agent connects with a key that the caller gave to it, as every user of
    the computer can reach the port.

Planned names. Nothing of them exists, and each is tested with the questions
of [NamingStandard.md](NamingStandard.md) again before it is built.

| kind | names |
|---|---|
| commands of the server | `environment_create`, `environment_remove`, `environment-execution_start`, `environment-execution_exit-code-read`, `environment-execution_output-bytes-read`, `environment-execution_stop` |
| fields of these commands | `environment_execution_gid`, `cx_ir_image_bytes`, `environment_index`, `cx_agent_gid` |
| files and network | `file-directory_*`, `network-tcp-socket_*`, `network-udp-socket_*`, `network-domain-name_address-resolve` |
| operating system | `operating-system-variable_text-read` |
| graphics and browser | `graphics-window_event-read`, `graphics-asynchronous_*`, `browser-javascript_function-call` |

## Tests

| test | A | B | C | D | E | F |
|---|---|---|---|---|---|---|
| the same program gives the same output | yes | yes | yes | yes | yes | yes |
| a forbidden command is refused | no | yes | yes | yes | yes | yes |
| a command output file replays, also with another way | no | yes | yes | yes | yes | yes |
| the host ends during a command | no | no | no | yes | yes | yes |
| the connection ends and comes back | no | no | no | no | yes | with E |
| a host with another command table is refused | no | no | no | yes | yes | yes |
| N environments do not reach each other | no | no | no | no | no | yes |

## Order

1. One test program on every target that exists.
2. A host that keeps everything in memory.
3. F, N environments in one process.
4. D and then E, first as a way to run one host, then for F.
5. B or C for the native target, which replaces A, and C for the image target.
