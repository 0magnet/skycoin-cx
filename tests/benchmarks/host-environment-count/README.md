# 1 to 4096 CX host environments

This benchmark measures what it costs to create, load, use and remove 1 to 4096 CX
environments on one computer. An environment is one `CxAbiHostState` with its own files,
clock and random numbers.

| way | name in the results | what holds one environment |
|---|---|---|
| A | `server-one-agent`, `server-agent-for-each-environment` | one place in a single `cx abi-host-server` process |
| B | `process-with-cx-source`, `process-with-serialized-program` | one operating system process |
| C | `container-with-cx-source`, `container-with-serialized-program` | one Linux container made with bubblewrap 0.13.1 |

Way C uses a new user, process, network, interprocess communication, host name and
control group namespace, a file system with only the program, cx, `/proc`, `/dev` and an
empty working folder in memory. It has no filter of system calls, no memory limit for each
container and no network device besides loopback. **Docker was not measured.** The
computer has no Docker, and Docker does more work for each container.

Ways B and C run in two forms. In one, cx compiles the source. In the other, cx runs a
program that was compiled and serialized before.

## Computer

The computer has an Intel i7-3770K with 4 cores and 8 threads, 31 GB of memory, no swap, Linux 7.3.7 and
Go 1.27.5. The benchmark ran there on 2027-01-02. All numbers are the median of 5 runs up to 256 environments and of 3
runs above. The endless programs of way A ran 3 times, and only once with 2048. 8
environments start at the same time, unless a table says something else.

The benchmark works out the memory first and stops a way that would use more than 20 GB.

## Time of each stage for one environment

The numbers are median milliseconds. 99 of 100 environments stay below the time in brackets.

| A, one server, one agent | 1 | 16 | 256 | 4096 |
|---|---:|---:|---:|---:|
| start the server | 13.4 | 13.6 | 13.5 | 13.4 |
| create | 0.25 | 0.23 (0.42) | 0.17 (0.57) | 0.17 (0.44) |
| load | 3.7 | 27.8 (34.5) | 34.8 (36.6) | 32.4 (35.7) |
| load and compute | 63 | 57 (76) | 56 (82) | 56 (74) |
| load and use 64 files | 88 | 83 (142) | 90 (123) | 92 (115) |
| read the output | 0.25 | 0.20 (0.36) | 0.15 (0.28) | 0.15 (0.24) |
| stop a running program | 0.18 | 52 (52) | 1332 (1332) | not reached |
| remove | 0.22 | 0.17 (0.31) | 0.15 (0.33) | 0.17 (0.28) |
| stop the server | 1.5 | 3.3 | 10.8 | 14.6 |

| B, one process, serialized program | 1 | 16 | 256 | 2048 |
|---|---:|---:|---:|---:|
| start until the program runs | 6.5 | 9.9 (11.6) | 9.3 (14.8) | 9.5 (16.3) |
| start and compute | 33 | 63 (68) | 61 (77) | 61 (75) |
| start and use 64 files | 57 | 93 (100) | 89 (104) | 89 (103) |
| stop | 0.62 | 0.62 (1.03) | 0.54 (1.55) | 0.63 (1.76) |

| C, one container, serialized program | 1 | 16 | 256 | 2048 |
|---|---:|---:|---:|---:|
| start until the program runs | 9.6 | 13.7 (16.5) | 14.5 (19.5) | 30.5 (62.5) |
| start and compute | 41 | 68 (74) | 66 (76) | 66 (78) |
| start and use 64 files | 59 | 97 (105) | 93 (107) | 92 (106) |
| stop | 1.0 | 1.2 (1.8) | 1.5 (3.1) | 1.6 (3.3) |

With cx source, a process needs 21 ms and a container 27 ms until the program runs (256
environments).

## Time for all environments together

The numbers are seconds.
| | 1 | 16 | 256 | 2048 | 4096 |
|---|---:|---:|---:|---:|---:|
| A: create all | 0.0003 | 0.0006 | 0.007 | 0.047 | 0.093 |
| A: load all | 0.004 | 0.062 | 1.10 | 8.39 | 16.7 |
| A: load and compute | 0.063 | 0.13 | 1.85 | 14.5 | 29.0 |
| A: load and use files | 0.088 | 0.21 | 2.93 | 23.2 | 47.0 |
| A: start endless programs until all run | 0.009 | 0.15 | 4.5 to 10.9 | not reached | not reached |
| A: remove all | 0.0002 | 0.0005 | 0.005 | 0.041 | 0.091 |
| B serialized: start until all run | 0.006 | 0.022 | 0.31 | 2.54 | not reached |
| B serialized: start and compute | 0.033 | 0.13 | 1.99 | 15.7 | not reached |
| B source: start until all run | 0.016 | 0.045 | 0.70 | 5.79 | not reached |
| B serialized: stop all | 0.0006 | 0.0015 | 0.020 | 0.18 | not reached |
| C serialized: start until all run | 0.010 | 0.029 | 0.47 | 8.14 | not reached |
| C serialized: start and compute | 0.041 | 0.14 | 2.14 | 17.0 | not reached |
| C source: start until all run | 0.019 | 0.054 | 0.87 | not reached | not reached |
| C serialized: stop all | 0.001 | 0.003 | 0.050 | 0.42 | not reached |

[results/stages.tsv](results/stages.tsv) has all 13 counts, both ways to start, the longest time
and the processor time.

## Memory

One MB is 1024 * 1024 bytes here. For A the number is the resident memory of the server. For B and C it is the
proportional memory, which counts a page that several processes share only once. The
benchmark ran once for each count.

| A, one server | 1 | 16 | 256 | 1024 | 4096 |
|---|---:|---:|---:|---:|---:|
| server started | 19 | 19 | 19 | 27 | 27 |
| created | 19 | 19 | 25 | 45 | 95 |
| loaded, program ended | 23 | 25 | 43 | 103 | 298 |
| endless programs run | 25 | 47 | 384 | 1441 | not reached |
| after the programs that use files | 34 | 526 | 1168 | 1156 | 1530 |
| right after all are removed | 34 | 526 | 1168 | 1156 | 1530 |
| 10 seconds after | 34 | 526 | 1168 | 1156 | 1530 |
| 1 minute after | 34 | 526 | 1168 | 1156 | 1530 |
| 5 minutes after | 22 | 443 | 663 | 50 | 854 |
| server ended | 0 | 0 | 0 | 0 | 0 |

| B and C, serialized program | 1 | 16 | 256 | 1024 | 2048 |
|---|---:|---:|---:|---:|---:|
| B, all run | 8 | 129 | 1960 | 7866 | 14297 |
| B, after all ended | 0 | 0 | 0 | 0 | 0 |
| C, all run | 10 | 126 | 1999 | 8044 | 14640 |
| C, after all ended | 0 | 0 | 0 | 0 | 0 |

The next table shows how many MB the whole computer has available. So it includes what the kernel keeps.

| | before | all run | right after | 10 seconds after |
|---|---:|---:|---:|---:|
| A, 1024 | 30442 | 29041 | 28637 | 28762 |
| A, 1024, server ended | 30442 | | 30421 | |
| B, 2048 | 30412 | 15523 | 30389 | 30428 |
| C, 2048 | 30373 | 14097 | 29935 | 30379 |

- An environment without a run costs 17 KB. After a small run it costs 65 KB. While a
  program runs that does not use the heap, it costs 1.4 MB.
- With 256 of them, a process costs 7.7 MB and a container 7.8 MB. The kernel needs 0.3 MB more for a process
  and 0.7 MB more for a container.
- 4096 agents with one environment each use 356 MB for their connections alone.

## Time of each command

The 7 commands of the server, one after the other from one agent, 4096 calls each. 256 idle
environments change nothing. The last columns are 64 calls each while 256 endless programs run.

| command | median | 99 of 100 | calls per second | median with 256 programs | longest |
|---|---:|---:|---:|---:|---:|
| `agent_identify-by-agent-key` | 0.15 ms | 0.26 ms | 6550 | 402 ms | 967 ms |
| `host-state_create` | 0.15 ms | 0.26 ms | 6700 | 342 ms | 883 ms |
| `host-state_remove` | 0.14 ms | 0.30 ms | 6850 | 345 ms | 945 ms |
| `cx-ir-run_start-from-cx-source` | 0.16 ms | 0.25 ms | 6220 | 379 ms | 893 ms |
| `cx-ir-run_wait-for-exit-code`, run has ended | 0.17 ms | 0.32 ms | 5780 | 325 ms | 892 ms |
| `cx-ir-run_wait-for-exit-code`, run goes on | 4.4 ms | 6.5 ms | 226 | 325 ms | 904 ms |
| `cx-ir-run_read-printed-bytes` | 0.16 ms | 0.37 ms | 5920 | 346 ms | 910 ms |
| `cx-ir-run_stop` | 0.15 ms | 0.34 ms | 6480 | 362 ms | 932 ms |

In the separate test with 16 calls of `host-state_create` the median was 657 to 854 ms. This
benchmark does not explain why it is lower here.

The next table shows the commands of `cx-host-abi` that CX code in an environment of the server calls. The
clock there is not a real one, so the agent times runs with and without the calls and divides. Each
time includes 61 nanoseconds of the CX loop. In the third column 99 of 100 runs are faster, not 99 of 100
calls.

| command | nanoseconds | 99 of 100 runs | calls per second |
|---|---:|---:|---:|
| loop without a command | 61 | 68 | |
| test command that adds and multiplies | 180 | 185 | 5.6 million |
| read the monotonic clock | 163 | 170 | 6.1 million |
| read the wall clock | 165 | 171 | 6.1 million |
| wait | 168 | 174 | 6.0 million |
| random number | 175 | 184 | 5.7 million |
| create and remove a string | 536 | 545 | 1.9 million pairs |
| create and remove a byte buffer | 394 | 417 | 2.5 million pairs |
| add and remove a reference | 346 | 367 | 2.9 million pairs |
| write 4096 bytes from a struct to a buffer | 1489 | 1578 | 0.67 million |
| read 4096 bytes from a buffer to a struct | 1505 | 1603 | 0.66 million |
| open to read and close | 995 | 1114 | 1.0 million pairs |
| open to write and close | 1262 | 1374 | 0.79 million pairs |
| open to append and close | 1236 | 1382 | 0.81 million pairs |
| open to read and write, and close | 1239 | 1301 | 0.81 million pairs |
| create, close and remove a file | 1678 | 1804 | 0.60 million |
| write 16 bytes | 356 | 387 | 2.8 million |
| write 4096 bytes | 525 | 540 | 1.9 million |
| read 16 bytes | 366 | 385 | 2.7 million |
| read 4096 bytes | 534 | 553 | 1.9 million |
| write 4096 bytes from a struct | 1342 | 1411 | 0.74 million |
| read 4096 bytes to a struct | 1334 | 1414 | 0.75 million |
| read the size of a file | 268 | 292 | 3.7 million |
| write a file to disk, which is memory here | 221 | 232 | 4.5 million |
| create and remove a folder | 1659 | 1726 | 0.60 million pairs |
| read the names in a folder with 1 file | 1328 | 1424 | 0.75 million |
| read the path of the working folder | 239 | 276 | 4.2 million |
| read the standard input at its end, to a buffer | 235 | 263 | 4.3 million |
| read the standard input at its end, to a struct | 590 | 601 | 1.7 million |

## What limits each way

| way | highest count that worked | reason |
|---|---|---|
| A, programs that end | 4096 | the benchmark ends there |
| A, all programs run at once | 1024 | with 2048, 1373 programs ran after 4 minutes and 19 seconds, where the benchmark stopped. Memory was 2 GB |
| B | 2048 | 4096 processes need 34 to 37 GB by calculation |
| C, serialized program | 2048 | 4096 containers need 34 to 36 GB by calculation |
| C, cx source, 8 at once | 1024 | the calculation gave 21 GB for 2048, more than the limit of 20 GB. Started one at a time, 2048 worked |

## Causes

### A command waits up to a second while many programs run

With 256 endless programs, 16 calls of `host-state_create` took 11.3 seconds. The execution
trace names the cause. `cxAbiHostServerStateConnectionServe` reads the connection in a goroutine. That
goroutine was ready to run but waited 11.1 seconds for a processor thread. The state goroutine and the
writer of the answers waited less than 1 millisecond together. So neither the state goroutine nor the
compile is the cause.

Go puts the reader at the end of one queue with all programs that run. A program held its thread for
21.7 ms on average. The expected wait is 256 / 8 * 21.7 ms = 694 ms, and the measured median is 657 ms.

The smallest fix is to run fewer programs at once than the computer has threads. The others take
turns. The fix costs one thread of computing. This benchmark did not try it.

### 256 endless programs need 4.5 to 10.9 seconds to start

`SourceFilesExecuteFon` in `t3-cx-terminal-program-cx-command-line/program-run.go` compiles under
`programRunStateLock`, so one program compiles at a time. When Go takes the thread away from the
goroutine that holds the lock, it waits behind all running programs, and every other compile waits too. In the
trace the compiling goroutines waited 8.2 of the 9.4 seconds for a thread. The compile itself
needs 1.1 seconds for 256 programs.

Each of these waits grows with the number of running programs, so the total grows with its
square. The median is 9.5 seconds for 256 programs, 37.9 for 512 and 150 for 1024. The spread is large, as the
number of waits differs from run to run. The three runs with 1024 programs needed 24, 150 and 151 seconds.

The fix is to keep the flags of cx for each program, as the comment at the lock says, and then to remove the
lock. That change is larger. The fix for the first cause should help here too.

### Loads do not get faster with more threads

One load needs 4.2 ms and holds the same lock, so 8 at once take as long as one after the other.
4096 loads need 16.7 seconds in the server. 2048 serialized programs load in 2.6 seconds as processes, and
2048 loads in the server need 8.4 seconds.

39 percent of the processor time of a load is `OpcodeLifecycleLiveByName` in
`t1-cx-compiler-opcode-table/opcode-lifecycle.go`. `opcodeTableBuild` in
`t2-cx-compiler-syntax-tree-to-compiled-program/opcode-table.go` calls it for every opcode at every load,
and each call searches a list from its start. The smallest fix is to build this table once for each process.

### The server keeps memory after all environments are removed

It is not a leak. After a garbage collection the server has 2 to 3 MB of objects, the same as at its
start. In 32 rounds with 64 environments for each of 3 endings, the objects grew from 1.1 to 1.4 MB. A
profile of every object shows that these are the goroutine and thread records that Go keeps for reuse.

The memory comes from the heap of the programs. `CxIrVirtualMachineMakeFof` takes 64 MB for each run of a
program that uses the heap. After only the programs that compute, the server has 85 MB. After only
those that use files, it has 1168 MB. In a new process the untouched part of the 64 MB costs nothing. In the server
Go reuses the memory and sets all of it to zero, which makes it real.

Nothing makes Go return it at once. In one run 1079 MB of dead objects stayed because Go starts the next
collection only at 1207 MB. Without new work, Go collects after 2 minutes and then returns pages
slowly. 5 minutes after the removal the server still had between 22 and 1006 MB. The memory ends higher than
while the endless programs run, as those use no heap. A second round with 512 environments
reached 1218 MB, and 16 rounds with 64 environments stayed between 1063 and 1393 MB, so it does not
grow without end.

The smallest fix is that the server calls `debug.FreeOSMemory` when the last run has ended. It costs one
collection. A better fix is to take the heap of a run from the operating system and to give it back at the end.
This benchmark tried neither.

### One agent for each environment uses memory with the square of the count

`cxAbiHostServerStateConnectionServe` and `cxAbiHostServerStateConnectionAdd` make two channels with
64 places and one more for each environment of the whole server. With 4096 environments the connections need
356 MB, with 1024 only 30 MB. The fix is a limit of environments for each agent, which the channels then use.
`cxAbiHostServerStateAgentIndexFind` also compares the key with all keys, so one connect needs 0.91 ms with
4096 agents and 0.28 ms with 256.

### A program that waits uses a whole thread

The clock of an environment is not a real one. `clockWaitStop` finds no time left to wait and goes
on at once. So a program that only waits runs without end, and it is one of the programs that delay all others. In
ways B and C the same program sleeps. The designer of the server must decide whether a wait there takes real time.

### The server compiles programs that it must stop

The server needs 13.0 seconds to end after an interrupt when 4096 loads wait, and 1.1 seconds when 256 wait.
`SourceFilesExecuteFon` waits for the lock and compiles without a look at
`SourceFilesExecuteOptionsStopContext`. The smallest fix is to check the context right after the lock. It costs a
few lines.

### One program at a time looks slower in the server

The same program needs 61 ms in a quiet computer, and 28.6 ms when any other program keeps one
thread busy. Go moves the program between threads, so Linux sees no busy thread and keeps the clock of the processor low. The
highest clock was 2.9 GHz in the median of the first case and 3.8 GHz in the second. The computer causes the
difference and not the server. So do not compare the results with 1 start at once between ways A and B.

### Processes use fewer than 8 MB each with 2048 of them

Linux gives a new process memory in pages of 2 MB when it has enough free memory. With 256
processes these are 7.0 MB of each, and with 2048 only 4.4 MB. So much of the memory of
a process is rounding.

## Is the teardown clean?

The benchmark used 64 environments. It ran 32 rounds for each ending and 8 rounds for each interrupt.

| item | A: remove | A: remove while programs run | A: connection breaks | A: interrupt |
|---|---|---|---|---|
| no process or zombie left | yes | yes | yes | yes |
| no goroutine left | yes, 7 before and after | yes, 7 | yes, 7 | process ended |
| no thread left | no, 13 before and 15 after | no, 16 after | no, 16 after | yes |
| no open file or socket left | yes, 7 and 2 before and after | yes | yes | yes, the port is closed |
| no file in the temporary folder | yes | yes | yes | yes |
| old gids give error 19 | yes | yes | yes | process ended |
| a reused index has the next generation | yes | yes | yes | process ended |
| memory returned at once | no, see above | no | no | yes |

Go keeps the threads for reuse. They do not grow with the rounds.

| item | B: end, SIGTERM | B: SIGKILL | C: end, SIGTERM | C: SIGKILL |
|---|---|---|---|---|
| no process, zombie, thread or open file left | yes | yes | yes | yes |
| no namespace, mount or control group left | none made | none made | yes | yes |
| no file left in the working folder | yes | no | yes | yes |
| memory returned at once | yes | yes | yes, after 10 seconds | yes, after 10 seconds |

- When SIGKILL ended 64 processes that wrote files, 13 to 36 of their files and folders stayed. No function can clean up
  after this signal. The one who starts the process must remove the folder, and the benchmark does. In a
  container the folder is in memory and goes with it.
- After 2048 containers the kernel needs up to 10 seconds to return 0.4 GB. It then keeps 23 to 35 MB more of its own objects
  than before, for at least 5 minutes. The available memory is the same as before.

`TestIntegrationServerTeardownGoroutinesAndGids` in
`t3-cx-terminal-program-cx-command-line` checks the goroutines, the gids and the generations in every test run.

## How to run it

    make build
    go test -c -o bin/host-environment-count.test ./tests/benchmarks/host-environment-count
    bin/host-environment-count.test measure --results /path/of/results
    bin/host-environment-count.test tables /path/of/results 1,16,256,4096

It needs Linux, `bwrap` for way C, and a control group of its own, as `systemd-run` makes it. A
complete run takes about 6 hours. `--ways` and `--counts` select a part. The ways that look for causes run
only when `--ways` names them, such as `server-memory-over-time`, `server-commands` and `server-teardown`, with
`--profile` for those of the server.

[results/causes](results/causes) has the numbers of the sections about memory, commands, causes and
teardown. It does not hold the profiles and traces.

## Not measured

- This benchmark did not measure Docker, containerd or any other container program.
- No container had a network, a filter of system calls or a memory limit of its own.
- It ran on one computer with 8 threads. The waits depend on the number of threads.
- No program of way A waits without using the processor, as the server has no such wait.
- Nobody has built or measured the fixes in this text.
