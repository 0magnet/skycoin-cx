package cx

import (
	"math/rand/v2"
	"path/filepath"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

const clockRandomOldOpcodeSource = `package main

import "sys/time"

func main() {
	printf("%d %d\n", time.ClockWallReadNanosecondsSince1970(), time.ClockWallReadMillisecondsSince1970())
	printf("%d %d %d %d\n", i8.rand(1B, 100B), i32.rand(-1000, 1000), i64.rand(0L, 1000000L), ui64.rand())
	f64.print(f64.rand())
}
`

// time.ClockWallReadNanosecondsSince1970, time.ClockWallReadMillisecondsSince1970 and the rand opcodes take what the host
// outputs, so a replay prints the same times and numbers on either loop.
func TestIntegrationClockRandomOpcodesReplayEqual(t *testing.T) {
	path := hostAbiProgramWrite(t, clockRandomOldOpcodeSource)
	for _, executor := range []string{"old", "vm"} {
		outputFilePath := filepath.Join(t.TempDir(), "run.cxabi")
		firstRun, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=clock,random", "--executor="+executor, "--host-abi-record="+outputFilePath)
		if code != valuetypes.CXSuccess {
			t.Fatalf("%s: exit %d\n%s", executor, code, firstRun)
		}
		for _, replayExecutor := range []string{"old", "vm"} {
			replayed, code := hostAbiFileRun(t, t.TempDir(), path, "--enable=clock,random", "--executor="+replayExecutor, "--host-abi-replay="+outputFilePath)
			if replayed != firstRun || code != valuetypes.CXSuccess {
				t.Errorf("first run on %s, replayed on %s: exit %d and\n%s, want\n%s", executor, replayExecutor, code, replayed, firstRun)
			}
		}
	}
}

// A host with a seed gives the same numbers on every run and needs no
// --enable=random.
func TestFunctionalRandomSeededHost(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	const source = "package main\n\nfunc main() {\n\tprintf(\"%d %d\\n\", i32.rand(0, 1000000), ui64.rand())\n}\n"
	var outputs []string
	for _, seed := range []byte{1, 1, 2} {
		compileRunSources(t, compileState, []string{"seeded.cx"}, []string{source})
		prgrm := compileState.CxCompileStateAst
		prgrm.ProgramRun.CxIrRunRandomSeeded = true
		prgrm.ProgramRun.CxIrRunCxAbiHost = cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, rand.NewChaCha8([32]byte{seed}).Uint64)
		outputs = append(outputs, captureStdout(t, func() {
			if code := programrun.ExecutorRun(prgrm, programrun.ExecutorAuto, nil); code != valuetypes.CXSuccess {
				t.Errorf("seed %d: exit %d", seed, code)
			}
		}))
	}
	if outputs[0] != outputs[1] || outputs[0] == outputs[2] {
		t.Errorf("seeds 1, 1 and 2 give %q", outputs)
	}
}

// Both loops make the same numbers of every type from the same seed, also for
// operands in an array and through a pointer, an empty range and the full range.
func TestFunctionalRandomBothLoopsEqual(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	initProgram(compileState)
	const source = `package main

func main() {
	var numbers [3]i64
	var small [2]i8
	var pointer *i32
	var number i32
	var i i32
	pointer = &number
	numbers[1] = -5L
	numbers[2] = 9L
	for i = 0; i < 200; i++ {
		numbers[0] = i64.rand(numbers[i % 2 + 1], numbers[2] + 1L)
		small[i % 2] = i8.rand(-128B, 127B)
		*pointer = i32.rand(-2147483648, 2147483647)
		printf("%d %d %d %d\n", numbers[0], small[i % 2], number, i16.rand(-3H, 3H))
		printf("%d %d %d %d\n", ui8.rand(), ui16.rand(), ui32.rand(), ui64.rand())
		f32.print(f32.rand())
		f64.print(f64.rand())
	}
	printf("%d %d\n", i64.rand(-9223372036854775807L, 9223372036854775807L), i64.rand(4L, 4L))
	printf("%d %d %d\n", i8.rand(5B, 3B), i16.rand(5H, 5H), i32.rand(1, -1))
}
`
	var outputs []string
	for _, executor := range []ast.CompileTargetExecutorName{programrun.ExecutorOld, programrun.ExecutorVm} {
		compileRunSources(t, compileState, []string{"random-loops.cx"}, []string{source})
		prgrm := compileState.CxCompileStateAst
		prgrm.ProgramRun.CxIrRunRandomSeeded = true
		prgrm.ProgramRun.CxIrRunCxAbiHost = cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, rand.NewChaCha8([32]byte{7}).Uint64)
		outputs = append(outputs, captureStdout(t, func() {
			if code := programrun.ExecutorRun(prgrm, executor, nil); code != valuetypes.CXSuccess {
				t.Errorf("%s: exit %d", executor, code)
			}
		}))
	}
	if outputs[0] != outputs[1] || len(outputs[0]) < 200*20 {
		t.Errorf("the old loop gives\n%.300s\nand vm\n%.300s", outputs[0], outputs[1])
	}
}
