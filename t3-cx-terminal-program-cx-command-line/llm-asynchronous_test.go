package cx

import (
	"bytes"
	"context"
	"hash/crc32"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	runstate "github.com/skycoin/skycoin-cx/t1-cx-runtime-program-state-outside-memory"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
	cxabihostcommandoutputfile "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-output-replay-file"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// llmHelperSource adds a context of tokenCount tokens from firstToken on.
const llmHelperSource = `package main

import "sys/cx_host_abi_llm_context"
import "sys/cx_host_abi_llm_asynchronous"

func contextMake(tokenCount i64, firstToken i32) (context i64) {
	global cx_host_abi_llm_context.token_memory
	var address i64
	var error i64
	context, address, error = cx_host_abi_llm_context.llm_context_create(tokenCount)
	for index := 0L; index < tokenCount; index++ {
		cx_host_abi_llm_context.token_memory[address + index] = firstToken + i64.i32(index)
	}
}

func decodeOutputPrint(decode i64) {
	global cx_host_abi_llm_context.token_memory
	var count i64
	var address i64
	var error i64
	count, address, error = cx_host_abi_llm_asynchronous.llm_decode_read_decoded_tokens(decode)
	printf("%d at %d, error %d:", count, address, error)
	for index := 0L; index < count; index++ {
		printf(" %d", cx_host_abi_llm_context.token_memory[address + index])
	}
	printf("\n")
}
`

// llmOrderSource reads three outputs in its own order, 2, 0, 1, and one of them again.
const llmOrderSource = llmHelperSource + `
func main() {
	global cx_host_abi_llm_context.token_memory
	var decodes [3]i64
	var error i64
	for index := 0; index < 3; index++ {
		context := contextMake(i32.i64(index) + 2L, 100 * (index + 1))
		decodes[index], error = cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
		error = cx_host_abi_llm_context.llm_context_remove(context)
	}
	decodeOutputPrint(decodes[2])
	decodeOutputPrint(decodes[0])
	cx_host_abi_llm_context.token_memory[0] = 7
	decodeOutputPrint(decodes[1])
	decodeOutputPrint(decodes[2])
}
`

const llmOrderOutput = "5 at 0, error 0: 4 303 302 301 300\n3 at 1024, error 0: 2 101 100\n4 at 2048, error 0: 3 202 201 200\n5 at 0, error 0: 4 303 302 301 300\n"

const llmLibraries = "--enable=cx-host-abi-llm-context,cx-host-abi-llm-asynchronous"

// llmStateRun runs source on one loop and returns its output, the hash of its whole
// memory at the end, and the output file of its commands.
func llmStateRun(t *testing.T, compileState *astbuild.CxCompileState, source string, vmUsed bool, executor cxabi.CxAbiLlmDecodeExecutor) (output string, memoryHash uint32, outputFile string) {
	t.Helper()
	initProgram(compileState)
	compileRunSources(t, compileState, []string{"llm.cx"}, []string{source})
	prgrm := compileState.CxCompileStateAst
	var stdout, firstRun bytes.Buffer
	prgrm.ProgramRun.CxIrRunStdoutWriter = &stdout
	for _, library := range []int{opcodetable.LibraryCodeLlmContext, opcodetable.LibraryCodeLlmAsynchronous} {
		prgrm.ProgramLibrariesEnabled[library] = true
		prgrm.ProgramOperationsEnabled.OpcodeSetLibraryAdd(library)
	}
	writer := cxabihostcommandoutputfile.CxAbiHostCommandOutputFileWriterMakeFof(cxAbiHostLlmServerMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), executor), &firstRun)
	prgrm.ProgramRun.CxIrRunCxAbiHost = writer
	executorName := programrun.ExecutorOld
	if vmUsed {
		executorName = programrun.ExecutorVm
	}
	plan := programrun.ExecutorRunPlanBuild(prgrm, executorName)
	var memory []byte
	if vmUsed {
		machine := vm.CxIrVirtualMachineMakeFof(&plan.ExecutorRunPlanImage, programrun.ExecutorOutputSizeBytes)
		if code := programrun.ExecutorVmRunMachine(prgrm, machine); code != valuetypes.CXSuccess {
			t.Fatalf("exit code %d\n%s", code, stdout.String())
		}
		memory = machine.CxIrVirtualMachineMemory
	} else {
		if code := programrun.ExecutorRunPlanRun(prgrm, &plan, nil); code != valuetypes.CXSuccess {
			t.Fatalf("exit code %d\n%s", code, stdout.String())
		}
		memory = prgrm.Memory
	}
	if err := writer.CxAbiHostCommandOutputFileWriterEndWriteFon(); err != nil {
		t.Fatal(err)
	}
	return stdout.String(), crc32.ChecksumIEEE(memory), firstRun.String()
}

// Outputs in every order give the same output, the same memory and the same output file.
func TestFunctionalLlmOutputOrder(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	var outputFiles []string
	for _, vmUsed := range []bool{false, true} {
		var memoryHashes []uint32
		for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			executor := decodeExecutorScriptedMake(order...)
			output, memoryHash, outputFile := llmStateRun(t, compileState, llmOrderSource, vmUsed, executor)
			if output != llmOrderOutput {
				t.Errorf("vm %t, order %v printed\n%s", vmUsed, order, output)
			}
			memoryHashes, outputFiles = append(memoryHashes, memoryHash), append(outputFiles, outputFile)
			if memoryHashes[0] != memoryHash {
				t.Errorf("vm %t, order %v gives memory %#x, the first order %#x", vmUsed, order, memoryHash, memoryHashes[0])
			}
		}
	}
	for index := range outputFiles {
		if outputFiles[index] != outputFiles[0] {
			t.Errorf("run %d wrote another output file than run 0", index)
		}
	}
}

// llmProgramRun runs the program at path with SourceFilesExecuteFon.
func llmProgramRun(t *testing.T, path string, executor cxabi.CxAbiLlmDecodeExecutor, arguments ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := SourceFilesExecuteFon(append(append([]string{"--sandbox=" + t.TempDir(), llmLibraries}, arguments...), path), SourceFilesExecuteOptions{SourceFilesExecuteOptionsStdoutWriter: &output, SourceFilesExecuteOptionsStderrWriter: &output, SourceFilesExecuteOptionsDecodeExecutor: executor})
	return output.String(), code
}

// A replay has no executor, so it reaches no LLM, and it writes the output again.
func TestIntegrationLlmReplayEqual(t *testing.T) {
	path := hostAbiProgramWrite(t, llmOrderSource)
	for _, executor := range []string{"old", "vm"} {
		outputFile := filepath.Join(t.TempDir(), "run.cxabi")
		if output, code := llmProgramRun(t, path, decodeExecutorScriptedMake(1, 0, 2), "--executor="+executor, "--host-abi-record="+outputFile); code != valuetypes.CXSuccess || output != llmOrderOutput {
			t.Fatalf("%s: exit %d\n%s", executor, code, output)
		}
		for _, replayExecutor := range []string{"old", "vm"} {
			if output, code := llmProgramRun(t, path, nil, "--executor="+replayExecutor, "--host-abi-replay="+outputFile); code != valuetypes.CXSuccess || output != llmOrderOutput {
				t.Errorf("%s of %s: exit %d\n%s", replayExecutor, executor, code, output)
			}
		}
		// A context with another token is another program.
		other := hostAbiProgramWrite(t, strings.ReplaceAll(llmOrderSource, "100 * (index + 1)", "101 * (index + 1)"))
		if output, code := llmProgramRun(t, other, nil, "--executor="+executor, "--host-abi-replay="+outputFile); code != valuetypes.CXRuntimeError || !strings.Contains(output, "llm-decode-queue_add-llm-context, has other inputs than the output file") {
			t.Errorf("%s: another context, exit %d\n%s", executor, code, output)
		}
		content, err := os.ReadFile(outputFile)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outputFile, content[:len(content)-40], 0o600); err != nil {
			t.Fatal(err)
		}
		if output, code := llmProgramRun(t, path, nil, "--host-abi-replay="+outputFile); code != valuetypes.CXCompilationError {
			t.Errorf("%s: a damaged output file, exit %d\n%s", executor, code, output)
		}
	}
}

// A context that is too long and a request that is not valid end the run at the read
// with the same text in the run and in its replay.
func TestIntegrationLlmRunEnds(t *testing.T) {
	path := hostAbiProgramWrite(t, llmHelperSource+`
func main() {
	decode, error := cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(contextMake(3L, 0))
	printf("added %d\n", error)
	decodeOutputPrint(decode)
	printf("not reached\n")
}
`)
	for _, ended := range []struct {
		commandError cxabi.CxAbiCommandStructErrorCode
		want         string
	}{
		{cxabi.CxAbiCommandStructErrorCodeLlmDecodeContextTooLong, "the context of a decode is too long for the LLM"},
		{cxabi.CxAbiCommandStructErrorCodeLlmDecodeRequestInvalid, "the request of a decode is not valid"},
	} {
		var outputs []string
		for _, executor := range []string{"old", "vm"} {
			outputFile := filepath.Join(t.TempDir(), "run.cxabi")
			decodeOutputs := decodeExecutorScriptedMake(0)
			decodeOutputs.decodeExecutorScriptedError = ended.commandError
			output, code := llmProgramRun(t, path, decodeOutputs, "--executor="+executor, "--host-abi-record="+outputFile)
			if code != valuetypes.CXRuntimeError || !strings.HasPrefix(output, "added 0\n") || !strings.Contains(output, ended.want) || strings.Contains(output, "not reached") {
				t.Errorf("%s: exit %d\n%s", executor, code, output)
			}
			replayed, replayedCode := llmProgramRun(t, path, nil, "--executor="+executor, "--host-abi-replay="+outputFile)
			if replayedCode != code || replayed != output {
				t.Errorf("%s: replay exit %d\n%s", executor, replayedCode, replayed)
			}
			outputs = append(outputs, output)
		}
		if outputs[0] != outputs[1] {
			t.Errorf("the loops print\n%s\nand\n%s", outputs[0], outputs[1])
		}
	}
}

// Every error a program can check, on both loops: a removed decode with and without
// an output, a full queue, a full memory and gids that name nothing.
func TestIntegrationLlmErrors(t *testing.T) {
	path := hostAbiProgramWrite(t, llmHelperSource+`
func main() {
	var context i64
	var address i64
	var error i64
	var decode i64
	context = contextMake(2L, 5)
	decode, error = cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
	decodeOutputPrint(decode)
	error = cx_host_abi_llm_asynchronous.llm_decode_queue_remove_llm_decode(decode)
	printf("removed after the output %d\n", error)
	decodeOutputPrint(decode)
	decode, error = cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
	error = cx_host_abi_llm_asynchronous.llm_decode_queue_remove_llm_decode(decode)
	printf("removed before the output %d\n", error)
	decodeOutputPrint(decode)
	error = cx_host_abi_llm_asynchronous.llm_decode_queue_remove_llm_decode(decode)
	printf("removed twice %d\n", error)
	decodeOutputPrint(context)
	added := 0
	for error = 0L; error == 0L; added++ {
		decode, error = cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
	}
	printf("add %d gives %d, error %d\n", added, decode, error)
	error = cx_host_abi_llm_context.llm_context_remove(context)
	printf("context removed %d\n", error)
	decode, error = cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(context)
	printf("removed context added %d\n", error)
	error = cx_host_abi_llm_context.llm_context_remove(context)
	printf("context removed twice %d\n", error)
	context, address, error = cx_host_abi_llm_context.llm_context_create(0L)
	printf("context of 0 tokens %d %d %d\n", context, address, error)
	context, address, error = cx_host_abi_llm_context.llm_context_create(262145L)
	printf("context too large %d\n", error)
	context, address, error = cx_host_abi_llm_context.llm_context_create(262144L)
	printf("context of the whole memory %d\n", error)
	context, address, error = cx_host_abi_llm_context.llm_context_create(1L)
	printf("context after it %d\n", error)
}
`)
	const want = `3 at 1024, error 0: 2 6 5
removed after the output 0
0 at 0, error 15:
removed before the output 0
0 at 0, error 15:
removed twice 15
0 at 0, error 15:
add 65 gives 0, error 16
context removed 0
removed context added 13
context removed twice 13
context of 0 tokens 0 0 2
context too large 14
context of the whole memory 0
context after it 14
`
	for _, executor := range []string{"old", "vm"} {
		outputFile := filepath.Join(t.TempDir(), "run.cxabi")
		decodeOutputs := decodeExecutorScriptedMake(0)
		if output, code := llmProgramRun(t, path, decodeOutputs, "--executor="+executor, "--host-abi-record="+outputFile); code != valuetypes.CXSuccess || output != want {
			t.Errorf("%s: exit %d\n%s", executor, code, output)
		}
		if decodeOutputs.removeCount != 2 {
			t.Errorf("%s: %d decodes removed", executor, decodeOutputs.removeCount)
		}
		if output, code := llmProgramRun(t, path, nil, "--executor="+executor, "--host-abi-replay="+outputFile); code != valuetypes.CXSuccess || output != want {
			t.Errorf("%s: replay exit %d\n%s", executor, code, output)
		}
	}
}

// The cx command has no LLM, so each decode is refused with an error the program can
// check, and a program without the library enabled does not start.
func TestIntegrationLlmExecutorMissing(t *testing.T) {
	path := hostAbiProgramWrite(t, llmHelperSource+`
func main() {
	decode, error := cx_host_abi_llm_asynchronous.llm_decode_queue_add_llm_context(contextMake(1L, 1))
	printf("%d %d\n", decode, error)
}
`)
	for _, executor := range []string{"old", "vm"} {
		if output, code := hostAbiFileRun(t, t.TempDir(), path, "--executor="+executor, llmLibraries); code != valuetypes.CXSuccess || output != "0 9\n" {
			t.Errorf("%s: exit %d\n%s", executor, code, output)
		}
		if output, code := hostAbiFileRun(t, t.TempDir(), path, "--executor="+executor, "--enable=cx-host-abi-llm-context"); code != valuetypes.CXRuntimeLibraryDisabled || !strings.Contains(output, "library cx-host-abi-llm-asynchronous is not enabled") {
			t.Errorf("%s: not enabled, exit %d\n%s", executor, code, output)
		}
	}
}

// A run that waits for an output shows it in its state, and a stop ends it.
func TestFunctionalLlmDecodeWaitStop(t *testing.T) {
	path := hostAbiProgramWrite(t, llmOrderSource)
	for _, executor := range []string{"old", "vm"} {
		t.Run(executor, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var reader SourceFilesExecuteStateReader
			var output bytes.Buffer
			ended := make(chan int, 1)
			decodeExecutor := decodeExecutorScriptedMake(2, 1)
			go func() {
				ended <- SourceFilesExecuteFon([]string{"--executor=" + executor, llmLibraries, "--sandbox=" + t.TempDir(), path}, SourceFilesExecuteOptions{SourceFilesExecuteOptionsStdoutWriter: &output, SourceFilesExecuteOptionsStopContext: ctx, SourceFilesExecuteOptionsStateReader: &reader, SourceFilesExecuteOptionsDecodeExecutor: decodeExecutor})
			}()
			// The run is in the same state during the waits that bring an answer.
			select {
			case <-decodeExecutor.decodeExecutorScriptedLastWait:
			case code := <-ended:
				t.Fatalf("the run ended with %d", code)
			case <-time.After(30 * time.Second):
				t.Fatal("the run does not wait for its last output")
			}
			programRunStateWait(t, &reader, runstate.CxRunStateCodeDecodeAnswerWait)
			cancel()
			if code := <-ended; code != valuetypes.CXRuntimeStopped {
				t.Errorf("exit code %d", code)
			}
			programRunStateWait(t, &reader, runstate.CxRunStateCodeEndedStopRequest)
			if output.String() != llmOrderOutput[:strings.Index(llmOrderOutput, "\n")+1] {
				t.Errorf("printed %q", output.String())
			}
		})
	}
}

// cx build names the reason when it refuses a program of the host ABIs of the LLM.
func TestIntegrationLlmBuildRefused(t *testing.T) {
	path := hostAbiProgramWrite(t, llmOrderSource)
	for _, target := range []string{"--target=core", "--target=image", "--target=llvm"} {
		cmd := exec.Command(os.Args[0], "build", llmLibraries, target, "-o", filepath.Join(t.TempDir(), "llm"), path)
		cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
		if output, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(output), "cx build: the program") {
			t.Errorf("%s: %v\n%s", target, err, output)
		}
	}
}
