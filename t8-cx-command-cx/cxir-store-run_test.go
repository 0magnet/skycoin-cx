package cx

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cxirStoreTextLiteral is text as a cx [48]ui8 literal and its length.
func cxirStoreTextLiteral(text string) string {
	codes := make([]string, len(text))
	for i := range text {
		codes[i] = fmt.Sprintf("%dUB", text[i])
	}
	return fmt.Sprintf("[48]ui8{%s}, %d", strings.Join(codes, ", "), len(text))
}

// A sys/cxir program builds images in the image store. An image that runs
// cannot set its own entry, an append to a function that is not the last
// moves its code past the others, and a file without the magic is refused.
func TestIntegrationCxirStoreRunningMoveAndMagic(t *testing.T) {
	replacer := strings.NewReplacer(
		"MAIN", cxirStoreTextLiteral("main"), "OTHER", cxirStoreTextLiteral("other"),
		"CALLFRAME", cxirStoreTextLiteral("CallFrame"), "CALLARG", cxirStoreTextLiteral("CallArg"),
		"ENTRYSET", cxirStoreTextLiteral("CxirCxProgramImageEntryMainFunctionSet"), "RETURN", cxirStoreTextLiteral("Return"))
	source := replacer.Replace(`package main
import "sys/cxir"
func textOf(text [48]ui8, length i32) (name i64) {
	name = cxir.CxStringPoolAppendText(text, length)
}
func opcodeOf(text [48]ui8, length i32) (opcode ui16) {
	opcode = i32.ui16(cxir.CxIrOpcodeFindByNameGid(textOf(text, length)))
}
func main() {
	var image i64 = cxir.CxIrImageCreate()
	var first i32 = cxir.CxIrImageAppendFunction(image, textOf(MAIN), 0)
	var second i32 = cxir.CxIrImageAppendFunction(image, textOf(OTHER), 0)
	var status i32 = cxir.CxIrImageSetMainFunctionIndex(image, first)
	var data [12]ui8
	var k i32
	for k = 0; k < 8; k++ {
		data[k] = i64.ui8((image >> i32.i64(k*8)) & 255L)
	}
	data[8] = i32.ui8(second)
	status = cxir.CxIrImageWriteInitialMemoryBytes(image, 0, data)
	var start ui32 = i32.ui32(cxir.CxIrImageReadInitialMemoryStartAddress(image))
	var in cxir.CxInstruction
	in.Opcode = opcodeOf(CALLFRAME)
	in.N = 16U
	var pc i32 = cxir.CxIrFunctionAppendInstruction(image, first, in)
	in.Opcode = opcodeOf(CALLARG)
	in.A = start
	in.N = 8U
	pc = cxir.CxIrFunctionAppendInstruction(image, first, in)
	in.A = start + 8U
	in.C = 8U
	in.N = 4U
	pc = cxir.CxIrFunctionAppendInstruction(image, first, in)
	in.Opcode = opcodeOf(ENTRYSET)
	in.A = 0U
	in.C = 0U
	in.N = 0U
	pc = cxir.CxIrFunctionAppendInstruction(image, first, in)
	in.Opcode = opcodeOf(RETURN)
	pc = cxir.CxIrFunctionAppendInstruction(image, first, in)
	pc = cxir.CxIrFunctionAppendInstruction(image, second, in)
	printf("run %d, main %d\n", cxir.CxIrImageExecute(image), cxir.CxIrImageReadMainFunctionIndex(image))

	var moved i64 = cxir.CxIrImageCreate()
	first = cxir.CxIrImageAppendFunction(moved, textOf(MAIN), 0)
	second = cxir.CxIrImageAppendFunction(moved, textOf(OTHER), 0)
	status = cxir.CxIrImageSetMainFunctionIndex(moved, first)
	in.N = 1U
	pc = cxir.CxIrFunctionAppendInstruction(moved, first, in)
	in.N = 2U
	pc = cxir.CxIrFunctionAppendInstruction(moved, second, in)
	in.N = 3U
	pc = cxir.CxIrFunctionAppendInstruction(moved, first, in)
	var read cxir.CxInstruction
	status = cxir.CxIrFunctionReadInstruction(moved, first, 0, read)
	printf("first %d", read.N)
	status = cxir.CxIrFunctionReadInstruction(moved, first, 1, read)
	printf(" %d", read.N)
	status = cxir.CxIrFunctionReadInstruction(moved, second, 0, read)
	printf(", second %d\n", read.N)

	var file [1024]ui8
	var size i32 = cxir.CxIrImageEncodeToFileBytes(moved, file)
	var decoded i64 = cxir.CxIrImageDecodeFromFileBytes(file, size)
	file[0] = 0UB
	printf("decoded %v, without the magic %d\n", decoded > 0L, cxir.CxIrImageDecodeFromFileBytes(file, size))
}
`)
	program := filepath.Join(t.TempDir(), "store.cx")
	if err := os.WriteFile(program, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "--enable=cxir", program)
	command.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	output, err := command.CombinedOutput()
	if want := "run 0, main 0\nfirst 1 3, second 2\ndecoded true, without the magic -1\n"; err != nil || string(output) != want {
		t.Fatalf("cx: %v\n%s\nwant\n%s", err, output, want)
	}
}
