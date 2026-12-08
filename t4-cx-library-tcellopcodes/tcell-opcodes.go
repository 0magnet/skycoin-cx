//go:build !notcell

package tcellopcodes

import (
	"github.com/skycoin/skycoin-cx/t3-cx-core-ast"
)

// The handlers of the opcodes 1014 to 1026, which TcellOpcodeDispatch runs on
// the old loop. They have no vm form, so a program that calls one runs on the
// old loop under --executor=auto.

// VIOLATION STRHOT-377: B, the problem of tcell is a Go string, copied into the program strs, #412.
func OpTcellScreenOpen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	opened, problem := ScreenOpen()
	outputs[0].BoolSet(prgrm, opened)
	outputs[1].StrBytesSet(prgrm, []byte(problem))
}

// VIOLATION STRHOT-378: B, the problem of tcell is a Go string, copied into the program strs, #412.
func OpTcellScreenOpenSimulated(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	opened, problem := ScreenOpenSimulated(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm))
	outputs[0].BoolSet(prgrm, opened)
	outputs[1].StrBytesSet(prgrm, []byte(problem))
}

func OpTcellScreenClose(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	ScreenClose()
}

func OpTcellScreenSizeGet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	columns, rows := ScreenSizeGet()
	outputs[0].I32Set(prgrm, columns)
	outputs[1].I32Set(prgrm, rows)
}

func OpTcellScreenClear(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	ScreenClear()
}

func OpTcellScreenShow(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	ScreenShow()
}

func OpTcellScreenRedraw(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	ScreenRedraw()
}

func OpTcellCursorHide(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CursorHide()
}

// VIOLATION STRHOT-379: B, tcell takes the text of a cell as a Go string, #412.
func OpTcellCellSet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	CellSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), string(inputs[2].StrBytesGet(prgrm)), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm), inputs[5].I32Get(prgrm))
}

// VIOLATION STRHOT-380: B, tcell gives the text of a cell as a Go string, copied into the program strs, #412.
func OpTcellCellGet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	text, foreground, background, attributes := CellGet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm))
	outputs[0].StrBytesSet(prgrm, []byte(text))
	outputs[1].I32Set(prgrm, foreground)
	outputs[2].I32Set(prgrm, background)
	outputs[3].I32Set(prgrm, attributes)
}

// VIOLATION STRHOT-381: B, tcell takes the text as a Go string, #412.
func OpTcellTextSet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	TextSet(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), string(inputs[2].StrBytesGet(prgrm)), inputs[3].I32Get(prgrm), inputs[4].I32Get(prgrm), inputs[5].I32Get(prgrm))
}

func OpTcellEventRead(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	kind, key, character, modifiers, columns, rows := EventRead(inputs[0].I32Get(prgrm))
	outputs[0].I32Set(prgrm, kind)
	outputs[1].I32Set(prgrm, key)
	outputs[2].I32Set(prgrm, character)
	outputs[3].I32Set(prgrm, modifiers)
	outputs[4].I32Set(prgrm, columns)
	outputs[5].I32Set(prgrm, rows)
}

func OpTcellEventKeyPost(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	EventKeyPost(inputs[0].I32Get(prgrm), inputs[1].I32Get(prgrm), inputs[2].I32Get(prgrm))
}
