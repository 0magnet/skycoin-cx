# CX ABI host server

`cx abi-host-server` is one operating system process that runs the CX code of
several agents. Each environment has its own `CxAbiHostState` with its own files
in memory, clock and random numbers. The code is in
`t3-cx-host-cxabihostserver`, and [HostRequirements.md](HostRequirements.md)
section F says what it must do.

    cx abi-host-server --agents=3 --environments=4

It prints its address, such as `127.0.0.1:41973`, and then one key for each agent
as 64 hexadecimal digits. The caller gives each agent its key. An interrupt stops
every run and ends the server.

## Two kinds of commands

| | sent by | way | example |
|---|---|---|---|
| commands of `cx-host-abi` | CX code in an environment | a function call inside of the process | `file_bytes-read` |
| commands of `cx-abi-host-server` | an agent | a struct over TCP on 127.0.0.1 | `cx-ir-run_start` |

CX code has no opcode for the commands of the server, and an agent cannot send a
command of `cx-host-abi`. There is no shared memory and no futex.

## Structs

A struct has the header of [CxHostAbi.md](CxHostAbi.md#struct), 16 bytes with the
length, the type and the error. Every field after it is an `i64`, first the
inputs, then the outputs, all little endian. Then come the bytes of a command with
variable size. The length counts the whole struct and is a multiple of 8. The agent
sends the outputs as 0. The server fills them in and sends the struct back.

| type | command | inputs | outputs | bytes |
|---|---|---|---|---|
| `0x8201` | `agent-key_compare` | `byte_count` at 16, always 32 | | the key, at 24 |
| `0x0202` | `host-state_create` | `random_seed` at 16, `clock_wall_start_nanoseconds` at 24 | `host_state_gid` at 32 | |
| `0x0203` | `host-state_remove` | `host_state_gid` at 16 | | |
| `0x8204` | `cx-ir-run_start` | `host_state_gid` at 16, `cx_source_byte_count` at 24 | | the CX source, at 32 |
| `0x0205` | `cx-ir-run_exit-code-read` | `host_state_gid` at 16 | `exit_code` at 24 | |
| `0x8206` | `cx-ir-run_printed-bytes-read` | `host_state_gid` at 16, `printed_position` at 24, `byte_count` at 32 | `byte_count_read` at 40 | what the run printed, at 48 |
| `0x0207` | `cx-ir-run_stop` | `host_state_gid` at 16 | | |

- `agent-key_compare` comes first on a connection. With a wrong key, or when it does
  not come within 10 seconds, the server closes the connection.
- `host-state_create` makes an environment. The 8 bytes of `random_seed` are the first
  bytes of the random seed, the other 24 are 0. Equal inputs and equal CX code give
  equal output.
- `cx-ir-run_start` compiles one CX source and starts it. The source is named `main.cx`
  and imports only the packages of `sys/`. An environment has one run at a time. The
  next one finds the files, clock and random numbers as the last one left them.
- `cx-ir-run_exit-code-read` gets its output when the run ends. One may wait for each
  environment. A compile error is exit code 1.
- `cx-ir-run_printed-bytes-read` reads what the run and the compiler printed, also
  while the run goes on. The struct that comes back is as long as the bytes it holds.
- `cx-ir-run_stop` ends the run. Its exit code is then that of a stopped run.

An agent may send many commands without a wait. The outputs come back in the order
of the commands. Only `cx-ir-run_exit-code-read` can come later, and the agent knows
it by its type and `host_state_gid`.

## Errors

| error | meaning |
|---|---|
| 0 | success |
| 2 | a position or byte count is out of range, or the struct is too short |
| 9 | the server has no such command |
| 19 | the gid names no environment of this agent |
| 20 | too many environments |
| 21 | the last run has not ended |
| 22 | the environment had no run yet |
| 23 | another read of the exit code waits |
| 24 | the caller gave no agent this key |
| 25 | the agent with this key is connected already |

A struct with a wrong length ends the connection, as the start of the next one is
not known.

## State

`CxAbiHostServerState` is the only state. One goroutine changes it and waits only
for the next event, which is a new agent, a command, or the end of a run.

- `CxAbiHostStateMng` holds the array of `CxAbiHostState`, one for each environment.
- `CxAbiHostConnectionMng` holds the array of `CxAbiHostConnection`, one for each agent
  that is connected. `CxAbiHostConnectionHostStateGids` are its environments, and
  `CxAbiHostConnectionHostStateAllowedFof` checks the gid of every command. An agent
  gets error 19 for the environment of another one, the same as for one that does not
  exist.

Each run has its own goroutine, so a run without end holds up no other. An agent that
reads no output stops only its own connection, after 64 commands. When a connection
ends, its runs stop and its environments are removed.

## Limits

| limit | value |
|---|---|
| agents, environments | the flags of the command |
| largest struct, sent or read | 1048576 bytes |
| bytes that one run prints | 1048576, then the run is stopped |
| heap of one run | 64 MiB, as for `cx` |
| files of one environment | 1024 with 67108864 bytes together |

CX code in the server may use the libraries `file`, `clock`, `random` and
`cx-host-abi`. All other libraries that need `--enable` are refused.

## Not built

- Two agents cannot share an environment.
- An environment cannot be saved and loaded.
- No command output file is written for a run in the server.
- The only host of an environment is the one with its files in memory.
- A run has no limit of time. Its agent stops it.
- The server does not compare the version of the command table with the agent.
