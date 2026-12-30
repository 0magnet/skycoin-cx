# Test scripts

Each script builds or runs cx and compares the results. make runs them from the
top folder.

| script | what it checks | list | make command |
|---|---|---|---|
| [cxshell-wasm-and-native-compare-test.sh](cxshell-wasm-and-native-compare-test.sh) | the cx shell gives the same output in cx.wasm and in native cx | none | `make test-wasm` |
| [release-build-reproducible-test.sh](release-build-reproducible-test.sh) | two release builds give the same binaries | none | `make check-release-build-reproducible` |
| [wasm-and-native-output-compare-test.sh](wasm-and-native-output-compare-test.sh) | each test program gives the same output and exit code in cx.wasm and in native cx | none | `make test-wasm` |
| [wasm-localstorage-files-test.sh](wasm-localstorage-files-test.sh) | cx.wasm keeps files in localstorage as native cx keeps them on disk | none | `make test-wasm` |

The cx shell runs `cxshell-wasm-and-native-compare-test.sh`, not sh.
