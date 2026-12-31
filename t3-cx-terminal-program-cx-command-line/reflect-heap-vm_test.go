//go:build !nocxos

package cx

import (
	"strings"
	"testing"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	minimumpackages "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-registration-of-minimum-packages"
	astbuild "github.com/skycoin/skycoin-cx/t2-cx-compiler-syntax-tree-builder"
	vm "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program-virtual-machine"
	interpreter "github.com/skycoin/skycoin-cx/t2-cx-runtime-syntax-tree-interpreter"
	programrun "github.com/skycoin/skycoin-cx/t3-cx-terminal-program-virtual-machine-or-interpreter-choice"
)

// reflectHeapSource reads and writes fields through the type table while the
// heap grows and collects.
const reflectHeapSource = `package main

import "sys/reflect"
import "sys/serialize"
import "sys/string"

type Record struct {
	count  i32
	label  str
	points [3]f32
	pairs  []i32
}

func main() {
	var record Record
	var kept []str
	var buffer [128]ui8
	var field [16]ui8
	var total i32
	for i := 0; i < 400; i++ {
		record.count = i
		record.label = sprintf("label %d", i)
		record.points[1] = i32.f32(i)
		record.pairs = append(record.pairs, i)
		if i % 16 == 0 {
			var none []i32
			record.pairs = none
			kept = append(kept, record.label)
		}
		var t i64 = reflect.CxValueReadType(record)
		total = total + reflect.CxStructReadFieldCount(t) + reflect.CxStructReadFieldBytes(record, t, 0, field)
		field[1] = 0UB
		total = total + reflect.CxStructWriteFieldBytes(record, t, 0, field) + record.count
		total = total + serialize.CxValueEncodeToBytes(record, t, buffer)
		record.count = 0
		record.label = ""
		total = total + serialize.CxValueDecodeFromBytes(buffer, record, t) + record.count
		var last i32 = len(kept) - 1
		kept[last] = string.Concatenate(record.label, "!")
	}
	var name [16]ui8
	var length i32 = reflect.CxStringPoolReadText(reflect.CxTypeReadNameGid(reflect.CxValueReadType(record)), name)
	printf("%d %d %s %s %d %d %v\n", total, len(kept), kept[0], kept[24], length, name[0], record.pairs)
}
`

// reflectHeapMetaSource adds types to the table, which lies after the heap,
// between allocations.
const reflectHeapMetaSource = `package main

import "sys/meta"
import "sys/reflect"

type Seed struct {
	left  i32
	right i64
}

func main() {
	var seed Seed
	var types []i64
	var words []str
	var element i64 = reflect.CxStructReadFieldType(reflect.CxValueReadType(seed), 1)
	for i := 1; i < 20; i++ {
		types = append(types, meta.CxArrayTypeCreate(element, i))
		types = append(types, meta.CxSliceTypeCreate(element))
		words = append(words, sprintf("%d:%d", i, reflect.CxTypeReadSizeInBytes(types[len(types) - 2])))
	}
	for i := 0; i < len(words); i++ {
		printf("%s %d\n", words[i], reflect.CxTypeReadKind(types[2 * i + 1]))
	}
}
`

// reflectHeapSaveSource saves and loads as a game does: a struct of arrays of
// structs goes through a byte array and a slice to a file and back.
const reflectHeapSaveSource = `package main

import "sys/os"
import "sys/reflect"
import "sys/serialize"

type Walker struct {
	x      f32
	z      f32
	health i32
	alive  bool
}

type Area struct {
	walkers [64]Walker
	seed    ui64
}

type Save struct {
	area      Area
	inventory [15]i32
	choice    i32
}

type State struct {
	area      Area
	save      Save
	saveBytes [2048]ui8
	loaded    bool
	frames    []i32
}

var state State

func StateSave() {
	global state
	state.save.area = state.area
	var count i32 = serialize.CxValueEncodeToBytes(state.save, reflect.CxValueReadType(state.save), state.saveBytes)
	var bytes []ui8
	for k := 0; k < count; k++ {
		bytes = append(bytes, state.saveBytes[k])
	}
	var file i32 = os.FileCreate("save.bin")
	var written bool = os.FileDescriptorWriteUi8Slice(file, bytes)
	var closed bool = os.FileDescriptorClose(file)
	printf("saved %d %v\n", count, written && closed)
}

func StateLoad() {
	global state
	state.loaded = false
	var file i32 = os.FileOpenWithReadAccess("save.bin")
	if file < 0 {
		printf("no save\n")
		return
	}
	var t i64 = reflect.CxValueReadType(state.save)
	var size i32 = serialize.CxTypeComputeEncodedSizeInBytes(t)
	var bytes []ui8
	var read bool
	bytes, read = os.FileDescriptorReadUi8Slice(file, bytes, i32.ui64(size))
	var closed bool = os.FileDescriptorClose(file)
	if !read || !closed || len(bytes) != size {
		return
	}
	for k := 0; k < size; k++ {
		state.saveBytes[k] = bytes[k]
	}
	state.loaded = serialize.CxValueDecodeFromBytes(state.saveBytes, state.save, t) == size
	state.area = state.save.area
}

func main() {
	global state
	StateLoad()
	for round := 0; round < 3; round++ {
		for i := 0; i < 64; i++ {
			state.area.walkers[i].x = i32.f32(i * round) * 0.25
			state.area.walkers[i].z = 0.0 - i32.f32(i)
			state.area.walkers[i].health = 100 - i
			state.area.walkers[i].alive = i % 3 == round
			state.frames = append(state.frames, i)
		}
		state.area.seed = 99UL
		state.save.inventory[3] = round
		StateSave()
		var empty Area
		var blank Save
		state.area = empty
		state.save = blank
		StateLoad()
		printf("%v %v %v %v %d %d\n", state.loaded, state.area.walkers[63], state.area.walkers[2], state.area.seed, state.save.inventory[3], len(state.frames))
	}
	printf("%v\n", os.FileRemove("save.bin"))
}
`

// reflectHeapFilesSource calls the file operators that have no vm form.
const reflectHeapFilesSource = `package main

import "sys/os"
import "sys/string"

func main() {
	printf("%v %v\n", os.DirectoryCreateWithParents("made/deep"), string.ReadByteCount(os.WorkingDirectoryReadPath()) > 0)
	var file i32 = os.FileOpenWithReadWriteAccess("made/data")
	var floats []f32
	for i := 0; i < 5; i++ {
		floats = append(floats, i32.f32(i) * 1.5)
	}
	printf("%v %v %v %v\n", os.FileDescriptorWriteI32(file, -7), os.FileDescriptorWriteByteCountAndString(file, "held"), os.FileDescriptorWriteBool(file, true), os.FileDescriptorWriteF32Slice(file, floats))
	printf("%d\n", os.FileDescriptorSetOffset(file, 0L, 0))
	var number i32
	var word str
	var flag bool
	var back []f32
	var ok bool
	number, ok = os.FileDescriptorReadI32(file)
	printf("%d %v\n", number, ok)
	word, ok = os.FileDescriptorReadByteCountAndString(file)
	printf("%s %v\n", word, ok)
	flag, ok = os.FileDescriptorReadBool(file)
	printf("%v %v\n", flag, ok)
	back, ok = os.FileDescriptorReadF32Slice(file, back, 5UL)
	printf("%v %v\n", back, ok)
	number, ok = os.FileDescriptorReadI32(file)
	printf("%d %v %v\n", number, ok, os.FileDescriptorClose(file))
	var names str
	names, ok = os.DirectoryReadEntryNames("made")
	printf("%s%v\n", names, ok)
	printf("%d %d\n", os.FileOpenWithReadAccess("made/none"), os.FileOpenWithReadAccess("../outside"))
	printf("%v\n", os.DirectoryRemoveWithContents("made"))
}
`

// reflectHeapFileLogSource prints between file operations that write the file
// log, which must stay in the order of the program.
const reflectHeapFileLogSource = `package main

import "sys/os"

func main() {
	os.FileAccessLogSetEnabled(true)
	printf("create %d\n", os.FileCreate("none/file"))
	var text str
	var ok bool
	text, ok = os.FileReadAllText("none")
	printf("read %v %v\n", text, ok)
	printf("remove %v\n", os.FileRemove("none"))
	printf("open %d\n", os.FileOpenWithReadAccess("none"))
	os.FileAccessLogSetEnabled(false)
	printf("remove %v\n", os.FileRemove("none"))
}
`

// reflectHeapStrDecodeSource decodes a str at every third address past the
// stack and counts those that name an object, which must be the ones of the
// data segment and the heap, not the type table or the scratch.
const reflectHeapStrDecodeSource = `package main

import "sys/reflect"
import "sys/serialize"

type Named struct {
	label str
}

func main() {
	var named Named
	var words []str
	for i := 0; i < 50; i++ {
		words = append(words, i32.str(i))
	}
	var t i64 = reflect.CxValueReadType(named)
	var buffer [8]ui8
	var found i32
	var sum i32
	for address := 65536; address < 200000; address = address + 1 {
		buffer[0] = i32.ui8(address % 256)
		buffer[1] = i32.ui8((address / 256) % 256)
		buffer[2] = i32.ui8(address / 65536)
		if serialize.CxValueDecodeFromBytes(buffer, named, t) == 8 {
			found++
			sum = (sum * 31 + address) % 1000003
		}
	}
	printf("%d %d %d\n", found, sum, len(words))
}
`

// reflectHeapCompilerSource compiles a program and reads a struct of it, whose
// types the library adds to the table after the heap.
const reflectHeapCompilerSource = `package main

import "sys/compiler"
import "sys/cxir"
import "sys/reflect"
import "sys/string"

type Own struct {
	left i32
	next *Own
}

func main() {
	var own Own
	var text []ui8 = string.ConvertStringToBytes("package main\ntype P struct {\n\tnext *P\n\tcount i32\n}\nfunc main() {\n}\n")
	var source [256]ui8
	for i := 0; i < len(text); i++ {
		source[i] = text[i]
	}
	var file i32 = compiler.CxCompilerAppendSourceFile(cxir.CxStringPoolAppendText([4]ui8{97UB, 46UB, 99UB, 120UB}, 4), source, len(text))
	var parsed i64 = compiler.CxCompilerParseSourceFiles()
	var first i64 = compiler.CxAstPackageReadStructType(parsed, 0, 0)
	printf("%d %d %d %v\n", file, compiler.CxAstReadErrorCount(parsed), reflect.CxStructReadFieldCount(first), reflect.CxPointerReadTargetType(reflect.CxStructReadFieldType(first, 0)) == first)
	printf("%d\n", reflect.CxStructReadFieldCount(reflect.CxValueReadType(own)))
}
`

// reflectHeapCallbackSource reads and extends the type table in a callback the
// old loop runs, and reads the added type on vm after it.
const reflectHeapCallbackSource = `package main

import "sys/gostrings"
import "sys/meta"
import "sys/reflect"

type Seed struct {
	left  i32
	right i64
}

var made []i64

func onRune(letter i32) (mapped i32) {
	global made
	var seed Seed
	var t i64 = reflect.CxValueReadType(seed)
	made = append(made, meta.CxArrayTypeCreate(reflect.CxStructReadFieldType(t, 1), len(made) + 2))
	mapped = letter + reflect.CxStructReadFieldCount(t)
}

func main() {
	global made
	var words []str
	for i := 0; i < 3; i++ {
		words = append(words, gostrings.Map(onRune, "abc"))
	}
	for i := 0; i < len(made); i++ {
		printf("%d ", reflect.CxTypeReadSizeInBytes(made[i]))
	}
	printf("%v\n", words)
}
`

// A program that uses the type table and the heap, or a file operator without
// a vm form, runs on vm and gives the output and exit code of the old loop.
func TestFunctionalReflectHeapVmMatchesOldLoop(t *testing.T) {
	for _, program := range []struct {
		name   string
		source string
		args   []string
	}{
		{"heap", reflectHeapSource, []string{"--enable=reflect,serialize"}},
		{"heap collected at every allocation", reflectHeapSource, []string{"--enable=reflect,serialize", "--heap-initial=0"}},
		{"meta", reflectHeapMetaSource, []string{"--enable=reflect,meta", "--heap-initial=0"}},
		{"save", reflectHeapSaveSource, []string{"--enable=reflect,serialize,file"}},
		{"save collected at every allocation", reflectHeapSaveSource, []string{"--enable=reflect,serialize,file", "--heap-initial=0"}},
		{"files", reflectHeapFilesSource, []string{"--enable=file", "--heap-initial=0"}},
		{"file log", reflectHeapFileLogSource, []string{"--enable=file"}},
		{"str decode", reflectHeapStrDecodeSource, []string{"--enable=reflect,serialize", "--stack-size=65536", "--heap-initial=4096", "--heap-max=65536"}},
		{"compiler", reflectHeapCompilerSource, []string{"--enable=reflect,compiler,cxir"}},
		{"callback", reflectHeapCallbackSource, []string{"--enable=reflect,meta"}},
	} {
		oldCode, oldOutput, vmCode, vmOutput := oldLoopOperatorTestRun(t, program.source, program.args)
		if oldCode != int(valuetypes.CXSuccess) {
			t.Errorf("%s: the old loop exits %d, output %q", program.name, oldCode, oldOutput)
		}
		if strings.Contains(vmOutput, "cannot run on vm") || vmCode != oldCode || vmOutput != oldOutput {
			t.Errorf("%s: vm exit %d, output %q, old loop exit %d, output %q", program.name, vmCode, vmOutput, oldCode, oldOutput)
		}
	}
}

// The stack, the data segment and the heap hold the same bytes after vm and
// after the old loop, so the type table takes no address the old loop uses.
func TestFunctionalReflectHeapVmMemoryMatchesOldLoop(t *testing.T) {
	compileState := astbuild.CxCompileStateMakeFof(nil, nil)
	heapSizeInit := opcodetable.HeapSizeInit
	defer func() { opcodetable.HeapSizeInit = heapSizeInit }()
	for _, initial := range []valuetypes.CxMemoryAddress{heapSizeInit, 0} {
		for name, source := range map[string]string{"heap": reflectHeapSource, "meta": reflectHeapMetaSource} {
			opcodetable.HeapSizeInit = initial
			initProgram(compileState)
			compileRunProgram(t, compileState, runBenchProgram{name: name, source: source})
			prgrm := compileState.CxCompileStateAst
			for _, library := range []int{opcodetable.LibraryCodeReflect, opcodetable.LibraryCodeSerialize, opcodetable.LibraryCodeMeta} {
				prgrm.ProgramLibrariesEnabled[library] = true
			}
			minimumpackages.LibrariesEnabledResolve(prgrm)
			image, _, outside := programrun.ExecutorLower(prgrm)
			if outside != "" {
				t.Fatalf("%s does not lower: %s", name, outside)
			}
			if len(image.CxIrImageTypeTable) == 0 {
				t.Fatalf("%s has no type table after its heap", name)
			}
			machine := vm.CxIrVirtualMachineMakeFof(&image, programrun.ExecutorOutputSizeBytes)
			vmOutput := lowerCompareCaptureStdout(t, func() {
				if code := programrun.ExecutorVmRunMachine(prgrm, machine); code != valuetypes.CXSuccess {
					t.Errorf("%s: vm exits %d", name, code)
				}
			})
			oldOutput := lowerCompareCaptureStdout(t, func() {
				programrun.LibrariesPrepare(prgrm)
				if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
					t.Error(err)
				}
			})
			if string(vmOutput) != string(oldOutput) {
				t.Errorf("%s, initial heap %d: vm printed %q, the old loop %q", name, initial, vmOutput, oldOutput)
			}
			// vm runs a library operator on a block above the frame of main.
			clear(machine.CxIrVirtualMachineMemory[machine.CxIrVirtualMachineStackPointer:image.CxIrImageStackSizeBytes])
			clear(prgrm.Memory[machine.CxIrVirtualMachineStackPointer:image.CxIrImageStackSizeBytes])
			if difference := lowerCompareDiff(prgrm, machine); difference != "" {
				t.Errorf("%s, initial heap %d: %s", name, initial, difference)
			}
		}
	}
}
