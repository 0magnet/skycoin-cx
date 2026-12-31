# Host separation

## Purpose

CX is to reach the computer it runs on in one place only, the host, through
the commands of the host ABI. The core, the compiler, the runtime and the
libraries then hold no file, socket, clock, random source, terminal, process
or window. This document defines the HOST codes, which mark each place where
that is not so yet, and the check that keeps the list complete.

## Codes

[host-use-codes.txt](../scripts-check/host-use-codes.txt) lists the codes, and
[HostDefects.md](HostDefects.md) explains them. The first lines of the list explain
the columns. A comment above the place names the code:

```go
// VIOLATION HOST-094: T, reads the clock of the host in the executor.
// It needs the new command cx-host-abi.clock-wall_read-nanoseconds.
```

A comment above a function, a field or a variable covers it. A comment above
the package clause covers the whole file. The innermost comment counts.

## The check

`make check-hostseparation` reads the Go source of the systems compiler, runtime,
operating-system-access and built-in-package, and the headers of the C runtime. It reads the
files of every build, also those of the browser, TinyGo and graphics builds.
It finds

- names of Go packages that reach the host, such as `os`, `net`, `syscall`,
  `os/exec`, `math/rand` and the clock of `time`,
- `go` and `select` statements and channels,
- the functions of `math` whose last bit differs by machine,
- packages of CX that hold files, sockets or the terminal, when the core, the
  compiler or the runtime name them.

It fails for a use without a code, for a code whose number of uses grew, and
for a code whose uses fell until the list has the lower number. A fixed code
becomes `removed` and stays in the list. `go test -v -run
TestIntegrationHostSeparation ./tests/source-checks` prints every use with its code.

The files `cx-abi-host-files-in-memory*.go` of `t2-cx-operating-system-access-abi-server-for-several-agents` keep everything in
memory, so the check reads them like a library. It also refuses the imports `os`, `net`, `time`,
`syscall`, `runtime` and `unsafe` there, and every package of CX that is not in tier `t0` or `t1` or that is operating system access.

The check has no types. It does not see a field that holds a host object
behind an interface, a loop over a Go map, or a C function. Such a place has a
code with 0 uses, and the check only makes sure that its comment is there.
The commands are not checked, as they are the caller that picks
the host. Packages of the system `operating-system-access` need no code, as they are the
host itself, and a code in one marks a defect. `make check-package-tiers` refuses an import of one by the
compiler or the runtime.

The compiler reads no file. Its caller gives it the files of an imported
package, the target that `#if` reads and the timers of a profile in
`CxIrStateCompileHost` and `CxIrStateCompileTarget`. The cx command and
`embedding.CxSourcesIntoCxAstCompileFon` fill what is empty with
`compilehost.CompileHostProvide`.
