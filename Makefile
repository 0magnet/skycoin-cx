.DEFAULT_GOAL := help
.PHONY: records llvm-clang build build-tinygo build-wasm-tinygo build-image-core build-mcu run-mcu flash-mcu release-archives check-release-build-reproducible release-notes lint vulncheck build-gui build-debug build-wasm test-wasm test-race test-fuzz test test-all test-ptr64 test-386 test-go vet vet-gui check-package-tiers check-go-file-names check-go-file-one-type check-go-test-names check-init-functions check-interface-embedding check-core-without-json check-environment-variable-reads check-module-dependencies dependencies check-recover-calls check-panic-calls check-assert-calls check-object-model check-names check-parser-matches-grammar check-vm-loop-inlining check-variable-size-fields check-hostseparation check-hostdefects check-package-level-variables test-gui check build-parser bench-compare clean help

CXEXE := cx
EXE :=
ifeq ($(OS),Windows_NT)
CXEXE := cx.exe
EXE := .exe
endif

# Default build includes cipher, cxos and regexp. Opt out with nocipher,
# nocxos, noregexp. ptr64 switches the VM to 64 bit pointers. netgo and
# osusergo are always on, so net and os/user use their pure Go code and cx
# needs no cgo.
TAGS ?=
override TAGS += netgo osusergo
GUI_TAGS := cxfx

# CORE_LIBRARY_SETS are the system library sets of the cx build cores, one
# core each, cx-core for none and cx-core-file-net for file,net.
CORE_LIBRARY_SETS := none file net osproc file,net file,osproc net,osproc file,net,osproc \
	cipher file,cipher net,cipher osproc,cipher file,net,cipher file,osproc,cipher net,osproc,cipher file,net,osproc,cipher

# The golangci-lint of skycoin/skycoin and skycoin/skywire, and govulncheck.
GOLANGCI_LINT_VERSION := v2.15.0
GOVULNCHECK_VERSION := v1.10.0

# WASM_TESTS are the programs in tests that scripts-test/wasm-and-native-output-compare-test.sh runs on the
# native old loop and on cx.wasm under Node.
WASM_TESTS := issue-665.cx "test-preliminary-strings-a.cx test-preliminary-strings-b.cx" test-preliminary-strings-type.cx test-terminal-screen.cx issue-683-call.cx issue-683-len.cx issue-683-andnot.cx test-const.cx test-const-str.cx "test-const-library.cx test-const-import.cx" test-compile-time-if.cx

# WASM_GO_TESTS are the Go packages whose tests make test-wasm runs as js/wasm
# under Node.
WASM_GO_TESTS := ./t3-cx-terminal-program-compiler-inside-go-program ./t2-cx-built-in-package-shell-script-runner ./t2-cx-built-in-package-registration-of-all-packages ./t0-cx-runtime-commands-program-sends-to-host ./t2-cx-built-in-package-os-file-and-osproc-opcodes ./t2-cx-operating-system-access-abi-command-executor ./t2-cx-operating-system-access-abi-server-for-several-agents

# release-archives writes one archive per RELEASE_PLATFORMS entry, and
# SHA256SUMS, into RELEASE_DIR for the tag VERSION.
VERSION ?=
# RELEASE_TAG_REQUIRED=0 lets make release-archives build a tree that is not a
# clean checkout of the tag VERSION, for the test of the archives.
RELEASE_TAG_REQUIRED ?= 1
RELEASE_DIR ?= bin/release
RELEASE_PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

# GO_RELEASE_TOOLCHAIN is exactly the Go of the go line of go.mod. The release
# builds and check-release-build-reproducible run with it as GOTOOLCHAIN, so every builder
# links the same binaries. A toolchain line equal to the go line is what go mod
# tidy removes, and it would only set the lowest Go anyway.
GO_RELEASE_TOOLCHAIN := go$(shell awk '/^go / { print $$2 }' go.mod)

# CORE_BUILD is recipe shell that builds every cx build core into $$coredir,
# with the file suffix $$exe and the go build flags $$goflags.
CORE_BUILD = for set in $(CORE_LIBRARY_SETS); do \
		suffix=$$(echo "-$$set" | sed "s/^-none$$//; s/,/-/g"); \
		tags=$$(echo "$$set" | sed "s/^none$$//; s/[a-z][a-z]*/cxcorelibrary&/g; s/,/ /g"); \
		echo go build $$goflags -tags=\"$(TAGS) cxcore $$tags\" -o $$coredir/cx-core$$suffix$$exe ./t3-cx-terminal-program-serialized-program-runner; \
		go build $$goflags -tags="$(TAGS) cxcore $$tags" -o $$coredir/cx-core$$suffix$$exe ./t3-cx-terminal-program-serialized-program-runner || exit 1; \
	done

# CORE_ARCHIVE is the core archive that cx embeds with the cxcoresembedded
# tag, written from the cores of one platform (decision D233). It is not
# committed. CX_WITHOUT_CORES, a cx built for the host without the tag, writes it.
CORE_ARCHIVE := t3-cx-terminal-program-cx-command-line/build_cores/build_cores.tar.zst
CX_WITHOUT_CORES := ./bin/cx-without-cores$(EXE)

build: ## Build the cx build cores, cx-core and one per system library set, and cx, which carries them, into ./bin
	go build -tags="$(TAGS)" -o $(CX_WITHOUT_CORES) .
	@coredir=./bin; exe=$(EXE); goflags=-ldflags=-s; $(CORE_BUILD)
	$(CX_WITHOUT_CORES) cores --archive-write $(CORE_ARCHIVE) --runtime-executable-folder ./bin
	go build -tags="$(TAGS) cxcoresembedded" -o ./bin/$(CXEXE) .

release-archives: ## Build the archives of release VERSION (a v tag) for RELEASE_PLATFORMS with cgo off, each with one cx that carries the cores of its platform, cx.wasm, cx-core.wasm, cx-core-image.wasm and the wasm_exec files of Go, and SHA256SUMS, into RELEASE_DIR
	@case "$(VERSION)" in v[0-9]*) ;; *) echo "give the tag, as in make release-archives VERSION=v0.9.0"; exit 1 ;; esac
	@test "$(RELEASE_TAG_REQUIRED)" = 0 || git tag --points-at HEAD | grep -qx "$(VERSION)" || { echo "check out the tag $(VERSION) first, cx takes its version from the tag the go command stamps"; exit 1; }
	@test "$(RELEASE_TAG_REQUIRED)" = 0 || test -z "$$(git status --porcelain)" || { echo "commit or remove the changes first, or the go command stamps the version +dirty"; git status --short; exit 1; }
	rm -rf $(RELEASE_DIR)
	GOOS= GOARCH= go build -tags="$(TAGS)" -o $(CX_WITHOUT_CORES) .
	@set -e; for platform in $(RELEASE_PLATFORMS); do \
		export GOOS=$${platform%/*} GOARCH=$${platform#*/} CGO_ENABLED=0 GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN); \
		exe=; if test $$GOOS = windows; then exe=.exe; fi; \
		name=cx-$(VERSION)-$$GOOS-$$GOARCH; coredir=$(RELEASE_DIR)/cores-$$GOOS-$$GOARCH; goflags="-trimpath -buildvcs=false -mod=readonly -ldflags=-s"; \
		mkdir -p $$coredir $(RELEASE_DIR)/$$name/bin; \
		$(CORE_BUILD); \
		$(CX_WITHOUT_CORES) cores --archive-write $(CORE_ARCHIVE) --runtime-executable-folder $$coredir --platform-operating-system $$GOOS --platform-architecture $$GOARCH; \
		rm -r $$coredir; \
		echo go build -trimpath -ldflags=-s -tags=\"$(TAGS) cxcoresembedded\" -o $(RELEASE_DIR)/$$name/bin/cx$$exe .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS) cxcoresembedded" -o $(RELEASE_DIR)/$$name/bin/cx$$exe .; \
		cp LICENSE README.md CHANGELOG.md $(RELEASE_DIR)/$$name/; \
		if test $$GOOS = windows; then (cd $(RELEASE_DIR) && zip -qr $$name.zip $$name); \
		else tar -C $(RELEASE_DIR) -czf $(RELEASE_DIR)/$$name.tar.gz $$name; fi; \
		rm -r $(RELEASE_DIR)/$$name; \
	done
	@set -e; export GOOS=js GOARCH=wasm CGO_ENABLED=0 GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN); \
		echo go build -trimpath -ldflags=-s -tags=\"$(TAGS)\" -o $(RELEASE_DIR)/cx.wasm .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS)" -o $(RELEASE_DIR)/cx.wasm .; \
		go build -trimpath -ldflags=-s -tags="$(TAGS) cxcore" -o $(RELEASE_DIR)/cx-core.wasm ./t3-cx-terminal-program-serialized-program-runner; \
		go build -trimpath -ldflags=-s -tags="$(TAGS)" -o $(RELEASE_DIR)/cx-core-image.wasm ./t3-cx-terminal-program-compiled-program-runner-for-microcontroller; \
		cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" $(RELEASE_DIR)/
	rm -f $(CORE_ARCHIVE)
	cd $(RELEASE_DIR) && sha256sum cx-* cx.wasm wasm_exec.js wasm_exec_node.js > SHA256SUMS && cat SHA256SUMS

check-release-build-reproducible: ## Build cx and cx-core for RELEASE_PLATFORMS twice with the release flags and GO_RELEASE_TOOLCHAIN, the second time with an empty build cache, and fail when a binary differs
	GOTOOLCHAIN=$(GO_RELEASE_TOOLCHAIN) TAGS="$(TAGS)" ./scripts-test/release-build-reproducible-test.sh $(RELEASE_PLATFORMS)

release-notes: ## Print the release notes of VERSION, its CHANGELOG.md section or else the Unreleased section, without the entries the CHANGELOG.md of the tag PREVIOUS already had
	@echo "The GUI build of cx (the cxfx tag with sys/gl, sys/glfw and sys/gltext) is not included, since it needs cgo. Build it from source with make build-gui. \`cx build --target=llvm\` needs clang on your machine, see docs/LlvmTarget.md."
	@echo
	@mkdir -p bin; if test -n "$(PREVIOUS)"; then git show "$(PREVIOUS):CHANGELOG.md"; fi > bin/release-notes-previous.txt
	@if test -n "$(PREVIOUS)"; then echo "Changes since $(PREVIOUS)."; echo; fi
	@awk -v version="### $(VERSION)" -v previousfile=bin/release-notes-previous.txt ' \
		BEGIN { while ((getline entry < previousfile) > 0) if (entry ~ /^- /) previous[entry] = 1 } \
		/^### / { inversion = ($$0 == version || index($$0, version " ") == 1); inunreleased = ($$0 == "### Unreleased"); next } \
		/^- / && ($$0 in previous) { next } \
		/^#### / { heading = $$0 "\n\n"; next } \
		/^- / { line = heading $$0 "\n"; heading = "" } \
		!/^- / { line = (heading == "" ? $$0 "\n" : "") } \
		inversion { found = found line } \
		inunreleased { unreleased = unreleased line } \
		END { printf "%s", (found != "" ? found : unreleased) }' CHANGELOG.md
	@rm -f bin/release-notes-previous.txt

build-gui: ## Build cx with the cxfx GL/GLFW/OpenAL package (needs cgo and X11/GL headers)
	go build -tags="$(TAGS) $(GUI_TAGS)" -o ./bin/$(CXEXE) .

build-debug: ## Build cx without optimizations
	go build -gcflags="all=-N -l" -tags="$(TAGS)" -o ./bin/$(CXEXE) .

build-wasm: ## Compile check cx for js/wasm with the default tags, as the playground builds it
	GOOS=js GOARCH=wasm go build -tags="$(TAGS)" -o /dev/null .

# FUZZ_TIME is how long test-fuzz runs each target.
FUZZ_TIME ?= 15s

test-fuzz: ## Give the two lexers and the whole compile random source text for FUZZ_TIME each, which must never make them panic
	go test -run=^$$ -fuzz=^FuzzLexer$$ -fuzztime=$(FUZZ_TIME) ./t2-cx-compiler-declarations-parser
	go test -run=^$$ -fuzz=^FuzzLexer$$ -fuzztime=$(FUZZ_TIME) ./t2-cx-compiler-function-bodies-parser
	go test -run=^$$ -fuzz=^FuzzProgramCompile$$ -fuzztime=$(FUZZ_TIME) ./t3-cx-terminal-program-compiler-inside-go-program

# Node 24 can hang when it exits after a wasm program (nodejs/node#64274). go_js_wasm_exec
# takes no flags, so test-wasm calls node itself, with the same stack size.
WASM_NODE_FLAGS := --no-concurrent-sparkplug --no-concurrent-recompilation

test-race: ## Run several runs of one compiled program at the same time under the race detector (needs cgo)
	go test -race -count=1 -run ^TestFunctionalProgramRunsConcurrent$$ ./t3-cx-terminal-program-compiler-inside-go-program

test-wasm: ## Build cx for js/wasm, run the hello world example and the sys/js test under Node and check that the wasm ram disk and localstorage give the file and cx shell results of the native OS backing
	GOOS=js GOARCH=wasm go build -tags="$(TAGS)" -o ./bin/cx.wasm .
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm tests/examples/hello-world.cx | grep -qx "Hello World!"
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=js tests/javascript/test-javascript-library.cx | diff tests/javascript/test-javascript-library.out -
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --executor=old tests/javascript/test-gostd-atoi-range.cx | diff tests/javascript/test-gostd-atoi-range.out -
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --executor=vm tests/javascript/test-gostd-atoi-range.cx | diff tests/javascript/test-gostd-atoi-range.out -
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=clock --executor=old tests/functional/test-host-abi-clock-wait.cx | grep -qx "done"
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=clock --executor=vm tests/functional/test-host-abi-clock-wait.cx | grep -qx "done"
	go build -tags="$(TAGS)" -o ./bin/$(CXEXE) .
	@sandbox=$$(mktemp -d); trap 'rm -rf "$$sandbox"' EXIT; \
	./bin/$(CXEXE) --enable=file --file-system=os --sandbox "$$sandbox" tests/functional/test-file-system-backing.cx > "$$sandbox.os" && \
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm --enable=file tests/functional/test-file-system-backing.cx > "$$sandbox.wasm" && \
	diff "$$sandbox.os" "$$sandbox.wasm" && rm -f "$$sandbox.os" "$$sandbox.wasm"
	@sandbox=$$(mktemp -d); trap 'rm -rf "$$sandbox"' EXIT; \
	./bin/$(CXEXE) shell --file-system=os --sandbox "$$sandbox" scripts-test/cxshell-wasm-and-native-compare-test.sh > "$$sandbox.os" && \
	node $(WASM_NODE_FLAGS) "$$(go env GOROOT)/lib/wasm/wasm_exec_node.js" ./bin/cx.wasm shell scripts-test/cxshell-wasm-and-native-compare-test.sh > "$$sandbox.wasm" && \
	diff "$$sandbox.os" "$$sandbox.wasm" && rm -f "$$sandbox.os" "$$sandbox.wasm"
	./scripts-test/wasm-localstorage-files-test.sh ./bin/$(CXEXE) ./bin/cx.wasm
	./scripts-test/wasm-and-native-output-compare-test.sh $(CURDIR)/bin/$(CXEXE) $(CURDIR)/bin/cx.wasm $(WASM_TESTS)
	GOOS=js GOARCH=wasm go test -tags="$(TAGS)" -exec="node $(WASM_NODE_FLAGS) --stack-size=8192 $$(go env GOROOT)/lib/wasm/wasm_exec_node.js" $(WASM_GO_TESTS)

# The TinyGo targets are opt in, the Go builds stay the default, see
# docs/Microcontrollers.md.
TINYGO ?= tinygo

build-tinygo: ## Build cx and cx-core with TinyGo, ./bin/cx-tinygo and ./bin/cx-core-tinygo (needs tinygo). noasm keeps the amd64 assembly of klauspost/compress, which TinyGo does not link, out of cx
	$(TINYGO) build -tags="$(TAGS) noasm" -o ./bin/cx-tinygo$(EXE) .
	$(TINYGO) build -tags="$(TAGS) cxcore" -o ./bin/cx-core-tinygo$(EXE) ./t3-cx-terminal-program-serialized-program-runner

build-wasm-tinygo: ## Build cx for js/wasm with TinyGo, ./bin/cx-tinygo.wasm, which runs with the wasm_exec.js of TinyGo
	$(TINYGO) build -target=wasm -tags="$(TAGS) noasm" -o ./bin/cx-tinygo.wasm .

# MCU_TARGET is a TinyGo target, MCU_PROGRAM the program build-mcu,
# run-mcu and flash-mcu embed, MCU_STACK the vm stack it gets and MCU_PORT
# the port flash-mcu writes to, found by TinyGo when empty.
MCU_TARGET ?= cortex-m-qemu
MCU_PROGRAM ?= tests/examples/hello-world.cx
MCU_STACK ?= 16K
MCU_PORT ?=

build-image-core: ## Build cx-core-image, which runs the image cx build --target=image writes, with Go
	go build -tags=cxcore -o ./bin/cx-core-image$(EXE) ./t3-cx-terminal-program-compiled-program-runner-for-microcontroller

build-mcu: ## Build MCU_PROGRAM into cx-core-image for the TinyGo target MCU_TARGET, ./bin/cx-mcu-MCU_TARGET.elf
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o t3-cx-terminal-program-compiled-program-runner-for-microcontroller/program.cximage
	$(TINYGO) build -target=$(MCU_TARGET) -tags="cxcore cximageembed" -o ./bin/cx-mcu-$(MCU_TARGET).elf ./t3-cx-terminal-program-compiled-program-runner-for-microcontroller

run-mcu: ## Run MCU_PROGRAM on vm in the emulator of MCU_TARGET: cortex-m-qemu, riscv-qemu, wasip1, esp32 or esp32c3
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o ./bin/mcu.cximage
	CX_MCU_TARGET=$(MCU_TARGET) TINYGO=$(TINYGO) ./t3-cx-terminal-program-compiled-program-runner-for-microcontroller/emulator-run.sh ./bin/mcu.cximage

flash-mcu: ## Flash MCU_PROGRAM in cx-core-image to a board of MCU_TARGET at MCU_PORT, such as xiao-esp32c6
	go build -o ./bin/$(CXEXE) .
	./bin/$(CXEXE) build --target=image -stack-size=$(MCU_STACK) $(MCU_PROGRAM) -o t3-cx-terminal-program-compiled-program-runner-for-microcontroller/program.cximage
	$(TINYGO) flash -target=$(MCU_TARGET) $(if $(MCU_PORT),-port=$(MCU_PORT)) -tags="cxcore cximageembed cximagemarkers" ./t3-cx-terminal-program-compiled-program-runner-for-microcontroller

# CX_PROGRAMS_TEST runs the CX programs of tests/ with the cx of CX_EXECUTION_RECORDS_CX,
# -run ^TestIntegrationCxPrograms$/test-i32.cx selects one of them.
CX_PROGRAMS_TEST := go test -count=1 -timeout 30m -run '^TestIntegrationCxPrograms$$' ./t3-cx-terminal-program-cx-command-line

test: build ## Run the stable CX program tests
	CX_EXECUTION_RECORDS_CX=$(CURDIR)/bin/$(CXEXE) CX_PROGRAM_TEST_SETS=stable,examples $(CX_PROGRAMS_TEST)

test-all: build ## Run all non-GUI CX program tests, including any marked as known issues
	CX_EXECUTION_RECORDS_CX=$(CURDIR)/bin/$(CXEXE) CX_PROGRAM_TEST_SETS=stable,examples,issue $(CX_PROGRAMS_TEST)

test-ptr64: ## Run the stable CX program tests with a ptr64 build
	go build -tags="$(TAGS) ptr64" -o ./bin/cx64$(EXE) .
	CX_EXECUTION_RECORDS_CX=$(CURDIR)/bin/cx64$(EXE) CX_PROGRAM_TEST_SETS=stable,examples $(CX_PROGRAMS_TEST)

test-386: ## Run the stable CX program tests with a GOARCH=386 build, where the Go int is 32 bits as on TinyGo js/wasm and microcontrollers. Runs on linux/amd64 only, which runs 386 binaries natively
	@case "$$(go env GOHOSTOS)/$$(go env GOHOSTARCH)" in linux/amd64) ;; *) echo "test-386: skipped on $$(go env GOHOSTOS)/$$(go env GOHOSTARCH)"; exit 0;; esac; \
	set -e; \
	GOARCH=386 go build -tags="$(TAGS)" -o ./bin/cx386$(EXE) .; \
	GOARCH=386 go test ./t0-cx-runtime-commands-program-sends-to-host; \
	CX_EXECUTION_RECORDS_CX=$(CURDIR)/bin/cx386$(EXE) CX_PROGRAM_TEST_SETS=stable,examples $(CX_PROGRAMS_TEST)

# t3-cx-terminal-program-cx-command-line takes 6 to 9 minutes on the macOS and Windows runners, close to the 10 minute default.
test-go: ## Run the Go tests of the cx module but the CX programs, which make test runs, the t0-cx-runtime-file-system-go-module module and the t3-cx-terminal-program-cx-task-server-go-module module
	go test -timeout 20m -skip '^TestIntegrationCxPrograms$$' ./...
	cd t0-cx-runtime-file-system-go-module && go test -timeout 20m ./...
	cd t3-cx-terminal-program-cx-task-server-go-module && go test -timeout 20m ./...

vet: ## go vet with default and ptr64 tags, and gofmt
	go vet ./...
	cd t0-cx-runtime-file-system-go-module && go vet ./... && GOOS=js GOARCH=wasm go vet ./...
	cd t3-cx-terminal-program-cx-task-server-go-module && go vet ./...
	@files=$$(gofmt -l $$(git ls-files '*.go' | grep -v '^vendor/')); test -z "$$files" || { echo "gofmt -l lists: $$files"; exit 1; }
	go vet -tags ptr64 ./t0-cx-runtime-value-types-in-memory ./t1-cx-compiler-program-syntax-tree

vet-gui: ## go vet with the cxfx tag (needs cgo and X11/GL/OpenAL headers)
	go vet -tags cxfx ./t2-cx-built-in-package-graphics-and-sound-opcodes ./t2-cx-built-in-package-registration-of-all-packages ./t3-cx-terminal-program-cx-command-line

test-gui: ## Run the cxfx Go tests of t2-cx-built-in-package-graphics-and-sound-opcodes, build cx with cxfx and run the gui CX program tests, under xvfb-run when DISPLAY is unset (needs cgo, X11/GL/OpenAL headers and a GL driver)
	go test -tags="$(TAGS) $(GUI_TAGS)" ./t2-cx-built-in-package-graphics-and-sound-opcodes
	go build -tags="$(TAGS) $(GUI_TAGS)" -o ./bin/cx-gui$(EXE) .
	CX_EXECUTION_RECORDS_CX=$(CURDIR)/bin/cx-gui$(EXE) CX_PROGRAM_TEST_SETS=gui $(if $(DISPLAY),,xvfb-run -a) $(CX_PROGRAMS_TEST)

lint: ## golangci-lint with .golangci.yml of the cx module, the t0-cx-runtime-file-system-go-module module and the t3-cx-terminal-program-cx-task-server-go-module module, the version the lint job of CI pins
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c .golangci.yml ./...
	cd t0-cx-runtime-file-system-go-module && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c ../.golangci.yml ./...
	cd t3-cx-terminal-program-cx-task-server-go-module && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run -c ../.golangci.yml --modules-download-mode=readonly ./...

vulncheck: ## govulncheck of the module and the Go standard library
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

llvm-clang: ## Print the clang that cx build --target=llvm and the native form of the execution records use, see docs/LlvmTarget.md
	@command -v "$${CX_CLANG:-clang}" >/dev/null && "$${CX_CLANG:-clang}" --version | head -n 1 || echo "no clang, the native form of the execution records is not run"

# SOURCE_CHECK runs one check of tests/source-checks. go test would keep the last outcome
# without -count=1.
SOURCE_CHECK := go test -count=1 ./tests/source-checks -run

dependencies: ## Write docs/dependencies.md, one line per module outside the standard library that cx or a tool imports
	./scripts-check/module-dependencies-check.sh -w

check-module-dependencies: ## Check the modules, importers, paths and cgo of docs/dependencies.md and that cx links no cgo package
	./scripts-check/module-dependencies-check.sh

check-package-tiers: ## Check the tiers and systems of the package folders and their imports, and that files sit at <folder>/<file>.go
	./scripts-check/package-tiers-check.sh

check-go-file-names: ## Check that every Go file of a tier folder is named in lower case words joined by hyphens
	./scripts-check/go-file-names-check.sh

check-go-file-one-type: ## Check that every Go file of a tier folder declares at most one package level type, see scripts-check/go-file-one-type-allowed.txt
	$(SOURCE_CHECK) '^TestIntegrationGoFileOneType$$'

check-go-test-names: ## Check that every Go test of a tier folder is named TestFunctional, TestIntegration or TestUnreachableAssert, see scripts-check/go-test-names-allowed.txt and docs/Testing.md
	./scripts-check/go-test-names-check.sh

check-init-functions: ## Check that no package outside main has func init()
	./scripts-check/init-functions-check.sh

check-interface-embedding: ## Check that no interface embeds another interface
	$(SOURCE_CHECK) '^TestIntegrationInterfaceEmbedding$$'

check-core-without-json: ## Check that no package but the task server and the file change journal imports encoding/json, see skycoin-cx#509
	./scripts-check/core-without-json-check.sh

check-environment-variable-reads: ## Check that no library package reads the environment, every package but vendor, tests and the terminal programs t3-*
	./scripts-check/environment-variable-reads-check.sh

check-recover-calls: ## Check that no non-vendor code calls recover(, see scripts-check/recover-calls-allowed.txt
	./scripts-check/recover-calls-check.sh

check-panic-calls: ## Check that no code outside tests and vendor calls panic(, see scripts-check/panic-calls-allowed.txt
	./scripts-check/panic-calls-check.sh

check-assert-calls: ## Check that no code outside tests, vendor and the assert package calls an assert, which ends the process, see scripts-check/assert-calls-allowed.txt
	./scripts-check/assert-calls-check.sh

check-object-model: ## Check the object model rules of docs/ObjectModel.md and the type numbers of docs/GidVariants.md
	./scripts-check/object-model-check.sh

check-vm-loop-inlining: ## Check that the vm loop calls nothing, so the Go inliner inlined its memory accessors
	./scripts-check/vm-loop-inlining-check.sh

check-variable-size-fields: ## Check that every open VMSIZE code of scripts-check/variable-size-fields-codes.txt marks a variable size field the old loop reads and that the list only shrinks, see docs/IR.md
	./scripts-check/variable-size-fields-check.sh

check-garbage-collector-access: ## Check that the vm and IR base stay GC free and every other GC reach has a GCREACH comment, see docs/GarbageCollector.md
	./scripts-check/garbage-collector-access-check.sh

check-hostseparation: ## Check that every use of the host outside of the host packages has a HOST code and that the list only shrinks, see docs/HostSeparation.md
	$(SOURCE_CHECK) '^TestIntegrationHostSeparation$$'

check-hostdefects: ## Check that the tables of docs/HostDefects.md agree with scripts-check/host-use-codes.txt, and print the rows to add and to remove
	$(SOURCE_CHECK) '^TestIntegrationHostDefectsDocument$$'

check-package-level-variables: ## Check that the core and the runtime get no new package variable with state, see docs/RunState.md
	$(SOURCE_CHECK) '^TestIntegrationPackageState$$'

check-names: ## Check the Go names against the Naming section of AGENTS.md, see scripts-check/naming-rule-exceptions.txt
	$(SOURCE_CHECK) '^TestIntegrationNames$$'

check: check-package-tiers check-go-file-names check-go-file-one-type check-go-test-names llvm-clang check-init-functions check-interface-embedding check-names check-parser-matches-grammar check-core-without-json check-environment-variable-reads check-module-dependencies check-recover-calls check-panic-calls check-assert-calls check-object-model check-garbage-collector-access check-vm-loop-inlining check-variable-size-fields check-hostseparation check-hostdefects check-package-level-variables vet test-go test test-ptr64 test-386 ## tier, file name, one type per file, init, interface, naming, JSON, environment, recover, panic, assert, object model, opcode table, GC reach, vm loop and HOST checks, vet, Go tests and CX program tests (default, ptr64 and 386)

bench-compare: ## Time the tests/benchmarks/compare programs in cx and Go (needs taskset, and clang for cx native)
	go build -tags="$(TAGS)" -o ./bin/$(CXEXE) .
	go build -tags="$(TAGS) cxopcount" -o ./bin/cx-opcount$(EXE) .
	./tests/benchmarks/compare/run.sh

records: ## Write tests/execution-records.txt from the old loop, see docs/ExecutionRecords.md. Review the diff before committing it
	CX_EXECUTION_RECORDS_WRITE=1 go test -count=1 -run '^TestIntegrationExecutionRecords$$' ./t3-cx-terminal-program-cx-command-line

check-parser-matches-grammar: ## Check that the CX parsers are what make build-parser writes from the .y grammars
	./scripts-check/parser-matches-grammar-check.sh

# A hand-written parser is planned to compare with these and replace goyacc,
# see https://github.com/skycoin/skycoin-cx/issues/795.
build-parser: ## Regenerate the CX parsers from the .y grammars
	mkdir -p bin
	go tool goyacc -o t2-cx-compiler-declarations-parser/partial-parser-yacc.go -v bin/goyacc.output t2-cx-compiler-declarations-parser/cxpartialparsing.y
	go tool goyacc -o t2-cx-compiler-function-bodies-parser/full-parser-yacc.go -v bin/goyacc.output t2-cx-compiler-function-bodies-parser/parsingcompletor.y
	gofmt -w t2-cx-compiler-declarations-parser t2-cx-compiler-function-bodies-parser

clean: ## Remove binaries
	rm -rf ./bin

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-42s\033[0m %s\n", $$1, $$2}'
