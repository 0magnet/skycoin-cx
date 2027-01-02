# CX ABI host server

`cx abi-host-server` is one operating system process that runs the CX code of
several agents. Each environment has its own `CxAbiHostState` with its own files
in memory, clock and random numbers. The code is in
`t2-cx-operating-system-access-abi-server-for-several-agents`, and [HostRequirements.md](HostRequirements.md)
section F says what it must do.

    cx abi-host-server --agents=3 --environments=4

It prints its address, such as `127.0.0.1:41973`, and then one key for each agent
as 64 hexadecimal digits. The caller gives each agent its key. An interrupt stops
every run and ends the server.

## Two kinds of commands

| | sent by | way | example |
|---|---|---|---|
| commands of `cx-host-abi` | CX code in an environment | a function call inside of the process | `os-file-descriptor_read-bytes-to-byte-buffer` |
| commands of `cx-abi-host-server` | an agent | a struct over TCP on 127.0.0.1 | `cx-ir-run_start-from-cx-source` |

CX code has no opcode for the commands of the server, and an agent cannot send a
command of `cx-host-abi`.

## Structs

A struct has the four parts of [CxHostAbi.md](CxHostAbi.md#struct). The agent sends the
outputs as 0. The server writes them and sends the struct back.

| type | command | INPUT | OUTPUT | BYTES |
|---|---|---|---|---|
| `0x8201` | `agent_identify-by-agent-key` | 16 `input_agent_key_byte_count` | none | 24 `input_agent_key_bytes` |
| `0x0202` | `host-state_create` | 16 `input_random_number_generator_seed`, 24 `input_clock_wall_start_nanoseconds_since_1970_utc` | 32 `output_host_state_gid` | none |
| `0x0203` | `host-state_remove` | 16 `input_host_state_gid` | none | none |
| `0x8204` | `cx-ir-run_start-from-cx-source` | 16 `input_host_state_gid`, 24 `input_cx_source_byte_count` | none | 32 `input_cx_source_bytes` |
| `0x0205` | `cx-ir-run_wait-for-exit-code` | 16 `input_host_state_gid` | 24 `output_cx_ir_run_exit_code` | none |
| `0x8206` | `cx-ir-run_read-printed-bytes` | 16 `input_host_state_gid`, 24 `input_cx_ir_run_printed_first_byte_offset_from_run_output_start`, 32 `input_cx_ir_run_printed_byte_count_to_read` | 40 `output_cx_ir_run_printed_byte_count_read` | 48 `output_cx_ir_run_printed_bytes_read` |
| `0x0207` | `cx-ir-run_stop` | 16 `input_host_state_gid` | none | none |

- `agent_identify-by-agent-key` comes first on a connection. With a wrong key, or when it does
  not come within 10 seconds, the server closes the connection.
- `host-state_create` makes an environment. The 8 bytes of
  `input_random_number_generator_seed` are the first bytes of the random seed, the other
  24 are 0. Equal inputs and equal CX code give equal output.
- `cx-ir-run_start-from-cx-source` compiles one CX source and starts it. The source is
  named `main.cx` and imports only the packages of `sys/`. An environment has one run at a time. The
  next one finds the files, clock and random numbers as the last one left them.
- `cx-ir-run_wait-for-exit-code` gets its output when the run ends. One may wait for each
  environment. A compile error is exit code 1.
- `cx-ir-run_read-printed-bytes` reads what the run and the compiler printed, also
  while the run goes on. The struct that comes back is as long as the bytes it holds.
- `cx-ir-run_stop` ends the run. Its exit code is then that of a stopped run.

An agent may send many commands without a wait. The outputs come back in the order
of the commands. Only `cx-ir-run_wait-for-exit-code` can come later, and the agent knows
it by its type and `input_host_state_gid`.

## Errors

| error | meaning |
|---|---|
| 0 | success |
| 2 | an offset or byte count is out of range, or the struct is too short |
| 9 | the server has no such command |
| 19 | the gid names no environment of this agent |
| 20 | too many environments |
| 21 | the last run has not ended |
| 22 | the environment had no run yet |
| 23 | another command waits for the exit code already |
| 24 | the caller gave no agent this key |
| 25 | the agent with this key is connected already |

A struct with a wrong length ends the connection, as the start of the next one is
not known.

## State

One goroutine changes `CxAbiHostServerState`, the only state. It waits only for the
next event, which is a new agent, a command, or the end of a run.

- `CxAbiHostStateMng` holds the array of `CxAbiHostState`, one for each environment.
- `CxAbiHostConnectionMng` holds the array of `CxAbiHostConnection`, one for each agent
  that is connected. `CxAbiHostConnectionHostStateGids` are its environments, and
  `CxAbiHostConnectionHostStateAllowedFof` checks the gid of every command. An agent
  gets error 19 for the environment of another one, the same as for one that does not
  exist.

Each run has its own goroutine, so a run without end holds up no other. An agent that
reads no output stops only its own connection, after 64 commands. When a connection
ends, its runs stop and its environments are removed.

## Life of an environment

The times are for 256 environments with 8 started at once on a computer with 8 threads.
[The benchmark](../tests/benchmarks/host-environment-count/README.md) has 1 to 4096 environments, the
same work with processes and containers, the causes and the teardown.

| stage | what the server does | cost |
|---|---|---|
| start | `cxAbiHostServerServe` makes the keys, opens the port and prints both | 13.5 ms, 19 MB |
| connect | `cxAbiHostServerStateAgentIndexFind` compares the key with all keys, then the connection gets two goroutines | 0.15 ms |
| create | `hostStateCreate` makes empty files in memory, a clock and random numbers in a free place of `CxAbiHostStateMng` | 0.17 ms, 17 KB |
| load | `cxIrRunStart` starts a goroutine, and `SourceFilesExecuteFon` compiles the source while it holds a lock | 4.2 ms of compile, 35 ms with the wait for the lock |
| run | the goroutine runs the program in the virtual machine | 1.4 MB, and 64 MB of address space for a program that uses the heap |
| read output | `cxIrRunPrintedBytesRead` copies the printed bytes | 0.15 ms |
| stop | the run sees its stop at its next turn, then its goroutine ends | 0.18 ms for one, 1.3 seconds while 256 run |
| remove | `cxAbiHostServerStateHostStateRemove` stops the run, and the place is free when the run has ended | 0.15 ms |
| end | the server stops all runs, waits for them and removes all environments | 11 ms, longer while programs load or run |

- Compiles take turns, so 4096 loads need 16.7 seconds.
- A run without end leaves the state goroutine free, but it uses a thread. While 256 of them run,
  a command waits 0.3 to 0.9 seconds for a thread.
- The clock is not a real one. A wait ends at once, so a program that only waits uses a thread too.
- After a removal no goroutine, file or connection is left. Go keeps up to 1.5 GB of memory from
  programs that used the heap. It starts to return that memory after about 2 minutes.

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
