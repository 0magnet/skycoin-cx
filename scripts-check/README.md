# Source checks

Each script reads the source and fails when the source breaks a rule. Run them
with make from the top folder. A list next to a script holds the places that
still break the rule, or the codes that mark them.

| script | what it checks | list | make command |
|---|---|---|---|
| [assert-calls-check.sh](assert-calls-check.sh) | no new code calls an assert that ends the process | [assert-calls-allowed.txt](assert-calls-allowed.txt) | `make check-assert-calls` |
| [core-without-json-check.sh](core-without-json-check.sh) | no core package imports `encoding/json` | none | `make check-core-without-json` |
| [environment-variable-reads-check.sh](environment-variable-reads-check.sh) | no library package reads an environment variable | [environment-variable-reads-allowed.txt](environment-variable-reads-allowed.txt) | `make check-environment-variable-reads` |
| [garbage-collector-access-check.sh](garbage-collector-access-check.sh) | only the allowed packages reach the garbage collector, and each reach has a comment | none | `make check-garbage-collector-access` |
| [go-file-names-check.sh](go-file-names-check.sh) | each Go file is named in lower case words joined by hyphens | none | `make check-go-file-names` |
| [go-file-one-type-check.sh](go-file-one-type-check.sh) | each Go file declares at most one type | [go-file-one-type-allowed.txt](go-file-one-type-allowed.txt) | `make check-go-file-one-type` |
| [go-test-names-check.sh](go-test-names-check.sh) | each Go test name says what class of test it is | [go-test-names-allowed.txt](go-test-names-allowed.txt) | `make check-go-test-names` |
| [init-functions-check.sh](init-functions-check.sh) | no package outside main has `func init()` | none | `make check-init-functions` |
| [interface-embedding-check.sh](interface-embedding-check.sh) | no interface embeds another interface | none | `make check-interface-embedding` |
| [module-dependencies-check.sh](module-dependencies-check.sh) | [docs/dependencies.md](../docs/dependencies.md) lists the modules cx imports, and cx needs no cgo | [module-dependencies-reasons.txt](module-dependencies-reasons.txt) | `make check-module-dependencies` |
| [object-model-check.sh](object-model-check.sh) | the object model files follow [docs/ObjectModel.md](../docs/ObjectModel.md) | none | `make check-object-model` |
| [package-tiers-check.sh](package-tiers-check.sh) | each package imports only lower tiers and allowed layers | none | `make check-package-tiers` |
| [panic-calls-check.sh](panic-calls-check.sh) | no new code calls `panic` | [panic-calls-allowed.txt](panic-calls-allowed.txt) | `make check-panic-calls` |
| [parser-matches-grammar-check.sh](parser-matches-grammar-check.sh) | each parser is what goyacc writes from its `.y` grammar | none | `make check-parser-matches-grammar` |
| [recover-calls-check.sh](recover-calls-check.sh) | no new code calls `recover` | [recover-calls-allowed.txt](recover-calls-allowed.txt) | `make check-recover-calls` |
| [string-operations-in-run-loop-check.sh](string-operations-in-run-loop-check.sh) | each string operation that the old run loop reaches has a STRHOT code | [string-operations-in-run-loop-codes.txt](string-operations-in-run-loop-codes.txt) | `make check-string-operations-in-run-loop` |
| [variable-size-fields-check.sh](variable-size-fields-check.sh) | the old run loop reads no new field of variable size | [variable-size-fields-codes.txt](variable-size-fields-codes.txt) | `make check-variable-size-fields` |
| [vm-loop-inlining-check.sh](vm-loop-inlining-check.sh) | the Go compiler inlines every call in the vm loop | none | `make check-vm-loop-inlining` |

Go programs in the `t0-` folders read these lists.

| program | what it checks | list | make command |
|---|---|---|---|
| `t0-cx-tools-hostseparation` | each use of the host outside the host packages has a HOST code | [host-use-codes.txt](host-use-codes.txt) | `make check-hostseparation` |
| `t0-cx-tools-names` | each name follows [docs/NamingStandard.md](../docs/NamingStandard.md) | [naming-rule-exceptions.txt](naming-rule-exceptions.txt) | `make check-names` |
| `t0-cx-tools-packagestate` | the core, the runtime and the libraries get no new package variable with state | [package-level-variables-allowed.txt](package-level-variables-allowed.txt) | `make check-package-level-variables` |
