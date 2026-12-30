# CX optimizations

Each optimization of the CX compiler and runtime has a numbered text file in
[llvm-compiler-optimization-specifications/](llvm-compiler-optimization-specifications). A file gives the place in the code, the
problem, the change, its status (proposed, decided, built) with the decision
number, and the measurement behind it.

| # | optimization | status |
|---|---|---|
| 0001 | [TinyGo wasm build without a scheduler](llvm-compiler-optimization-specifications/0001-wasm-scheduler-none.txt) | built in #615 |
| 0002 | [Return a single result as a plain value](llvm-compiler-optimization-specifications/0002-single-result-plain-value.txt) | built in #616 |
| 0003 | [Pass the frame pointer only to functions that need it](llvm-compiler-optimization-specifications/0003-frame-pointer-only-when-needed.txt) | built in #616 |
| 0004 | [Call depth only for recursive functions](llvm-compiler-optimization-specifications/0004-call-depth-only-for-recursion.txt) | built in #625, D144 |
| 0005 | [Arrays as locals and one LLVM global per CX global](llvm-compiler-optimization-specifications/0005-arrays-and-globals-out-of-cx-mem.txt) | built in #617 |
| 0006 | [Power of two sizes for one instruction bound checks, fast and slow path](llvm-compiler-optimization-specifications/0006-power-of-two-sizes.txt) | index check built in #614, D146 |
| 0007 | [Index check as one unsigned compare, the slow path](llvm-compiler-optimization-specifications/0007-unsigned-single-compare-bounds.txt) | built in #614 |

The measurements come from hand edits of the IR that `cx build --target=llvm`
writes, rebuilt with clang -O2 and timed with perf stat on an x86-64 desktop,
two code layouts per variant. They show what a change can gain. A file moves
to built when the compiler makes the change and its PR has the numbers.

A new optimization takes the next number: `NNNN-short-name.txt`.
