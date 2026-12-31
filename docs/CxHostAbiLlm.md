# Host ABIs of the LLM

A program passes a context to an LLM and gets tokens. It does not see JSON, HTTP
or bytes. [Requirements.md](Requirements.md) has the reasons, and the rules of
[CxHostAbi.md](CxHostAbi.md) for structs, errors and calls apply here too.

`cx-host-abi-llm-context` makes the contexts. A program fills one in place, as in

    import "sys/cx_host_abi_llm_context"
    import "sys/cx_host_abi_llm_asynchronous"

    global cx_host_abi_llm_context.token_memory
    context, firstTokenOffset, error := cx_host_abi_llm_context.llm_context_create(2L)
    cx_host_abi_llm_context.token_memory[firstTokenOffset] = 72
    cx_host_abi_llm_context.token_memory[firstTokenOffset + 1L] = 105
    decode, error := cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
    count, start, error := cx_host_abi_llm_asynchronous.llm_decode_read_decoded_tokens(decode)

`cx-host-abi-llm-asynchronous` is the asynchronous mode, in which nobody waits for
the output. It takes the gid of a context and uses nothing else of the other host
ABI, so a later store of contexts can replace that one.

## Commands

<!-- table of the commands, compared by the tests of t0-cx-runtime-abi-between-program-and-host -->

| type | command | INPUT | OUTPUT | BYTES | size |
|---|---|---|---|---|---|
| `0x0101` | `cx-host-abi-llm-context.llm-context_create` | 16 `input_llm_context_token_count` | 24 `output_llm_context_gid`, 32 `output_llm_context_first_token_offset_from_token_memory_start` | none | 40 |
| `0x0102` | `cx-host-abi-llm-context.llm-context_remove` | 16 `input_llm_context_gid` | none | none | 24 |
| `0x0111` | `cx-host-abi-llm-asynchronous.llm-decode-queue_add-llm-context` | 16 `input_llm_context_gid` | 24 `output_llm_decode_gid` | none | 32 |
| `0x0112` | `cx-host-abi-llm-asynchronous.llm-decode_read-decoded-tokens` | 16 `input_llm_decode_gid` | 24 `output_llm_decoded_token_count`, 32 `output_llm_decoded_first_token_offset_from_token_memory_start` | none | 40 |
| `0x0113` | `cx-host-abi-llm-asynchronous.llm-decode-queue_remove-llm-decode` | 16 `input_llm_decode_gid` | none | none | 24 |

<!-- end of the table -->

## Tokens

A token is an `i32` number of the tokenizer of the LLM. CX never looks at the
number. The LLM executor of the host says what it means. An executor for a server
that takes and returns only text may use one token for each byte of UTF-8.

`token_memory` holds the tokens of every context and every output that was read,
262144 in total. An offset counts tokens from its start. Each context and each output
takes a multiple of 1024 tokens. The tokens of a new context are 0.

## Commands of a context

- `llm-context_create` gives the error 2 for a count below 1.
- `llm-context_remove` frees it. A decode of the context goes on.

## Commands of the asynchronous mode

- `llm-decode-queue_add-llm-context` starts a decode of the context as it is now and
  returns at once. Later writes to the context do not reach the decode. The queue
  holds 64 decodes that were added and not removed, with or without an output.
- `llm-decode_read-decoded-tokens` returns all tokens of the decode. The run is suspended until
  they are there. A second read gives the same tokens at the same offset.
- `llm-decode-queue_remove-llm-decode` works with or without an output and frees the
  tokens. Every later read of it gives the error 15.

The program cannot see time, that it was suspended, the order in which outputs
arrived, or a failure that passed. The output gets its place in `token_memory` when
the program reads it, not when it arrives, and a full queue does not depend on the
outputs. The same outputs therefore give the same state.

## Errors

| error | meaning |
|---|---|
| 2 | `input_llm_context_token_count` is below 1 |
| 9 | this host has no LLM executor |
| 13 | the gid names no context |
| 14 | no room in `token_memory` |
| 15 | the gid names no decode, or a removed one |
| 16 | the queue is full |

Two errors end the run at `llm-decode_read-decoded-tokens` like a runtime error, and the
program cannot catch them. They are a context that is too long for the LLM (17) and
a request that is not valid (18), such as a number that is no token of the LLM.
The request is not sent again and the context is not shortened.

## Command output file and replay

A [command output file](CxHostAbi.md#command-output-file-and-replay) holds the tokens of each context that was
added and of each output that was read, and no time. A replay needs no LLM, no
network and no clock. An error that ended the run ends the replay in the same way.

## Waiting

The state of the run is `decode-answer-wait` while it is suspended. The command has
not run then. The vm returns to its caller with `CxIrRunStopCodeLlmDecodeWait`, and
`ExecutorRunProgressRunResumeFon` gives the run back too. `CxIrVirtualMachine.CxIrVirtualMachineRunResumeFon` waits and
runs the command. The old loop waits in place. `ProgramStopRequest` ends a wait.

## The LLM executor

`CxAbiLlmDecodeExecutor` in `t0-cx-runtime-abi-between-program-and-host` is what a host gives a run, as
`SourceFilesExecuteOptionsDecodeExecutor` of `SourceFilesExecuteFon`, or as the executor of the `CxAbiHostLlmServer`
of `t3-cx-terminal-program-cx-command-line` in `ProgramHostAbiHost` of a `CXProgram`. Without an
`CxAbiHostLlmServer` every command of these host ABIs gives the error 9. CX has no executor of
its own and knows no server or vendor. The one for servers with an HTTP interface is
`llmexecutor-go` in [skycoin-cx-agents](https://github.com/skycoin/skycoin-cx-agents).
An executor repeats failed requests, keeps its own log with times, and decides which
failure ends the run. The `cx` command has none, so each decode gives the error 9 there.
`cx build` refuses a program that uses these host ABIs.
