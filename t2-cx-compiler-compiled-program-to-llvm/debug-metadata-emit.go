package llvm

import (
	"fmt"
	"strings"

	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// debugString quotes text as an LLVM metadata string.
func debugString(text ir.CxIrImageNameText) debugMetadataStringText {
	return debugMetadataStringText(llvmBytes([]byte(text))[1:])
}

// debugFunction starts the subprogram of function funcIndex and returns the
// attachment of its define.
func (e *emitter) debugFunction(funcIndex uint32, fn *ir.CxIrFunction) llvmAttachmentText {
	d := e.debug
	if d == nil {
		return ""
	}
	file, line := uint32(0), uint32(0)
	if fn.CxIrFunctionLineCount > 0 {
		first := e.image.CxIrImageLines[fn.CxIrFunctionLineFirst]
		file, line = first.CxIrSourceLineFile, first.CxIrSourceLineSourceIndex
	}
	fileNodeIndex := d.file(e.image, file)
	d.debugSubprogram = d.nodeAdd("distinct !DISubprogram(name: %s, scope: !%d, file: !%d, line: %d, type: !%d, scopeLine: %d, spFlags: DISPFlagDefinition | DISPFlagOptimized, unit: !%d)",
		debugString(e.image.CxIrImageFunctionNames[funcIndex]), fileNodeIndex, fileNodeIndex, line, d.debugRoutine, line, d.debugUnit)
	d.debugCurrent = d.location(line)
	return llvmAttachmentText(fmt.Sprintf(" !dbg !%d", d.debugSubprogram))
}

// debugPc moves the current location to the line of pc.
func (e *emitter) debugPc(pc uint32) {
	if e.debug == nil {
		return
	}
	if line, found := ir.CxIrSourceLineAtProgramCounterReadFof(e.image, e.function, pc); found {
		e.debug.debugCurrent = e.debug.location(line.CxIrSourceLineSourceIndex)
	}
}

// debugLocals declares the variables of fn kept in allocas.
func (e *emitter) debugLocals(fn *ir.CxIrFunction) {
	d := e.debug
	if d == nil {
		return
	}
	locals := e.image.CxIrImageLocalVariables[fn.CxIrFunctionLocalVariableFirst : fn.CxIrFunctionLocalVariableFirst+fn.CxIrFunctionLocalVariableCount]
	file := uint32(0)
	if fn.CxIrFunctionLineCount > 0 {
		file = e.image.CxIrImageLines[fn.CxIrFunctionLineFirst].CxIrSourceLineFile
	}
	for _, local := range locals {
		localName := e.image.CxIrImageLocalVariableNames[local.CxIrLocalVariableName]
		i := find(e.frame, local.CxIrLocalVariableOffset)
		if localName == "" || i < 0 || e.frame[i].regionShadow {
			continue
		}
		typeNodeIndex := d.typeOf(local.CxIrLocalVariableType, e.image.CxIrImageLocalVariableNames[local.CxIrLocalVariableTypeName], local.CxIrLocalVariableSizeBytes)
		variable := d.nodeAdd("!DILocalVariable(name: %s, scope: !%d, file: !%d, type: !%d)", debugString(localName), d.debugSubprogram, d.file(e.image, file), typeNodeIndex)
		expression := debugMetadataNodeText("!DIExpression()")
		if offset := local.CxIrLocalVariableOffset - e.frame[i].regionStart; offset > 0 {
			expression = debugMetadataNodeText(fmt.Sprintf("!DIExpression(DW_OP_plus_uconst, %d)", offset))
		}
		e.declarationAdd("llvm.dbg.declare", "declare void @llvm.dbg.declare(metadata, metadata, metadata)")
		e.line("call void @llvm.dbg.declare(metadata ptr %s, metadata !%d, metadata %s)", e.frame[i].regionName, variable, expression)
	}
}

// debugModule writes the metadata and the module flags.
func (e *emitter) debugModule() {
	d := e.debug
	if d == nil || d.debugUnit == 0 {
		return
	}
	var b strings.Builder
	for i, text := range d.debugMeta {
		fmt.Fprintf(&b, "!%d = %s\n", i+1, text)
	}
	flags := len(d.debugMeta) + 1
	fmt.Fprintf(&b, "!llvm.dbg.cu = !{!%d}\n!llvm.module.flags = !{!%d, !%d}\n", d.debugUnit, flags, flags+1)
	fmt.Fprintf(&b, "!%d = !{i32 7, !\"Dwarf Version\", i32 4}\n!%d = !{i32 2, !\"Debug Info Version\", i32 3}\n", flags, flags+1)
	e.out.WriteString(b.String())
}

// debugEntry starts the subprogram of the entry function main, which calls
// *init and main, so inlined functions keep their debug information.
func (e *emitter) debugEntry() llvmAttachmentText {
	if e.debug == nil {
		return ""
	}
	if e.image.CxIrImageEntryMain == ir.CxIrImageFunctionIndexNone {
		e.debug.debugCurrent = 0
		return ""
	}
	return e.debugFunction(e.image.CxIrImageEntryMain, &e.image.CxIrImageFunctions[e.image.CxIrImageEntryMain])
}
