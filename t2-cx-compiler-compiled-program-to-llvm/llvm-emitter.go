package llvm

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
	"strings"

	assert "github.com/skycoin/skycoin-cx/t0-cx-runtime-invariant-asserts"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

type emitter struct {
	image           *ir.CxIrImage
	options         CxIrLlvmModuleOptions
	out             bytes.Buffer
	body            bytes.Buffer
	cold            bytes.Buffer
	declarations    map[SymbolName]llvmDeclarationText
	strs            map[llvmStringConstantText]llvmValueText
	stats           CxIrLlvmModuleInstructionCounts
	dataEnd         uint32
	function        uint32
	currentFunction *ir.CxIrFunction
	localCount      int
	frame           []region
	scratch         []region
	call            pendingCall
	callResult      llvmValueText
	resultOf        uint32
	// resultBlock says that the last call was a library opcode, whose outputs
	// lie in the block at sp.
	resultBlock bool
	readOnly    []bool
	debug       *debugMetadata
	// layouts holds the regions of each function, from analyze.
	layouts []funcLayout
	// framePointerCheck says that a call checks fp against the stack end.
	framePointerCheck bool
	// stackGuard says that some function checks the native stack pointer,
	// so the entry sets the limit first.
	stackGuard bool
	// callGraph is the call graph of the image, see framePointerPlan.
	callGraph ir.CallGraph
	// globals are the regions of the data segment that the instructions
	// name, each its own LLVM global unless it stays in cx_mem.
	globals []region
	// globalRanges and globalAddressed collect the global accesses and the
	// global addresses taken while analyze runs.
	globalRanges    []region
	globalAddressed []uint32
}

func (e *emitter) header() {
	image := e.image
	e.out.WriteString("; CX program image as LLVM IR, written by cx build --target=llvm\n")
	memorySizeBytes := e.dataEnd + image.CxIrImageScratchSizeBytes
	fmt.Fprintf(&e.out, "@cx_mem = internal global [%d x i8] zeroinitializer, align 16\n", memorySizeBytes)
	e.globalsDefine()
	for i, run := range e.dataRuns() {
		segmentBytes := image.CxIrImageInitialMemory[run[0]:run[1]]
		fmt.Fprintf(&e.out, "@cx_init.%d = private unnamed_addr constant [%d x i8] %s\n", i, len(segmentBytes), llvmBytes(segmentBytes))
	}
	fmt.Fprintf(&e.out, "@cx_text = internal constant [%d x i8] %s\n", len(image.CxIrImageText), llvmBytes(image.CxIrImageText))
	texts := make([]llvmStringConstantText, 0, len(e.strs))
	for text := range e.strs {
		texts = append(texts, text)
	}
	slices.Sort(texts)
	for _, text := range texts {
		textBytes := append([]byte(text), 0)
		fmt.Fprintf(&e.out, "%s = private unnamed_addr constant [%d x i8] %s\n", e.strs[text], len(textBytes), llvmBytes(textBytes))
	}
	e.out.WriteString("\n")
}

func (e *emitter) entry() {
	image := e.image
	e.body.Reset()
	attachment := e.debugEntry()
	entryName := e.options.CxIrLlvmModuleOptionsMainFunctionName
	if entryName == "" {
		entryName = "main"
	}
	fmt.Fprintf(&e.body, "define i32 @%s(i32 %%argc, ptr %%argv)%s {\nentry:\n", entryName, attachment)
	e.declarationAdd("cx_rt_start", "declare void @cx_rt_start(i32, i32, ptr)")
	e.line("call void @cx_rt_start(i32 %d, i32 %%argc, ptr %%argv)", e.options.CxIrLlvmModuleOptionsStopExitCodes[CxIrLlvmModuleRunStopCodeDivideByZero])
	if e.options.CxIrLlvmModuleOptionsRefusalLineText != "" {
		e.declarationAdd("cx_rt_stop", "declare void @cx_rt_stop(i32, ptr) noreturn cold nounwind")
		e.line("call void @cx_rt_stop(i32 %d, ptr %s)", e.options.CxIrLlvmModuleOptionsRefusalExitCode, e.str(llvmStringConstantText(e.options.CxIrLlvmModuleOptionsRefusalLineText)))
	}
	for i, run := range e.dataRuns() {
		e.line("call void @llvm.memcpy.p0.p0.i64(ptr getelementptr (i8, ptr @cx_mem, i64 %d), ptr @cx_init.%d, i64 %d, i1 false)", image.CxIrImageInitialMemoryStart+uint32(run[0]), i, run[1]-run[0])
	}
	e.declarationAdd("llvm.memcpy", "declare void @llvm.memcpy.p0.p0.i64(ptr, ptr, i64, i1)")
	if e.stackGuard {
		e.declarationAdd("llvm.stacksave", "declare ptr @llvm.stacksave.p0()")
		e.declarationAdd("cx_rt_stack_start", "declare void @cx_rt_stack_start(ptr, i64)")
		e.line("%%stack_base = call ptr @llvm.stacksave.p0()")
		e.line("call void @cx_rt_stack_start(ptr %%stack_base, i64 %d)", e.options.CxIrLlvmModuleOptionsStackSizeInBytes)
	}
	if image.CxIrImageEntryInit != ir.CxIrImageFunctionIndexNone {
		e.entryCall(image.CxIrImageEntryInit, 0)
	}
	if image.CxIrImageEntryMain != ir.CxIrImageFunctionIndexNone {
		e.entryCall(image.CxIrImageEntryMain, e.framePointerEntry())
	}
	e.declarationAdd("cx_rt_finish", "declare i32 @cx_rt_finish(i32)")
	e.line("%%code = call i32 @cx_rt_finish(i32 %d)", e.options.CxIrLlvmModuleOptionsAssertFailureExitCode)
	e.line("ret i32 %%code")
	e.body.WriteString("}\n\n")
	e.out.Write(e.body.Bytes())
}

// entryCall calls function funcIndex from main with its frame at fp.
func (e *emitter) entryCall(funcIndex uint32, fp uint32) {
	var params []llvmOperandText
	if e.layouts[funcIndex].funcLayoutFramePointer {
		params = append(params, llvmOperandText(fmt.Sprintf("i32 %d", fp)))
	}
	args := llvmListJoin(params)
	e.line("call %s %s(%s)", e.returnType(&e.image.CxIrImageFunctions[funcIndex]), e.funcName(funcIndex), args)
}

// framePointerEntry is the frame pointer main runs at, past the frame of
// *init.
func (e *emitter) framePointerEntry() uint32 {
	if e.image.CxIrImageEntryInit == ir.CxIrImageFunctionIndexNone {
		return 0
	}
	return e.image.CxIrImageFunctions[e.image.CxIrImageEntryInit].CxIrFunctionFrameSizeBytes
}

// framePointerPlan decides which functions check the native stack pointer
// and take the frame pointer fp, and whether a call checks fp against the
// stack end (docs/llvm-compiler-optimization-specifications/0003 and 0004, decision D143). With
// CxIrLlvmModuleOptionsStackOverflowCheck a function checks the native stack at entry when it
// is in a cycle of calls or calls into one. No function counts the depth.
//
// A function takes fp only when a region of its frame stays in cx_mem, it
// calls a library opcode, whose block lies at sp, or it calls a function
// that takes fp. The fp check is left out when the stack fits: without
// recursion the stack the call graph gives. With recursion every function
// takes fp and checks it when a function of a cycle takes fp, as its frames
// then fill cx_mem without bound. Otherwise the frames on the way to a
// cycle and the deepest stack of the functions that call no cycle must fit,
// and the stack vm fills at its frame limit.
func (e *emitter) framePointerPlan() {
	image := e.image
	e.callGraph = ir.CallGraphBuild(image)
	graph := &e.callGraph
	for funcIndex := range image.CxIrImageFunctions {
		fn := &image.CxIrImageFunctions[funcIndex]
		if len(fn.CxIrFunctionCode) == 0 {
			continue
		}
		layout := &e.layouts[funcIndex]
		layout.funcLayoutStackGuard = e.options.CxIrLlvmModuleOptionsStackOverflowCheck && graph.CallGraphReachesCycle[funcIndex]
		layout.funcLayoutCycleEndless = e.options.CxIrLlvmModuleOptionsStackOverflowCheck && graph.CallGraphCycle[funcIndex] && !e.cycleReturnReached(fn)
		e.stackGuard = e.stackGuard || layout.funcLayoutStackGuard
		for _, r := range layout.funcLayoutFrame {
			layout.funcLayoutFramePointer = layout.funcLayoutFramePointer || r.regionShadow
		}
		for pc := range fn.CxIrFunctionCode {
			layout.funcLayoutFramePointer = layout.funcLayoutFramePointer || ir.OpcodeLibrary(fn.CxIrFunctionCode[pc].CxIrInstructionOpcode)
		}
	}
	for changed := true; changed; {
		changed = false
		for funcIndex := range image.CxIrImageFunctions {
			fn := &image.CxIrImageFunctions[funcIndex]
			if e.layouts[funcIndex].funcLayoutFramePointer {
				continue
			}
			for pc := range fn.CxIrFunctionCode {
				in := &fn.CxIrFunctionCode[pc]
				if in.CxIrInstructionOpcode == ir.OpcodeCall && e.layouts[in.CxIrInstructionM].funcLayoutFramePointer {
					e.layouts[funcIndex].funcLayoutFramePointer = true
					changed = true
					break
				}
			}
		}
	}
	if graph.CallGraphBounded {
		e.framePointerCheck = graph.CallGraphStack > image.CxIrImageStackSizeBytes
	} else {
		e.framePointerCheck = e.framePointerRecursiveStack() > uint64(image.CxIrImageStackSizeBytes)
	}
	if !e.framePointerCheck {
		return
	}
	for funcIndex := range image.CxIrImageFunctions {
		if len(image.CxIrImageFunctions[funcIndex].CxIrFunctionCode) > 0 {
			e.layouts[funcIndex].funcLayoutFramePointer = true
		}
	}
}

// cycleReturnReached reports whether some path of fn reaches a return
// without a call of a function in a cycle, a base case of its recursion.
func (e *emitter) cycleReturnReached(fn *ir.CxIrFunction) bool {
	seen := make([]bool, len(fn.CxIrFunctionCode))
	pending := []uint32{0}
	for len(pending) > 0 {
		pc := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if int(pc) >= len(fn.CxIrFunctionCode) || seen[pc] {
			continue
		}
		seen[pc] = true
		in := &fn.CxIrFunctionCode[pc]
		switch {
		case in.CxIrInstructionOpcode == ir.OpcodeReturn:
			return true
		case in.CxIrInstructionOpcode == ir.OpcodeJump:
			pending = append(pending, in.CxIrInstructionM)
		case in.CxIrInstructionOpcode == ir.OpcodeJumpIf:
			pending = append(pending, in.CxIrInstructionM, in.CxIrInstructionN)
		case in.CxIrInstructionOpcode == ir.OpcodeCall && e.callGraph.CallGraphCycle[in.CxIrInstructionM]:
		default:
			pending = append(pending, pc+1)
		}
	}
	return false
}

// framePointerRecursiveStack bounds the stack in cx_mem of a program with a
// cycle of calls: no bound when a function of a cycle takes fp, else every
// frame on the way to a cycle once, past *init, and the deepest stack of
// the functions that call no cycle. It is at least the stack of vm at its
// 1000 frames each as large as the largest, so a -stack-size that vm could
// fill keeps the vm stack check.
func (e *emitter) framePointerRecursiveStack() uint64 {
	image := e.image
	graph := &e.callGraph
	stack := uint64(e.framePointerEntry())
	stackFree, frameMax := uint32(0), uint32(0)
	for funcIndex := range image.CxIrImageFunctions {
		fn := &image.CxIrImageFunctions[funcIndex]
		if len(fn.CxIrFunctionCode) == 0 {
			continue
		}
		below := uint32(0)
		for pc := range fn.CxIrFunctionCode {
			if fn.CxIrFunctionCode[pc].CxIrInstructionOpcode == ir.OpcodeCallFrame {
				below = max(below, fn.CxIrFunctionCode[pc].CxIrInstructionN)
			}
		}
		frameMax = max(frameMax, fn.CxIrFunctionFrameSizeBytes, below)
		switch {
		case graph.CallGraphCycle[funcIndex] && e.layouts[funcIndex].funcLayoutFramePointer:
			return ^uint64(0)
		case graph.CallGraphCycle[funcIndex]:
		case graph.CallGraphReachesCycle[funcIndex]:
			stack += uint64(fn.CxIrFunctionFrameSizeBytes) + uint64(below)
		default:
			stackFree = max(stackFree, graph.CallGraphStackOf[funcIndex])
		}
	}
	vmStack := uint64(e.framePointerEntry()) + uint64(ir.CxIrImageCallDepthMax)*uint64(frameMax)
	return max(stack, vmStack) + uint64(stackFree)
}

// declarationAdd keeps the declaration of symbol that format and args print.
func (e *emitter) declarationAdd(symbol SymbolName, format string, args ...any) {
	e.declarations[symbol] = llvmDeclarationText(fmt.Sprintf(format, args...))
}

func (e *emitter) str(text llvmStringConstantText) llvmValueText {
	if address, found := e.strs[text]; found {
		return address
	}
	address := llvmValueText("@cx_str." + strconv.Itoa(len(e.strs)))
	e.strs[text] = address
	return address
}

// funcName is the LLVM name of function funcIndex, its index and CX name.
func (e *emitter) funcName(funcIndex uint32) llvmValueText {
	return llvmValueText(fmt.Sprintf("@\"cx.%d.%s\"", funcIndex, e.image.CxIrImageFunctionNames[funcIndex]))
}

// returnType is the LLVM type a function returns: void, the value of a
// single result, or a struct of two or more (docs/llvm-compiler-optimization-specifications/0002).
func (e *emitter) returnType(fn *ir.CxIrFunction) llvmTypeText {
	switch len(fn.CxIrFunctionOutputs) {
	case 0:
		return "void"
	case 1:
		return valueType(fn.CxIrFunctionOutputs[0].CxIrFunctionSlotSizeBytes)
	}
	parts := make([]llvmTypeText, len(fn.CxIrFunctionOutputs))
	for i, slot := range fn.CxIrFunctionOutputs {
		parts[i] = valueType(slot.CxIrFunctionSlotSizeBytes)
	}
	return llvmTypeText("{ " + llvmListJoin(parts) + " }")
}

func (e *emitter) localNew() llvmValueText {
	e.localCount++
	return llvmValueText("%t" + strconv.Itoa(e.localCount))
}

func (e *emitter) newLabel(prefix llvmLabelName) llvmLabelName {
	e.localCount++
	return prefix + llvmLabelName(strconv.Itoa(e.localCount))
}

func (e *emitter) line(format string, args ...any) {
	e.body.WriteString("  ")
	fmt.Fprintf(&e.body, format, args...)
	if e.debug != nil && e.debug.debugCurrent != 0 {
		fmt.Fprintf(&e.body, ", !dbg !%d", e.debug.debugCurrent)
	}
	e.body.WriteByte('\n')
}

// comment writes an IR comment line, a note for the reader of the IR.
func (e *emitter) comment(format string, args ...any) {
	e.body.WriteString("  ; ")
	fmt.Fprintf(&e.body, format, args...)
	e.body.WriteByte('\n')
}

// analyze splits the frame of fn into regions, one per variable of
// CxIrImageLocalVariables joined with the operands outside them, and the scratch into
// the ranges its instructions use. An indexed array is one region. A region
// whose address is taken stays in cx_mem. The global accesses and addresses
// go to globalRanges and globalAddressed.
func (e *emitter) analyze(fn *ir.CxIrFunction) error {
	var frame, scratch []region
	var addressed []uint32
	locals := e.image.CxIrImageLocalVariables[fn.CxIrFunctionLocalVariableFirst : fn.CxIrFunctionLocalVariableFirst+fn.CxIrFunctionLocalVariableCount]
	for _, local := range locals {
		frame = append(frame, region{regionStart: local.CxIrLocalVariableOffset, regionEnd: local.CxIrLocalVariableOffset + local.CxIrLocalVariableSizeBytes})
	}
	for _, slot := range fn.CxIrFunctionInputs {
		frame = append(frame, region{regionStart: slot.CxIrFunctionSlotOffset, regionEnd: slot.CxIrFunctionSlotOffset + slot.CxIrFunctionSlotSizeBytes})
	}
	for _, slot := range fn.CxIrFunctionOutputs {
		frame = append(frame, region{regionStart: slot.CxIrFunctionSlotOffset, regionEnd: slot.CxIrFunctionSlotOffset + slot.CxIrFunctionSlotSizeBytes})
	}
	for pc := range fn.CxIrFunctionCode {
		in := &fn.CxIrFunctionCode[pc]
		for _, ac := range accesses(in) {
			offset, inFrame := operand(in, ac.accessWhich)
			if in.CxIrInstructionOpcode == ir.OpcodeAddressIndexStatic && ac.accessWhich == 0 {
				array := region{regionStart: offset, regionEnd: offset + in.CxIrInstructionAux*in.CxIrInstructionN}
				switch {
				case inFrame:
					frame = append(frame, array)
				case offset >= e.dataEnd:
					return fmt.Errorf("pc %d takes the address of scratch", pc)
				case offset >= e.image.CxIrImageInitialMemoryStart:
					e.globalRanges = append(e.globalRanges, array)
				}
				continue
			}
			switch {
			case inFrame && ac.accessAddress:
				addressed = append(addressed, offset)
			case inFrame:
				frame = append(frame, region{regionStart: offset, regionEnd: offset + ac.accessSizeBytes})
			case ac.accessAddress:
				if offset >= e.dataEnd {
					return fmt.Errorf("pc %d takes the address of scratch", pc)
				}
				if offset >= e.image.CxIrImageInitialMemoryStart {
					e.globalAddressed = append(e.globalAddressed, offset)
				}
			case offset >= e.dataEnd:
				scratch = append(scratch, region{regionStart: offset, regionEnd: offset + ac.accessSizeBytes})
			case offset >= e.image.CxIrImageInitialMemoryStart:
				e.globalRanges = append(e.globalRanges, region{regionStart: offset, regionEnd: offset + ac.accessSizeBytes})
			}
		}
	}
	e.frame = partition(frame)
	e.scratch = partition(scratch)
	for _, offset := range addressed {
		i := find(e.frame, offset)
		if i < 0 {
			// The address of a byte no variable covers, so the whole frame
			// stays in memory.
			e.frame = []region{{regionStart: 0, regionEnd: fn.CxIrFunctionFrameSizeBytes, regionShadow: true}}
			break
		}
		e.frame[i].regionShadow = true
	}
	return nil
}

// regionsName counts the frame regions of a function and names each kept
// in an alloca, after addressAnalyze decided which stay in cx_mem.
func (e *emitter) regionsName(fn *ir.CxIrFunction, layout *funcLayout) {
	locals := e.image.CxIrImageLocalVariables[fn.CxIrFunctionLocalVariableFirst : fn.CxIrFunctionLocalVariableFirst+fn.CxIrFunctionLocalVariableCount]
	for i := range layout.funcLayoutFrame {
		r := &layout.funcLayoutFrame[i]
		if r.regionShadow {
			e.stats.CxIrLlvmModuleInstructionCountsShadow++
			continue
		}
		e.stats.CxIrLlvmModuleInstructionCountsAlloca++
		r.regionName = llvmValueText(fmt.Sprintf("%%f%d", r.regionStart))
		for _, local := range locals {
			if local.CxIrLocalVariableOffset == r.regionStart && e.image.CxIrImageLocalVariableNames[local.CxIrLocalVariableName] != "" {
				r.regionName = llvmValueText(fmt.Sprintf("%%\"%s.f%d\"", e.image.CxIrImageLocalVariableNames[local.CxIrLocalVariableName], r.regionStart))
				break
			}
		}
	}
	for i := range layout.funcLayoutScratch {
		layout.funcLayoutScratch[i].regionName = llvmValueText(fmt.Sprintf("%%s%d", layout.funcLayoutScratch[i].regionStart-e.dataEnd))
	}
}

// ptr returns a pointer to operand which of in, sizeBytes bytes.
func (e *emitter) ptr(in *ir.CxIrInstruction, which int, sizeBytes uint32) (llvmValueText, error) {
	offset, inFrame := operand(in, which)
	return e.ptrAt(offset, inFrame, sizeBytes)
}

func (e *emitter) ptrAt(offset uint32, inFrame bool, sizeBytes uint32) (llvmValueText, error) {
	regions := e.scratch
	if inFrame {
		regions = e.frame
	} else if offset < e.dataEnd {
		t := e.localNew()
		if i := find(e.globals, offset); i >= 0 && !e.globals[i].regionShadow && offset+sizeBytes <= e.globals[i].regionEnd {
			e.line("%s = getelementptr inbounds i8, ptr %s, i64 %d", t, e.globals[i].regionName, offset-e.globals[i].regionStart)
			return t, nil
		}
		e.line("%s = getelementptr inbounds i8, ptr @cx_mem, i64 %d", t, offset)
		return t, nil
	}
	i := find(regions, offset)
	if i < 0 || offset+sizeBytes > regions[i].regionEnd {
		return "", fmt.Errorf("operand %d size %d outside its region", offset, sizeBytes)
	}
	r := &regions[i]
	if r.regionShadow {
		t := e.localNew()
		e.line("%s = getelementptr inbounds i8, ptr %%fpp, i64 %d", t, offset)
		return t, nil
	}
	if offset == r.regionStart {
		return r.regionName, nil
	}
	t := e.localNew()
	e.line("%s = getelementptr inbounds i8, ptr %s, i64 %d", t, r.regionName, offset-r.regionStart)
	return t, nil
}

func (e *emitter) load(in *ir.CxIrInstruction, which int, typ llvmTypeText, sizeBytes uint32) (llvmValueText, error) {
	offset, inFrame := operand(in, which)
	if v, found := e.constant(offset, inFrame, typ, sizeBytes); found {
		return v, nil
	}
	p, err := e.ptr(in, which, sizeBytes)
	if err != nil {
		return "", err
	}
	t := e.localNew()
	e.line("%s = load %s, ptr %s, align 1", t, typ, p)
	return t, nil
}

func (e *emitter) store(in *ir.CxIrInstruction, which int, typ llvmTypeText, sizeBytes uint32, stored llvmValueText) error {
	p, err := e.ptr(in, which, sizeBytes)
	if err != nil {
		return err
	}
	e.line("store %s %s, ptr %s, align 1", typ, stored, p)
	return nil
}

// vmAddress returns the vm address of operand which, the frame pointer
// added for a frame operand.
func (e *emitter) vmAddress(in *ir.CxIrInstruction, which int) llvmValueText {
	offset, inFrame := operand(in, which)
	if !inFrame {
		return llvmValueText(strconv.FormatUint(uint64(offset), 10))
	}
	t := e.localNew()
	e.line("%s = add i32 %%fp, %d", t, offset)
	return t
}

// where is the file and line of pc in the current function, as
// ir.CxIrSourceLineAtProgramCounterReadFof gives them.
func (e *emitter) where(pc uint32) (ir.CxIrImageNameText, uint32) {
	if line, found := ir.CxIrSourceLineAtProgramCounterReadFof(e.image, e.function, pc); found {
		return e.image.CxIrImageFileNames[line.CxIrSourceLineFile], line.CxIrSourceLineSourceIndex
	}
	return "", 0
}

// stopText is the first line vm prints for stop at pc.
func (e *emitter) stopText(pc uint32, stop CxIrLlvmModuleRunStopCode) llvmStringConstantText {
	file, lineSourceIndex := e.where(pc)
	return llvmStringConstantText(fmt.Sprintf("error: %s:%d, %s", file, lineSourceIndex, e.options.CxIrLlvmModuleOptionsStopLineTexts[stop]))
}

// check branches to a cold block that stops the run when cond is true.
func (e *emitter) check(cond llvmValueText, stop CxIrLlvmModuleRunStopCode, pc uint32) {
	bad, ok := e.newLabel("stop"), e.newLabel("ok")
	e.line("br i1 %s, label %%%s, label %%%s, !prof !0", cond, bad, ok)
	e.body.WriteString(string(ok) + ":\n")
	e.coldStop(bad, stop, pc)
}

// checkIndex stops the run when index is not below elementCount, with one
// compare and one branch (docs/llvm-compiler-optimization-specifications/0006 and 0007). An elementCount
// that is a power of two is checked with a mask, any other as an unsigned
// compare.
func (e *emitter) checkIndex(index llvmValueText, elementCount uint32, pc uint32) {
	bad := e.localNew()
	if elementCount != 0 && elementCount&(elementCount-1) == 0 {
		masked := e.localNew()
		e.comment("index check, fast path: index AND NOT(%d - 1), mask 0x%08x", elementCount, ^(elementCount - 1))
		e.line("%s = and i32 %s, %d", masked, index, int32(^(elementCount - 1)))
		e.line("%s = icmp ne i32 %s, 0", bad, masked)
	} else {
		e.comment("index check, slow path: unsigned index < length %d", elementCount)
		e.line("%s = icmp uge i32 %s, %d", bad, index, elementCount)
	}
	stop, ok := e.newLabel("stop"), e.newLabel("ok")
	e.line("br i1 %s, label %%%s, label %%%s, !prof !0", bad, stop, ok)
	e.body.WriteString(string(ok) + ":\n")
	negative, negativeLabel, rangeLabel := e.localNew(), e.newLabel("stop"), e.newLabel("stop")
	fmt.Fprintf(&e.cold, "%s:\n  %s = icmp slt i32 %s, 0\n  br i1 %s, label %%%s, label %%%s\n", stop, negative, index, negative, negativeLabel, rangeLabel)
	e.coldStop(negativeLabel, CxIrLlvmModuleRunStopCodeIndexNegative, pc)
	e.coldStop(rangeLabel, CxIrLlvmModuleRunStopCodeIndexOutOfRange, pc)
}

// coldStop writes the cold block label that stops the run with stop at pc.
func (e *emitter) coldStop(label llvmLabelName, stop CxIrLlvmModuleRunStopCode, pc uint32) {
	text := e.str(e.stopText(pc, stop))
	e.declarationAdd("cx_rt_stop", "declare void @cx_rt_stop(i32, ptr) noreturn cold nounwind")
	fmt.Fprintf(&e.cold, "%s:\n  call void @cx_rt_stop(i32 %d, ptr %s)\n  unreachable\n", label, e.options.CxIrLlvmModuleOptionsStopExitCodes[stop], text)
}

// stackGuardEmit ends the entry block with the native stack check of
// decision D143: the stack pointer below cx_rt_stack_limit stops the run
// with the stack overflow of vm and the byte limit, else it goes on at pc 0.
func (e *emitter) stackGuardEmit() {
	e.declarationAdd("llvm.stacksave", "declare ptr @llvm.stacksave.p0()")
	e.declarationAdd("cx_rt_stack_limit", "@cx_rt_stack_limit = external global i64")
	e.declarationAdd("cx_rt_stack_stop", "declare void @cx_rt_stack_stop(i32, ptr) noreturn cold nounwind")
	e.line("%%stack_now = call ptr @llvm.stacksave.p0()")
	e.line("%%stack_now64 = ptrtoint ptr %%stack_now to i64")
	e.line("%%stack_limit = load i64, ptr @cx_rt_stack_limit, align 8")
	e.line("%%stack_over = icmp ult i64 %%stack_now64, %%stack_limit")
	stop := e.newLabel("stop")
	e.line("br i1 %%stack_over, label %%%s, label %%pc0, !prof !0", stop)
	text := e.str(e.stopText(0, CxIrLlvmModuleRunStopCodeStackOverflow))
	fmt.Fprintf(&e.cold, "%s:\n  call void @cx_rt_stack_stop(i32 %d, ptr %s)\n  unreachable\n", stop, e.options.CxIrLlvmModuleOptionsStopExitCodes[CxIrLlvmModuleRunStopCodeStackOverflow], text)
}

func (e *emitter) emitFunction(funcIndex uint32, fn *ir.CxIrFunction) error {
	e.function, e.currentFunction, e.localCount = funcIndex, fn, 0
	e.cold.Reset()
	e.call = pendingCall{}
	layout := &e.layouts[funcIndex]
	e.frame, e.scratch = layout.funcLayoutFrame, layout.funcLayoutScratch
	var params []llvmOperandText
	if layout.funcLayoutFramePointer {
		params = append(params, "i32 %fp")
	}
	for i, slot := range fn.CxIrFunctionInputs {
		params = append(params, llvmOperandText(fmt.Sprintf("%s %%in%d", valueType(slot.CxIrFunctionSlotSizeBytes), i)))
	}
	attachment := e.debugFunction(funcIndex, fn)
	fmt.Fprintf(&e.body, "define internal %s %s(%s) nounwind%s {\nentry:\n", e.returnType(fn), e.funcName(funcIndex), llvmListJoin(params), attachment)
	if layout.funcLayoutFramePointer {
		e.line("%%fp64 = zext i32 %%fp to i64")
		e.line("%%fpp = getelementptr inbounds i8, ptr @cx_mem, i64 %%fp64")
		e.line("%%sp = add i32 %%fp, %d", fn.CxIrFunctionFrameSizeBytes)
	}
	e.declarationAdd("llvm.memset", "declare void @llvm.memset.p0.i64(ptr, i8, i64, i1)")
	e.declarationAdd("llvm.memcpy", "declare void @llvm.memcpy.p0.p0.i64(ptr, ptr, i64, i1)")
	for _, r := range e.frame {
		if r.regionShadow {
			t := e.localNew()
			e.line("%s = getelementptr inbounds i8, ptr %%fpp, i64 %d", t, r.regionStart)
			e.line("call void @llvm.memset.p0.i64(ptr %s, i8 0, i64 %d, i1 false)", t, r.regionEnd-r.regionStart)
			continue
		}
		e.line("%s = alloca [%d x i8], align 8", r.regionName, r.regionEnd-r.regionStart)
		e.line("call void @llvm.memset.p0.i64(ptr %s, i8 0, i64 %d, i1 false)", r.regionName, r.regionEnd-r.regionStart)
	}
	for _, r := range e.scratch {
		e.line("%s = alloca [%d x i8], align 8", r.regionName, r.regionEnd-r.regionStart)
		e.line("call void @llvm.memset.p0.i64(ptr %s, i8 0, i64 %d, i1 false)", r.regionName, r.regionEnd-r.regionStart)
	}
	e.debugLocals(fn)
	for i, slot := range fn.CxIrFunctionInputs {
		p, err := e.ptrAt(slot.CxIrFunctionSlotOffset, true, slot.CxIrFunctionSlotSizeBytes)
		if err != nil {
			return err
		}
		e.line("store %s %%in%d, ptr %s, align 1", valueType(slot.CxIrFunctionSlotSizeBytes), i, p)
	}
	if layout.funcLayoutStackGuard {
		e.stackGuardEmit()
	} else {
		e.line("br label %%pc0")
	}

	leaders := funcLeaders(fn)
	terminated := true
	for pc := range fn.CxIrFunctionCode {
		upc := uint32(pc)
		if leaders[upc] {
			if !terminated {
				e.line("br label %%pc%d", pc)
			}
			fmt.Fprintf(&e.body, "pc%d:\n", pc)
		}
		e.debugPc(upc)
		in := &fn.CxIrFunctionCode[pc]
		terminated = in.CxIrInstructionOpcode == ir.OpcodeReturn || in.CxIrInstructionOpcode == ir.OpcodeJump || in.CxIrInstructionOpcode == ir.OpcodeJumpIf
		if err := e.instr(upc, in); err != nil {
			return fmt.Errorf("pc %d %s: %w", pc, OpcodeName(in.CxIrInstructionOpcode), err)
		}
	}
	e.body.Write(e.cold.Bytes())
	e.body.WriteString("}\n\n")
	if e.debug != nil {
		e.debug.debugCurrent = 0
	}
	return nil
}

func (e *emitter) copyBytes(dst, src llvmValueText, sizeBytes uint32) {
	switch sizeBytes {
	case 1, 2, 4, 8:
		t := e.localNew()
		typ := valueType(sizeBytes)
		e.line("%s = load %s, ptr %s, align 1", t, typ, src)
		e.line("store %s %s, ptr %s, align 1", typ, t, dst)
	default:
		e.line("call void @llvm.memcpy.p0.p0.i64(ptr %s, ptr %s, i64 %d, i1 false)", dst, src, sizeBytes)
	}
}

// memAt returns a pointer into cx_mem at the vm address addr, an i32 value,
// plus offset, after checking that sizeBytes bytes fit below the data end.
func (e *emitter) memAt(addr llvmValueText, offset uint32, sizeBytes uint32, pc uint32) llvmValueText {
	a64 := e.localNew()
	e.line("%s = zext i32 %s to i64", a64, addr)
	sum := e.localNew()
	e.line("%s = add i64 %s, %d", sum, a64, offset)
	bad := e.localNew()
	e.line("%s = icmp ugt i64 %s, %d", bad, sum, int64(e.dataEnd)-int64(sizeBytes))
	e.check(bad, CxIrLlvmModuleRunStopCodeAddressInvalid, pc)
	p := e.localNew()
	e.line("%s = getelementptr inbounds i8, ptr @cx_mem, i64 %s", p, sum)
	return p
}

// pointerTo32 narrows a pointer value to the i32 of an address slot.
func (e *emitter) pointerTo32(v llvmValueText) llvmValueText {
	if pointerSizeBytes == 4 {
		return v
	}
	t := e.localNew()
	e.line("%s = trunc %s %s to i32", t, valueType(pointerSizeBytes), v)
	return t
}

func (e *emitter) instr(pc uint32, in *ir.CxIrInstruction) error {
	if ir.OpcodeLibrary(in.CxIrInstructionOpcode) {
		e.stats.CxIrLlvmModuleInstructionCountsRuntime++
		return e.instrLibrary(pc, in)
	}
	switch in.CxIrInstructionOpcode {
	case ir.OpcodeReturn:
		return e.instrReturn()
	case ir.OpcodeJump:
		e.line("br label %%pc%d", in.CxIrInstructionM)
		return nil
	case ir.OpcodeJumpIf:
		v, err := e.load(in, 0, "i8", 1)
		if err != nil {
			return err
		}
		c := e.localNew()
		e.line("%s = icmp ne i8 %s, 0", c, v)
		e.line("br i1 %s, label %%pc%d, label %%pc%d", c, in.CxIrInstructionM, in.CxIrInstructionN)
		return nil
	case ir.OpcodeZero:
		p, err := e.ptr(in, 0, in.CxIrInstructionN)
		if err != nil {
			return err
		}
		e.line("call void @llvm.memset.p0.i64(ptr %s, i8 0, i64 %d, i1 false)", p, in.CxIrInstructionN)
		return nil
	case ir.OpcodeMove:
		if offset, inFrame := operand(in, 0); in.CxIrInstructionN <= 8 {
			if v, found := e.constant(offset, inFrame, valueType(in.CxIrInstructionN), in.CxIrInstructionN); found {
				return e.store(in, 2, valueType(in.CxIrInstructionN), in.CxIrInstructionN, v)
			}
		}
		src, err := e.ptr(in, 0, in.CxIrInstructionN)
		if err != nil {
			return err
		}
		dst, err := e.ptr(in, 2, in.CxIrInstructionN)
		if err != nil {
			return err
		}
		e.copyBytes(dst, src, in.CxIrInstructionN)
		return nil
	case ir.OpcodeCallFrame:
		return e.instrCallFrame(pc, in)
	case ir.OpcodeCallArg:
		if !e.call.pendingCallActive {
			return fmt.Errorf("argument outside a call")
		}
		v, err := e.load(in, 0, valueType(in.CxIrInstructionN), in.CxIrInstructionN)
		if err != nil {
			return err
		}
		e.call.pendingCallArgs[in.CxIrInstructionC] = v
		e.call.pendingCallSizes[in.CxIrInstructionC] = in.CxIrInstructionN
		return nil
	case ir.OpcodeI32Constant:
		return e.store(in, 2, "i32", 4, llvmValueText(strconv.FormatInt(int64(int32(in.CxIrInstructionM)), 10)))
	case ir.OpcodeCall:
		return e.instrCall(in)
	case ir.OpcodeCallResult:
		return e.instrCallResult(in)
	case ir.OpcodeAddressIndexStatic, ir.OpcodeAddressIndex,
		ir.OpcodeAddressDerefStatic, ir.OpcodeAddressDeref,
		ir.OpcodeAddressLoad, ir.OpcodeAddressStore,
		ir.OpcodeAddressOf, ir.OpcodeAddressPointer:
		return e.instrAddress(pc, in)
	case ir.OpcodePrintText, ir.OpcodePrintStr, ir.OpcodePrintValue, ir.OpcodeTestEqual, ir.OpcodeOutputHandOff, ir.OpcodeOutputFlush:
		e.stats.CxIrLlvmModuleInstructionCountsRuntime++
		return e.instrRuntime(pc, in)
	}
	fact := &opcodeFacts[in.CxIrInstructionOpcode]
	if fact.OpcodeFactName == "" {
		return fmt.Errorf("opcode %d not compiled", in.CxIrInstructionOpcode)
	}
	return e.instrScalar(pc, in, fact)
}

func (e *emitter) instrReturn() error {
	fn := e.currentFunction
	if len(fn.CxIrFunctionOutputs) == 0 {
		e.line("ret void")
		return nil
	}
	rt := e.returnType(fn)
	if len(fn.CxIrFunctionOutputs) == 1 {
		slot := fn.CxIrFunctionOutputs[0]
		p, err := e.ptrAt(slot.CxIrFunctionSlotOffset, true, slot.CxIrFunctionSlotSizeBytes)
		if err != nil {
			return err
		}
		v := e.localNew()
		e.line("%s = load %s, ptr %s, align 1", v, rt, p)
		e.line("ret %s %s", rt, v)
		return nil
	}
	aggregate := llvmValueText("undef")
	for i, slot := range fn.CxIrFunctionOutputs {
		p, err := e.ptrAt(slot.CxIrFunctionSlotOffset, true, slot.CxIrFunctionSlotSizeBytes)
		if err != nil {
			return err
		}
		v := e.localNew()
		e.line("%s = load %s, ptr %s, align 1", v, valueType(slot.CxIrFunctionSlotSizeBytes), p)
		next := e.localNew()
		e.line("%s = insertvalue %s %s, %s %s, %d", next, rt, aggregate, valueType(slot.CxIrFunctionSlotSizeBytes), v, i)
		aggregate = next
	}
	e.line("ret %s %s", rt, aggregate)
	return nil
}

func (e *emitter) instrCallFrame(pc uint32, in *ir.CxIrInstruction) error {
	if e.call.pendingCallActive {
		return fmt.Errorf("nested call")
	}
	e.call = pendingCall{pendingCallActive: true, pendingCallFrame: in.CxIrInstructionN, pendingCallArgs: map[uint32]llvmValueText{}, pendingCallSizes: map[uint32]uint32{}}
	if !e.framePointerCheck {
		return nil
	}
	end := e.localNew()
	e.line("%s = add i64 %%fp64, %d", end, uint64(e.currentFunction.CxIrFunctionFrameSizeBytes)+uint64(in.CxIrInstructionN))
	s := e.localNew()
	e.line("%s = icmp ugt i64 %s, %d", s, end, e.image.CxIrImageStackSizeBytes)
	e.check(s, CxIrLlvmModuleRunStopCodeStackOverflow, pc)
	return nil
}

func (e *emitter) instrCall(in *ir.CxIrInstruction) error {
	callee := &e.image.CxIrImageFunctions[in.CxIrInstructionM]
	if len(callee.CxIrFunctionCode) == 0 {
		return fmt.Errorf("call of %s, which has no code", e.image.CxIrImageFunctionNames[in.CxIrInstructionM])
	}
	if callee.CxIrFunctionFrameSizeBytes != e.call.pendingCallFrame {
		return fmt.Errorf("call frame %d, callee frame %d", e.call.pendingCallFrame, callee.CxIrFunctionFrameSizeBytes)
	}
	var args []llvmOperandText
	if e.layouts[in.CxIrInstructionM].funcLayoutFramePointer {
		args = append(args, "i32 %sp")
	}
	used := 0
	for _, slot := range callee.CxIrFunctionInputs {
		typ := valueType(slot.CxIrFunctionSlotSizeBytes)
		if v, found := e.call.pendingCallArgs[slot.CxIrFunctionSlotOffset]; found {
			if e.call.pendingCallSizes[slot.CxIrFunctionSlotOffset] != slot.CxIrFunctionSlotSizeBytes {
				return fmt.Errorf("argument size %d for a slot of %d", e.call.pendingCallSizes[slot.CxIrFunctionSlotOffset], slot.CxIrFunctionSlotSizeBytes)
			}
			args = append(args, llvmOperand(typ, v))
			used++
			continue
		}
		args = append(args, llvmOperand(typ, zeroValue(slot.CxIrFunctionSlotSizeBytes)))
	}
	if used != len(e.call.pendingCallArgs) {
		return fmt.Errorf("argument outside the callee inputs")
	}
	rt := e.returnType(callee)
	// A function that cannot return without recursing again keeps its calls
	// off the tail, so it reaches the stack guard instead of looping.
	call := "call"
	if e.layouts[e.function].funcLayoutCycleEndless && e.callGraph.CallGraphCycle[in.CxIrInstructionM] {
		call = "notail call"
	}
	if rt == "void" {
		e.line("%s void %s(%s)", call, e.funcName(in.CxIrInstructionM), llvmListJoin(args))
		e.callResult = ""
	} else {
		e.callResult = e.localNew()
		e.line("%s = %s %s %s(%s)", e.callResult, call, rt, e.funcName(in.CxIrInstructionM), llvmListJoin(args))
	}
	e.resultOf = in.CxIrInstructionM
	e.resultBlock = false
	e.call = pendingCall{}
	return nil
}

func (e *emitter) instrCallResult(in *ir.CxIrInstruction) error {
	if e.resultBlock {
		return e.instrLibraryResult(in)
	}
	callee := &e.image.CxIrImageFunctions[e.resultOf]
	for i, slot := range callee.CxIrFunctionOutputs {
		if slot.CxIrFunctionSlotOffset != in.CxIrInstructionA {
			continue
		}
		if slot.CxIrFunctionSlotSizeBytes != in.CxIrInstructionN {
			return fmt.Errorf("result size %d of a slot of %d", in.CxIrInstructionN, slot.CxIrFunctionSlotSizeBytes)
		}
		if len(callee.CxIrFunctionOutputs) == 1 {
			return e.store(in, 2, valueType(slot.CxIrFunctionSlotSizeBytes), slot.CxIrFunctionSlotSizeBytes, e.callResult)
		}
		v := e.localNew()
		e.line("%s = extractvalue %s %s, %d", v, e.returnType(callee), e.callResult, i)
		return e.store(in, 2, valueType(slot.CxIrFunctionSlotSizeBytes), slot.CxIrFunctionSlotSizeBytes, v)
	}
	return fmt.Errorf("result %d is not a callee output", in.CxIrInstructionA)
}

func (e *emitter) instrAddress(pc uint32, in *ir.CxIrInstruction) error {
	op := in.CxIrInstructionOpcode
	switch op {
	case ir.OpcodeAddressIndexStatic, ir.OpcodeAddressIndex:
		var base llvmValueText
		if producer, local := e.addressProducerLocal(pc); local && op == ir.OpcodeAddressIndexStatic {
			offset, _ := operand(in, 0)
			r := e.addressRegionOf(&e.layouts[e.function], producer.addressProducerRegion)
			base = llvmValueText(strconv.FormatUint(uint64(offset-r.regionStart), 10))
		} else if op == ir.OpcodeAddressIndexStatic {
			base = e.vmAddress(in, 0)
		} else {
			slot, err := e.load(in, 0, "i32", 4)
			if err != nil {
				return err
			}
			base = e.localNew()
			e.line("%s = add i32 %s, %d", base, slot, in.CxIrInstructionM)
		}
		index, err := e.load(in, 1, "i32", 4)
		if err != nil {
			return err
		}
		e.checkIndex(index, in.CxIrInstructionAux, pc)
		product := e.localNew()
		e.line("%s = mul i32 %s, %d", product, index, in.CxIrInstructionN)
		sum := e.localNew()
		e.line("%s = add i32 %s, %s", sum, base, product)
		return e.store(in, 2, "i32", 4, sum)
	case ir.OpcodeAddressDerefStatic, ir.OpcodeAddressDeref:
		var p llvmValueText
		if op == ir.OpcodeAddressDerefStatic {
			var err error
			if p, err = e.ptr(in, 0, pointerSizeBytes); err != nil {
				return err
			}
		} else {
			slot, err := e.load(in, 0, "i32", 4)
			if err != nil {
				return err
			}
			p = e.addressAt(slot, in.CxIrInstructionM, pointerSizeBytes, pc)
		}
		v := e.localNew()
		e.line("%s = load %s, ptr %s, align 1", v, valueType(pointerSizeBytes), p)
		bad := e.localNew()
		e.line("%s = icmp uge %s %s, %d", bad, valueType(pointerSizeBytes), v, e.dataEnd)
		e.check(bad, CxIrLlvmModuleRunStopCodeAddressInvalid, pc)
		return e.store(in, 2, "i32", 4, e.pointerTo32(v))
	case ir.OpcodeAddressLoad:
		slot, err := e.load(in, 0, "i32", 4)
		if err != nil {
			return err
		}
		src := e.addressAt(slot, in.CxIrInstructionM, in.CxIrInstructionN, pc)
		dst, err := e.ptr(in, 2, in.CxIrInstructionN)
		if err != nil {
			return err
		}
		e.copyBytes(dst, src, in.CxIrInstructionN)
		return nil
	case ir.OpcodeAddressStore:
		slot, err := e.load(in, 2, "i32", 4)
		if err != nil {
			return err
		}
		dst := e.addressAt(slot, in.CxIrInstructionM, in.CxIrInstructionN, pc)
		src, err := e.ptr(in, 0, in.CxIrInstructionN)
		if err != nil {
			return err
		}
		e.copyBytes(dst, src, in.CxIrInstructionN)
		return nil
	}
	var v llvmValueText
	if op == ir.OpcodeAddressOf {
		v = e.vmAddress(in, 0)
	} else {
		slot, err := e.load(in, 0, "i32", 4)
		if err != nil {
			return err
		}
		v = e.localNew()
		e.line("%s = add i32 %s, %d", v, slot, in.CxIrInstructionM)
	}
	if pointerSizeBytes != 4 {
		t := e.localNew()
		e.line("%s = zext i32 %s to %s", t, v, valueType(pointerSizeBytes))
		v = t
	}
	return e.store(in, 2, valueType(pointerSizeBytes), pointerSizeBytes, v)
}

// instrRuntime emits the instructions that only the runtime runs: the
// prints, test and the output hand off and flush.
func (e *emitter) instrRuntime(pc uint32, in *ir.CxIrInstruction) error {
	switch in.CxIrInstructionOpcode {
	case ir.OpcodeOutputHandOff:
		e.declarationAdd("cx_rt_output_hand_off", "declare void @cx_rt_output_hand_off() nounwind")
		e.line("call void @cx_rt_output_hand_off()")
		return nil
	case ir.OpcodeOutputFlush:
		e.declarationAdd("cx_rt_output_flush", "declare void @cx_rt_output_flush() nounwind")
		e.line("call void @cx_rt_output_flush()")
		return nil
	case ir.OpcodePrintText:
		e.declarationAdd("cx_rt_print_text", "declare void @cx_rt_print_text(ptr, i32) nounwind")
		p := e.localNew()
		e.line("%s = getelementptr inbounds i8, ptr @cx_text, i64 %d", p, in.CxIrInstructionN)
		e.line("call void @cx_rt_print_text(ptr %s, i32 %d)", p, in.CxIrInstructionM)
		return nil
	case ir.OpcodePrintStr:
		v, err := e.load(in, 0, valueType(pointerSizeBytes), pointerSizeBytes)
		if err != nil {
			return err
		}
		e.declarationAdd("cx_rt_print_str", "declare i32 @cx_rt_print_str(ptr, i32, i32, i32, i32) nounwind")
		ok := e.localNew()
		e.line("%s = call i32 @cx_rt_print_str(ptr @cx_mem, i32 %d, i32 %d, i32 %s, i32 %d)", ok, e.dataEnd, pointerSizeBytes, e.pointerTo32(v), in.CxIrInstructionN)
		bad := e.localNew()
		e.line("%s = icmp eq i32 %s, 0", bad, ok)
		e.check(bad, CxIrLlvmModuleRunStopCodeAddressInvalid, pc)
		return nil
	case ir.OpcodePrintValue:
		code := valuetypes.CxTypeCode(in.CxIrInstructionM)
		typeSizeBytes := typeSize(code)
		if typeSizeBytes == 0 {
			return fmt.Errorf("printvalue of type code %d", code)
		}
		typ := typeLlvm(code)
		v, err := e.load(in, 0, typ, typeSizeBytes)
		if err != nil {
			return err
		}
		function := SymbolName("cx_rt_print_value_" + string(code.TypeName()))
		param := typ + extension(code)
		e.declarationAdd(function, "declare void @%s(%s, i32) nounwind", function, param)
		e.line("call void @%s(%s %s, i32 %d)", function, param, v, in.CxIrInstructionN)
		return nil
	}
	a, err := e.ptr(in, 0, in.CxIrInstructionN)
	if err != nil {
		return err
	}
	b, err := e.ptr(in, 1, in.CxIrInstructionM)
	if err != nil {
		return err
	}
	testDescriptionPointer, err := e.load(in, 2, valueType(pointerSizeBytes), pointerSizeBytes)
	if err != nil {
		return err
	}
	file, lineSourceIndex := e.where(pc)
	where := e.str(llvmStringConstantText(fmt.Sprintf("%s: %d", file, lineSourceIndex)))
	e.declarationAdd("cx_rt_test_equal", "declare void @cx_rt_test_equal(ptr, i32, ptr, i32, ptr, i32, i32, i32, ptr) nounwind")
	e.line("call void @cx_rt_test_equal(ptr %s, i32 %d, ptr %s, i32 %d, ptr @cx_mem, i32 %d, i32 %d, i32 %s, ptr %s)",
		a, in.CxIrInstructionN, b, in.CxIrInstructionM, e.dataEnd+e.image.CxIrImageScratchSizeBytes, pointerSizeBytes, e.pointerTo32(testDescriptionPointer), where)
	return nil
}

// instrScalar emits a scalar opcode as its template, or as a call of its
// runtime function when it has none.
func (e *emitter) instrScalar(pc uint32, in *ir.CxIrInstruction, fact *OpcodeFact) error {
	operandType := typeLlvm(fact.OpcodeFactType)
	typeSizeBytes := typeSize(fact.OpcodeFactType)
	a, err := e.load(in, 0, operandType, typeSizeBytes)
	if err != nil {
		return err
	}
	var b llvmValueText
	if fact.OpcodeFactInputs == 2 {
		if b, err = e.load(in, 1, operandType, typeSizeBytes); err != nil {
			return err
		}
	}
	if fact.OpcodeFactTemplate != "" && !e.options.CxIrLlvmModuleOptionsFallbackOnly {
		e.stats.CxIrLlvmModuleInstructionCountsInline[in.CxIrInstructionOpcode]++
		r := e.localNew()
		e.expand(fact, a, b, r, pc)
		return e.store(in, 2, typeLlvm(fact.OpcodeFactResult), typeSize(fact.OpcodeFactResult), r)
	}
	e.stats.CxIrLlvmModuleInstructionCountsFallback[in.CxIrInstructionOpcode]++
	function := FallbackName(in.CxIrInstructionOpcode)
	param := operandType + extension(fact.OpcodeFactType)
	params := []llvmTypeText{param}
	args := []llvmOperandText{llvmOperand(param, a)}
	if b != "" {
		params = append(params, param)
		args = append(args, llvmOperand(param, b))
	}
	if fallbackStops(fact) {
		params = append(params, "ptr")
		args = append(args, llvmOperand("ptr", e.str(e.stopText(pc, CxIrLlvmModuleRunStopCodeDivideByZero))))
	}
	if fact.OpcodeFactResult == valuetypes.CxTypeCodeUndefined {
		e.declarationAdd(function, "declare void @%s(%s) nounwind", function, llvmListJoin(params))
		e.line("call void @%s(%s)", function, llvmListJoin(args))
		return nil
	}
	resultType := typeLlvm(fact.OpcodeFactResult)
	resultSignature := llvmTypeText(strings.TrimPrefix(string(extension(fact.OpcodeFactResult))+" ", " ")) + resultType
	attributes := llvmDeclarationText("nounwind willreturn memory(none)")
	if fallbackStops(fact) {
		attributes = "nounwind"
	}
	e.declarationAdd(function, "declare %s @%s(%s) %s", resultSignature, function, llvmListJoin(params), attributes)
	r := e.localNew()
	e.line("%s = call %s @%s(%s)", r, resultSignature, function, llvmListJoin(args))
	return e.store(in, 2, resultType, typeSize(fact.OpcodeFactResult), r)
}

// dataRuns returns the runs of the data segment that are not zero, as
// [start, end) offsets into ImageData, joining runs less than 64 bytes apart.
func (e *emitter) dataRuns() [][2]int {
	segment := e.image.CxIrImageInitialMemory
	var runs [][2]int
	for i := 0; i < len(segment); i++ {
		if segment[i] == 0 {
			continue
		}
		if n := len(runs); n > 0 && i-runs[n-1][1] < 64 {
			runs[n-1][1] = i + 1
			continue
		}
		runs = append(runs, [2]int{i, i + 1})
	}
	return runs
}

// readOnlyMark marks the bytes of CxIrImageReadOnly.
func (e *emitter) readOnlyMark() {
	start := e.image.CxIrImageInitialMemoryStart
	e.readOnly = make([]bool, len(e.image.CxIrImageInitialMemory))
	for _, span := range e.image.CxIrImageReadOnly {
		for address := max(span.CxIrAddressRangeStart, start); address < span.CxIrAddressRangeEnd && address < e.dataEnd; address++ {
			e.readOnly[address-start] = true
		}
	}
}

// constant returns the value of sizeBytes bytes at the absolute address offset
// as an LLVM constant of typ, false when the bytes are not a literal.
func (e *emitter) constant(offset uint32, inFrame bool, typ llvmTypeText, sizeBytes uint32) (llvmValueText, bool) {
	if inFrame || sizeBytes > 8 || offset < e.image.CxIrImageInitialMemoryStart || offset+sizeBytes > e.dataEnd {
		return "", false
	}
	for address := offset; address < offset+sizeBytes; address++ {
		if !e.readOnly[address-e.image.CxIrImageInitialMemoryStart] {
			return "", false
		}
	}
	var v uint64
	for i := uint32(0); i < sizeBytes; i++ {
		v |= uint64(e.image.CxIrImageInitialMemory[offset-e.image.CxIrImageInitialMemoryStart+i]) << (8 * i)
	}
	switch typ {
	case "float":
		t := e.localNew()
		e.line("%s = bitcast i32 %d to float", t, int32(uint32(v)))
		return t, true
	case "double":
		t := e.localNew()
		e.line("%s = bitcast i64 %d to double", t, int64(v))
		return t, true
	}
	switch sizeBytes {
	case 1:
		return llvmValueText(strconv.Itoa(int(int8(v)))), true
	case 2:
		return llvmValueText(strconv.Itoa(int(int16(v)))), true
	case 4:
		return llvmValueText(strconv.Itoa(int(int32(v)))), true
	case 8:
		return llvmValueText(strconv.FormatInt(int64(v), 10)), true
	}
	return "", false
}

// expand writes the template of fact with its placeholders filled, a and b
// the operands and r the result.
func (e *emitter) expand(fact *OpcodeFact, a, b, r llvmValueText, pc uint32) {
	operandType := typeLlvm(fact.OpcodeFactType)
	bits := 8 * typeSize(fact.OpcodeFactType)
	floatSuffix := map[valuetypes.CxTypeCode]llvmTypeText{valuetypes.CxTypeCodeF32: "f32", valuetypes.CxTypeCodeF64: "f64"}[fact.OpcodeFactType]
	pairs := []string{"{a}", string(a), "{b}", string(b), "{r}", string(r), "{T}", string(operandType), "{R}", string(typeLlvm(fact.OpcodeFactResult)), "{F}", string(floatSuffix),
		"{W1}", strconv.Itoa(int(bits) - 1), "{W}", strconv.Itoa(int(bits))}
	for i := 1; i <= 9; i++ {
		key := "{t" + strconv.Itoa(i) + "}"
		if strings.Contains(string(fact.OpcodeFactTemplate), key) {
			pairs = append(pairs, key, string(e.localNew()))
		}
	}
	text := strings.NewReplacer(pairs...).Replace(string(fact.OpcodeFactTemplate))
	for _, line := range strings.Split(text, "\n") {
		if check, found := strings.CutPrefix(line, "check "); found {
			condition, stop, _ := strings.Cut(check, " ")
			assert.SharedInvariantTrue(stop == "DivideByZero", assert.ViolationText("llvm: template stop "+stop))
			e.check(llvmValueText(condition), CxIrLlvmModuleRunStopCodeDivideByZero, pc)
			continue
		}
		e.line("%s", line)
	}
	for _, intrinsic := range llvmIntrinsics {
		if !strings.Contains(text, "@"+string(intrinsic)+".") {
			continue
		}
		switch intrinsic {
		case "llvm.fabs":
			e.declarationAdd(intrinsic+"."+SymbolName(floatSuffix), "declare %s @%s.%s(%s)", operandType, intrinsic, floatSuffix, operandType)
		case "llvm.abs":
			e.declarationAdd(intrinsic+"."+SymbolName(operandType), "declare %s @%s.%s(%s, i1)", operandType, intrinsic, operandType, operandType)
		default:
			e.declarationAdd(intrinsic+"."+SymbolName(operandType), "declare %s @%s.%s(%s, %s)", operandType, intrinsic, operandType, operandType, operandType)
		}
	}
}
