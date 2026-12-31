package main

import (
	"os/exec"
	"strings"
	"testing"
)

// coreImportsAllowed are the packages of this module the core without a
// system library may import. Every other import must be of the Go standard
// library, so no parser, no system library and no outside module can enter
// the core.
var coreImportsAllowed = map[string]bool{
	"t0-cx-runtime-invariant-asserts":                                                                     true,
	"t0-cx-operating-system-access-files-with-call-log":                                                   true,
	"t0-cx-compiler-built-in-package-names":                                                               true,
	"t0-cx-runtime-value-types-in-memory":                                                                 true,
	"t0-cx-runtime-program-terminal":                                                                      true,
	"t0-cx-runtime-program-output-writer":                                                                 true,
	"t0-cx-runtime-commands-program-sends-to-host":                                                        true,
	"t0-cx-runtime-file-system-go-module/t0-cx-runtime-validated-host-paths":                              true,
	"t0-cx-runtime-cipher-hash-states-in-use":                                                             true,
	"t1-cx-compiler-opcode-table":                                                                         true,
	"t1-cx-runtime-trace-of-commands-program-sends-to-host":                                               true,
	"t0-cx-runtime-abi-between-program-and-host":                                                          true,
	"t2-cx-operating-system-access-abi-command-executor":                                                  true,
	"t2-cx-built-in-package-cx-host-abi-opcodes":                                                          true,
	"t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system":                               true,
	"t0-cx-runtime-file-system-go-module/t2-cx-operating-system-access-file-system-on-disk-or-in-browser": true,
	"t1-cx-compiler-type-table-for-reflection":                                                            true,
	"t1-cx-compiler-program-names-stored-once":                                                            true,
	"t1-cx-runtime-program-state-outside-memory":                                                          true,
	"t1-cx-runtime-file-command-executor":                                                                 true,
	"t2-cx-runtime-compiled-program":                                                                      true,
	"t1-cx-compiler-program-syntax-tree":                                                                  true,
	"t2-cx-runtime-compiled-program-virtual-machine":                                                      true,
	"t2-cx-compiler-syntax-tree-to-compiled-program":                                                      true,
	"t2-cx-built-in-package-compiler-opcodes":                                                             true,
	"t2-cx-built-in-package-cxir-opcodes":                                                                 true,
	"t2-cx-built-in-package-meta-opcodes":                                                                 true,
	"t2-cx-runtime-syntax-tree-interpreter":                                                               true,
	"t2-cx-runtime-language-opcodes":                                                                      true,
	"t2-cx-runtime-program-error-printer":                                                                 true,
	"t2-cx-built-in-package-reflect-opcodes":                                                              true,
	"t2-cx-built-in-package-regexp-opcodes":                                                               true,
	"t2-cx-built-in-package-serialize-opcodes":                                                            true,
	"t2-cx-built-in-package-registration-of-minimum-packages":                                             true,
	"t3-cx-terminal-program-virtual-machine-or-interpreter-choice":                                        true,
	"t3-cx-terminal-program-serialized-program-runner":                                                    true,
}

// coreStandardDenied are packages of the Go standard library the core must not
// import, as they reach files, processes or the network. A system library
// brings them in.
var coreStandardDenied = map[string]bool{"net": true, "os/exec": true, "net/http": true, "net/rpc": true, "crypto/tls": true}

// coreLibraryImports are the packages of this module each system library
// adds to the core, by its build tag.
var coreLibraryImports = map[string][]string{
	"cxcorelibraryfile":   {"t1-cx-operating-system-access-cpu-and-memory-profile-files", "t2-cx-built-in-package-os-file-and-osproc-opcodes"},
	"cxcorelibrarynet":    {"t1-cx-runtime-program-network-sockets", "t2-cx-built-in-package-net-opcodes"},
	"cxcorelibraryosproc": {"t1-cx-operating-system-access-cpu-and-memory-profile-files", "t2-cx-built-in-package-os-file-and-osproc-opcodes"},
}

// TestIntegrationCoreImports fails when the transitive imports of the core, with the
// default and the ptr64 tags, include a package outside the Go standard
// library and coreImportsAllowed, or a package of coreStandardDenied. With the
// tag of a system library the core may import its coreLibraryImports and
// the standard library it needs.
func TestIntegrationCoreImports(t *testing.T) {
	const module = "github.com/skycoin/skycoin-cx/"
	for _, tags := range []string{"", "ptr64", "cxcorelibraryfile", "cxcorelibrarynet", "cxcorelibraryosproc ptr64", "cxcorelibraryfile cxcorelibrarynet cxcorelibraryosproc"} {
		allowed := map[string]bool{}
		library := false
		for _, tag := range strings.Fields(tags) {
			for _, name := range coreLibraryImports[tag] {
				allowed[name], library = true, true
			}
		}
		out, err := exec.Command("go", "list", "-deps", "-tags", "cxcore "+tags, "-f", "{{.Standard}} {{.ImportPath}}", ".").CombinedOutput()
		if err != nil {
			t.Fatalf("go list -tags %q: %v\n%s", tags, err, out)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			standard, path, _ := strings.Cut(line, " ")
			if standard == "true" {
				if coreStandardDenied[path] && !library {
					t.Errorf("tags %q: the core imports %s, which only a system library may bring in", tags, path)
				}
				continue
			}
			if name, found := strings.CutPrefix(path, module); !found || !coreImportsAllowed[name] && !allowed[name] {
				t.Errorf("tags %q: the core imports %s, which is outside the standard library and the allowed packages", tags, path)
			}
		}
	}
}
