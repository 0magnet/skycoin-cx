// Package printer produces the text of runtime errors once a run has
// returned, from the data the old loop and vm record, see #413.
package printer

import (
	"fmt"
	"strconv"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
)

// ErrorHeaderText is "error: file:line", the start of a runtime error.
type ErrorHeaderText string

// ErrorHeader returns "error: file:line", the start of an error.
func ErrorHeader(fileName ast.CXSourceFilePathText, lineSourceIndex int) ErrorHeaderText {
	return "error: " + ErrorHeaderText(fileName) + ":" + ErrorHeaderText(strconv.FormatInt(int64(lineSourceIndex), 10))
}

// RuntimeErrorPrint prints the runtime error recorded in
// prgrm.ProgramRun.CxIrRunRuntimeError and returns its exit code. The record must be raised.
func RuntimeErrorPrint(prgrm *ast.CXProgram) int {
	record := &prgrm.ProgramRun.CxIrRunRuntimeError
	call := prgrm.ProgramRun.CxIrRunCallStack[record.RuntimeErrorRecordCall]
	cxLine, _ := prgrm.PreviousCXLineGet(prgrm.CxIrState.CxIrStateCXFunctionFindOrRunEnd(call.Function).Expressions, record.RuntimeErrorRecordLine)
	fileName := prgrm.CXProgramSourceFileText(cxLine.FileName)

	if record.RuntimeErrorRecordAssertLine {
		fmt.Fprintf(prgrm.ProgramStdoutWriterOf(), "%s : %d, %s\n", fileName, cxLine.LineSourceIndex, printerHeapBytes(prgrm, record.RuntimeErrorRecordAssertTextPointer))
	}

	fmt.Fprintf(prgrm.ProgramStdoutWriterOf(), "%s, %s, %v", ErrorHeader(fileName, cxLine.LineSourceIndex), ast.ErrorString(record.RuntimeErrorRecordCode), record.RuntimeErrorRecordPanicValue)

	if record.RuntimeErrorRecordStackPrint {
		StackPrint(prgrm)
	}
	return record.RuntimeErrorRecordCode
}

// printerHeapBytes returns the bytes of the CX string at heapOffset, nil
// for the empty string, as types.ObjectRead reads them.
func printerHeapBytes(prgrm *ast.CXProgram, heapOffset valuetypes.CxMemoryAddress) []byte {
	if heapOffset != 0 && heapOffset.CxMemoryAddressValidCheckFof() {
		return valuetypes.ObjectPayloadRead(prgrm.Memory, heapOffset)
	}
	return nil
}

func OpDebugPrintStack(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	StackPrint(prgrm)
}
