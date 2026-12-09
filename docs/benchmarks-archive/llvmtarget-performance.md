# docs/LlvmTarget.md Performance table, archived

This is the first table of the Performance section of docs/LlvmTarget.md
as it stood until 2026-12-08. It was measured on 2026-11-25 at commit
92345749 (#551). The vm and the native form have changed since. It is
kept as a record, not as a current number. The current numbers are in the
Performance section of README.md.

---

`make bench-compare` times the native form as `cx-native`. On one core of an
x86-64 desktop with clang 23.1.4, net milliseconds, the median of 5 runs:

| benchmark | cx old loop | cx vm | cx native | C -O2 | native over C |
|---|---:|---:|---:|---:|---:|
| count | 19631 | 819 | 0 (folded) | 0.1 (folded) | - |
| fib | 13442 | 1102 | 28.2 | 23.9 | 1.2 |
| array | 10844 | 862 | 6.6 | 4.9 | 1.3 |
| struct | 10540 | 951 | 2.4 | 2.0 | 1.2 |
| memtest | 24034 | 1738 | 9.8 | 15.8 | 0.6 |
| primes | 12066 | 740 | 55.5 | 57.3 | 1.0 |
