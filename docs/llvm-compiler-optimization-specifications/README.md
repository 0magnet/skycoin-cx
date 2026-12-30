# LLVM compiler optimization specifications

Each file describes one change to the CX compiler or runtime: the place in the
code, the problem, the change and the measurement behind it. The measurements
and the way to add a file are in [cx-optimization.md](../cx-optimization.md).

| number | what the change does | status |
|---|---|---|
| [0001](0001-wasm-scheduler-none.txt) | cx build builds wasm with TinyGo without a scheduler | built in #615 |
| [0002](0002-single-result-plain-value.txt) | the CX LLVM compiler returns a single result as a plain value | built in #616 |
| [0003](0003-frame-pointer-only-when-needed.txt) | the CX LLVM compiler passes the frame pointer only to functions that need it | built in #616 |
| [0004](0004-call-depth-only-for-recursion.txt) | the CX LLVM compiler checks the call depth only in recursive functions | built in #625, D144 |
| [0005](0005-arrays-and-globals-out-of-cx-mem.txt) | the CX LLVM compiler makes arrays locals and gives each CX global its own LLVM global | built in #617 |
| [0006](0006-power-of-two-sizes.txt) | the compiler checks a bound with one instruction when the size is a power of two | index check built in #614, the rest not built, D146 |
| [0007](0007-unsigned-single-compare-bounds.txt) | the compiler checks an index with one unsigned compare | built in #614 |
