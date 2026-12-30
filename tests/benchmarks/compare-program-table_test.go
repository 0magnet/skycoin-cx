// Package benchmarks holds the Go versions of the compare/ programs, the
// reference the CX programs are timed against.
package benchmarks

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	compareFnvOffset = 14695981039346656037
	compareFnvPrime  = 1099511628211
)

func compareFnv(hash uint64, mixedInteger uint64) uint64 {
	return (hash ^ mixedInteger) * compareFnvPrime
}

// BenchmarkName is the name of a benchmark, the base name of its .cx file
// in benchmarks.
type BenchmarkName string

// comparePrograms maps each benchmark name to its Go version, which returns
// the hash and whether every result matched the math.
var comparePrograms = map[BenchmarkName]func() (uint64, bool){
	"ackermann":       compareAckermann,
	"array":           compareArray,
	"count":           compareCount,
	"digitalroot":     compareDigitalRoot,
	"factorialiter":   compareFactorialIter,
	"factorialrec":    compareFactorialRec,
	"fib":             compareFib,
	"henonf32":        compareHenonF32,
	"henonf64":        compareHenonF64,
	"memtest":         compareMemtest,
	"primes":          comparePrimes,
	"struct":          compareStruct,
	"structs":         compareStructs,
	"structserialize": compareStructSerialize,
}

// TestMain runs one benchmark when its name is the only argument, as
// compare/run.sh does. It prints the FNV-1a hash of the results and the pass
// line, as the CX programs do. The name list prints the names.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && !strings.HasPrefix(os.Args[1], "-") {
		os.Exit(compareProgramRun(os.Args[1]))
	}
	os.Exit(m.Run())
}

func compareProgramRun(programName string) int {
	if programName == "list" {
		for _, listedName := range slices.Sorted(maps.Keys(comparePrograms)) {
			fmt.Println(listedName)
		}
		return 0
	}
	program, found := comparePrograms[BenchmarkName(programName)]
	if !found {
		fmt.Fprintln(os.Stderr, "no benchmark", programName)
		return 2
	}
	hash, pass := program()
	fmt.Println(hash)
	if !pass {
		fmt.Println(programName, "FAIL")
		return 1
	}
	fmt.Println(programName, "pass")
	return 0
}
