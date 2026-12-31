package cx

import (
	"fmt"
	"runtime/debug"
	"strings"
	"testing"

	digest "github.com/skycoin/skycoin-cx/t0-cx-runtime-hash-blake3-256"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
	"github.com/skycoin/skycoin/src/cipher"
)

// runCipherCallCount is the number of library calls each cipher program makes.
const runCipherCallCount = 100

// The key, signature and digest of tests/test-cipher-library.cx, a signature
// made by cipher.SignHash of Skycoin over the digest of "abc".
const (
	runCipherPubKeyHex    = "02f382589c67fbac7065b5eff66f35c30bc73e385ffeab46326ec1a930b10d1c53"
	runCipherSignatureHex = "b70e75dd813b465a5e7047b63f442dd96f48f58ceff7b3dd27425e79686398070ec2a9d61c512d103d52ebc4937e1e726a657adefd82734a0ae11f310465eed801"
)

// runCipherBytesLiteral returns a CX []ui8 literal of data.
func runCipherBytesLiteral(data []byte) string {
	elements := make([]string, len(data))
	for i, element := range data {
		elements[i] = fmt.Sprintf("%dUB", element)
	}
	return "[]ui8{" + strings.Join(elements, ", ") + "}"
}

// runCipherHashSource hashes size bytes runCipherCallCount times.
func runCipherHashSource(size int) string {
	return fmt.Sprintf(`package main

import "sys/cipher"
import "sys/string"

func main() {
	var data []ui8 = string.ConvertStringToBytes("%s")
	var digest []ui8
	var i i32
	for i = 0; i < %d; i++ {
		digest = cipher.Blake3ComputeDigestOfBytes(data)
	}
	test(len(digest) > 0, true, "a digest")
}
`, strings.Repeat("a", size), runCipherCallCount)
}

// runCipherHashStateSource writes size bytes to one state runCipherCallCount
// times and sums it once.
func runCipherHashStateSource(size int) string {
	return fmt.Sprintf(`package main

import "sys/cipher"
import "sys/string"

func main() {
	var data []ui8 = string.ConvertStringToBytes("%s")
	var i i32
	var state i32 = cipher.Blake3HashStateCreate()
	for i = 0; i < %d; i++ {
		cipher.Blake3HashStateAppendBytes(state, data)
	}
	var digest []ui8 = cipher.Blake3HashStateComputeDigest(state)
	cipher.Blake3HashStateRelease(state)
	test(len(digest) > 0, true, "a digest")
}
`, strings.Repeat("a", size), runCipherCallCount)
}

// runCipherVerifySource verifies the Skycoin signature runCipherCallCount
// times.
func runCipherVerifySource(tb testing.TB) string {
	pubKey := cipher.MustPubKeyFromHex(runCipherPubKeyHex)
	signature := cipher.MustSigFromHex(runCipherSignatureHex)
	return fmt.Sprintf(`package main

import "sys/cipher"
import "sys/string"

func main() {
	var pubKey []ui8 = %s
	var signature []ui8 = %s
	var digest []ui8 = cipher.Blake3ComputeDigestOfBytes(string.ConvertStringToBytes("abc"))
	var valid bool
	var i i32
	for i = 0; i < %d; i++ {
		valid = cipher.Secp256k1SignatureVerify(digest, signature, pubKey)
	}
	test(valid, true, "the signature verifies")
}
`, runCipherBytesLiteral(pubKey[:]), runCipherBytesLiteral(signature[:]), runCipherCallCount)
}

// runCipherPrograms are the programs of TestFunctionalRunCipherAllocs and
// BenchmarkRunCipher. LoopWithoutCalls is the loop of Blake3ComputeDigestOfBytes-64 with
// the call left out, the time per call that is not the library.
func runCipherPrograms(tb testing.TB) []runBenchProgram {
	return []runBenchProgram{
		{"LoopWithoutCalls", strings.Replace(runCipherHashSource(64), "digest = cipher.Blake3ComputeDigestOfBytes(data)", "digest = data", 1), 0},
		{"Blake3ComputeDigestOfBytes-64", runCipherHashSource(64), 0},
		{"Blake3ComputeDigestOfBytes-1024", runCipherHashSource(1024), 0},
		{"Sha256ComputeDigestOfBytes-64", strings.Replace(runCipherHashSource(64), "cipher.Blake3ComputeDigestOfBytes(data)", "cipher.Sha256ComputeDigestOfBytes(data)", 1), 0},
		{"HashStateWrite-1024", runCipherHashStateSource(1024), 0},
		{"SignatureVerify", runCipherVerifySource(tb), 0},
	}
}

// runCipherCompile compiles p with the cipher library enabled and prepares
// it to run.
func runCipherCompile(tb testing.TB, compileState *astbuild.CxCompileState, p runBenchProgram) *ast.CXProgram {
	compileRunProgram(tb, compileState, p)
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeCipher] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	interpreter.RunPrepare(compileState.CxCompileStateAst)
	return compileState.CxCompileStateAst
}

// runCipherAllocs returns the allocations of one run of p, each run on its
// own compile as in TestFunctionalRunAllocs.
func runCipherAllocs(t *testing.T, compileState *astbuild.CxCompileState, p runBenchProgram) float64 {
	const runs = 3
	var compiled []*ast.CXProgram
	for i := 0; i <= runs; i++ {
		compiled = append(compiled, runCipherCompile(t, compileState, p))
	}
	next := 0
	return testing.AllocsPerRun(runs, func() {
		if err := interpreter.RunCompiled(compiled[next], 0, nil); err != nil {
			t.Fatal(err)
		}
		next++
	})
}

// TestFunctionalRunCipherAllocs fails when a call of a hash of the cipher library allocates Go
// memory, or a verify allocates more than the Skycoin call it makes (#407,
// #510). The byte slices are views of program memory and the digests go to
// program memory.
func TestFunctionalRunCipherAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	discardStdout(t)

	pubKey := cipher.MustPubKeyFromHex(runCipherPubKeyHex)
	signature := cipher.MustSigFromHex(runCipherSignatureHex)
	digest := cipher.SHA256(digest.CxHashOfBytes([]byte("abc")))
	skycoinVerifyAllocs := testing.AllocsPerRun(10, func() {
		if cipher.VerifyPubKeySignedHash(pubKey, signature, digest) != nil {
			t.Fatal("the Skycoin signature does not verify")
		}
	})

	for _, p := range runCipherPrograms(t) {
		allocs := runCipherAllocs(t, compileState, p)
		want := 0.0
		if p.name == "HashStateWrite-1024" {
			// The hash table of the run and its one hash, made once a run.
			want = 2
		}
		if p.name == "SignatureVerify" {
			// VMALLOC-024: secp256k1-go2 of Skycoin computes with math/big.
			want = skycoinVerifyAllocs * runCipherCallCount
		}
		t.Logf("%s: %.0f allocations per run of %d calls, Skycoin verify %.0f per call", p.name, allocs, runCipherCallCount, skycoinVerifyAllocs)
		if allocs > want {
			t.Errorf("%s: %.0f allocations per run of %d calls, want at most %.0f", p.name, allocs, runCipherCallCount, want)
		}
	}
}

// BenchmarkRunCipher times the cipher library calls in a run of the old
// loop. ns/call and allocs/call divide by the calls of a run, and include
// the loop that makes them.
func BenchmarkRunCipher(b *testing.B) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	for _, p := range runCipherPrograms(b) {
		b.Run(p.name, func(b *testing.B) {
			discardStdout(b)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				prgrm := runCipherCompile(b, compileState, p)
				b.StartTimer()
				if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*runCipherCallCount), "ns/call")
		})
	}
}

const runCipherHashStateVmSource = `package main

import "sys/cipher"

func main() {
	var state i32
	var i i32
	for i = 0; i < 1000; i++ {
		state = cipher.Blake3HashStateCreate()
		cipher.Blake3HashStateRelease(state)
	}
}
`

// TestFunctionalRunVmCipherAllocs fails when the cipher functions with a vm form do not
// lower or allocate on vm (#407, #510).
func TestFunctionalRunVmCipherAllocs(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	initProgram(compileState)
	compileRunProgram(t, compileState, runBenchProgram{name: "cipher", source: runCipherHashStateVmSource})
	compileState.CxCompileStateAst.ProgramLibrariesEnabled[opcodetable.LibraryCodeCipher] = true
	minimumpackages.LibrariesEnabledResolve(compileState.CxCompileStateAst)
	image, _, outside := programrun.ExecutorLower(compileState.CxCompileStateAst)
	if outside != "" {
		t.Fatalf("does not lower: %s", outside)
	}
	machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
	allocs := testing.AllocsPerRun(3, func() {
		machine.CxIrVirtualMachineResetFon()
		if stop := machine.CxIrVirtualMachineFunctionExecuteFon(image.CxIrImageEntryMain, 0); stop != vm.CxIrRunStopCodeReturn {
			t.Fatalf("stop %d", stop)
		}
	})
	if allocs != 0 {
		t.Errorf("%.0f allocations per run, want 0", allocs)
	}
}
