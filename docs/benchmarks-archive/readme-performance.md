# README.md Performance, archived

This is the Performance section of README.md as it stood until 2026-12-08.
The table was measured on 2026-11-26 at commit 25bd6e99 (#597), and the
text around it is from 322b0539 (#605, 2026-11-27). It names no machine.
It shows the vm only, and the vm has changed since (#614, #635). It is
kept as a record, not as a current number. The current numbers are in the
Performance section of README.md.

---

`t0-cx-tools-benchmarks/compare` holds twelve long benchmarks, each in CX and
pure Go with the same algorithm, and each prints a hash of its results that
`TestFunctionalCompareExpected` derives from the math. `make bench-compare` times them
and needs taskset and, for the native column, clang. The same programs in C,
Lua, Python and more, native and in wasm, are timed by
[github.com/skycoin/cx-bench](https://github.com/skycoin/cx-bench). It is not
part of `make check`. The numbers below are in milliseconds with the start up
time taken off, the median of 3 runs pinned to one core.

| benchmark | cx vm | Go |
|---|---:|---:|
| count | 838 | 18.0 |
| fib | 1186 | 35.8 |
| array | 857 | 6.9 |
| struct | 974 | 6.6 |
| memtest | 1396 | 26.4 |
| primes | 792 | 66.4 |
| ackermann | 957 | 71.8 |
| digitalroot | 969 | 20.2 |
| factorialiter | 982 | 19.0 |
| factorialrec | 966 | 15.3 |
| structs | 939 | 15.6 |
| structserialize | 974 | 7.7 |
