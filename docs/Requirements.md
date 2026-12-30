# CX requirements

Requirements set for CX by its lead developer, Synth. Each one is a rule the
language, the compiler, the runtime and the repository must keep. The date is
when the requirement was stated. Where a requirement is in progress, the task
or pull request is named.

## Language

1. **Compile-time if is separate from runtime if.** (2026-12-02) A
   compile-time conditional is its own construct. Its condition is a
   constant expression, and the branch not taken is not compiled. The runtime
   `if` is unchanged. Built as `#if` in skycoin-cx#701, see
   [Compile-time if](../LanguageGuide.md#compile-time-if).
2. **No floating point in chain programs.** (2026-12-01, D194) Chain mode
   refuses every f32 and f64 type and operation at compile time, under chain
   spec version 2.

## Execution environment

3. **CX is a minimal language.** (2026-12-02, T55) Shell, networking, file
   system, graphics, processes, user input and the clock are provided by the
   execution environment, not the language. See [Sandbox.md](Sandbox.md).
4. **One command per host action.** (2026-12-02, T55) Every host action is a
   command run by a provider, so a program can be limited to an allowed subset
   and its run can be recorded and replayed deterministically.
5. **System libraries are separate from utility libraries.** (2026-12-02) The
   libraries that touch the host (networking, file system, GPU and so on) are
   named apart from pure utility libraries, by a prefix such as `sys/`. In
   progress.
6. **The shell is part of the environment, not the host.** (2026-11-29, D172)
   `cxshell` runs inside the process on the environment's file backing, with
   no host processes, network or clock.

The ways to run a host, from a function call to a server, have their own
[requirements](HostRequirements.md).

## Dependencies and builds

7. **Dependencies are packaged locally.** (2026-12-02) A project keeps its
   dependencies with it. There is no global, system wide distribution of CX
   packages. In progress.
8. **No cgo in the core.** (2026-12-02) The compiler, the executor and chain
   mode build without cgo. Only the optional `cxfx` graphics build uses cgo.
   `make check` fails on any cgo package in the default build.
9. **The fiber chain is a separate project.** (2026-12-02, T54) The fiber
   chain node lives in
   [skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber), so CX
   does not depend on the Skycoin daemon, gnet or pex.
10. **Library packages do not read the environment.** (2026-12-02) Only the
    command packages read environment variables. `make check-environment-variable-reads`
    enforces this.
11. **Builds are reproducible.** (2026-12-02) The same commit gives the same
    release binary on any machine. `make check-release-build-reproducible` builds every
    release platform twice and compares hashes.

## Programs and agents

12. **JSON only on the LLM path.** (2026-12-02) JSON is isolated to the
    request and response path of a language model. Internal state, tool
    dispatch, storage and logs use typed records, not JSON. The agents
    support both a JSON and a non-JSON model path. In progress (per agent
    reports).
13. **No strings on the hot path.** (2026-12-02) Function calls, dispatch
    and lookups on a hot path use ids, enums or typed values, not strings.
    String use that remains on a hot path is commented where it occurs.
    In progress.

## Runtime

14. **Checks are done at compile time; nothing is added to the runtime that
    slows it down.** (2026-12-02) The language is minimal and the runtime
    does as little work as possible. Loops and recursion are found by the
    compiler: every cycle of calls is a warning, `--recursion-refuse` makes
    it an error, and a program without one gets its call depth and stack
    size. The native stack guard of the LLVM target is off by default and
    `--llvm-stack-guard` turns it on, see
    [LlvmTarget.md](LlvmTarget.md#recursion-and-the-stack).
    [RuntimeChecks.md](RuntimeChecks.md) lists the checks that remain, with
    their cost and whether compile-time analysis can replace them. In
    progress.

## LLM execution

A program sends a request to an LLM in one of two modes. In the attended mode a
person waits for the answer. In the asynchronous mode nobody waits. The commands of
the asynchronous mode exist, see [CxHostAbiLlm.md](CxHostAbiLlm.md). The LLM
executor that repeats, reschedules and escalates is `llmexecutor-go` in
[skycoin-cx-agents](https://github.com/skycoin/skycoin-cx-agents), and the cx-agent
executor there lists the runs that require attention. Requests run in the host only.
The CX executor, the other place of requirement 16, does not run them yet.
Of the attended mode only the turn failure exists, in the same repository.

15. **Each mode has its own host ABI.** (2026-12-28) The commands of the
    asynchronous mode are separate from those of the attended mode.
16. **The host or the CX executor runs a request.** (2026-12-28) Both places
    are supported.
17. **A turn failure is an event and never changes the context.**
    (2026-12-28) This holds in the attended mode, where the person sees the
    failure. The context has the same bytes before and after it.
18. **The asynchronous mode is time invariant.** (2026-12-28) A program cannot
    see how long an answer took, that it was suspended, or in which order the
    answers arrived.
19. **The asynchronous mode is deterministic.** (2026-12-28) The same answers
    give the same state. A run from the host call log needs no network and no
    clock.
20. **The asynchronous mode is invariant to failure.** (2026-12-28) The program
    does not see a failure that can pass. The LLM executor sends the request
    again with exponential backoff, then reschedules it or escalates it.
21. **An escalation goes to the cx-agent executor.** (2026-12-28) It is an error
    or a thing that requires attention. An error ends the run. A run that
    requires attention stays suspended and goes on from the same state when the
    cause is repaired.
22. **A context that is too long is escalated as an error.** (2026-12-28) A
    program error is escalated in the same way. The request is not repeated and
    the context is not shortened.

The commands follow the rules of [CxHostAbi.md](CxHostAbi.md) and
[NamingStandard.md](NamingStandard.md). The names of the attended mode are a
proposal. The host ABI of the attended mode is `cx-host-abi-llm-attended`, that of
the asynchronous mode is `cx-host-abi-llm-asynchronous`, and neither imports the
other. `cx-host-abi-llm-context` makes the contexts of both.

A program passes a context and gets tokens. It does not see JSON, HTTP or bytes.
The LLM executor makes the request for the server and turns the answer into
tokens.

| host ABI | command | what it does |
|---|---|---|
| attended | `context_decode-start` | takes the gid of a context and returns the gid of the decode |
| attended | `llm-decode_read-decoded-tokens` | waits for the next tokens |
| attended | `decode_stop` | stops the decode |
| asynchronous | `llm-decode-queue_add-llm-context` | takes the gid of a context and returns the gid of the decode |
| asynchronous | `llm-decode_read-decoded-tokens` | returns all tokens of the decode, and the program is suspended until they are there |
| asynchronous | `llm-decode-queue_remove-llm-decode` | removes the decode. Reading its tokens is then always an error, also when they were there already |
