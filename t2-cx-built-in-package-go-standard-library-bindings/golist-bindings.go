package gostd

import (
	"container/list"

	ast "github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"
	extension "github.com/skycoin/skycoin-cx/t2-cx-built-in-package-go-functions-callable-from-cx"
)

// golistFunctions are the functions of container/list that CX calls as sys/golist.
func golistFunctions() []extension.RegisteredFunctionDefinition {
	return []extension.RegisteredFunctionDefinition{
		{RegisteredFunctionDefinitionName: "golist.ElementNew", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistElementNew},
		{RegisteredFunctionDefinitionName: "golist.ElementNext", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistElementNext},
		{RegisteredFunctionDefinitionName: "golist.ElementPrev", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistElementPrev},
		{RegisteredFunctionDefinitionName: "golist.ElementValue", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistElementValue},
		{RegisteredFunctionDefinitionName: "golist.ElementValueSet", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistElementValueSet},
		{RegisteredFunctionDefinitionName: "golist.ListBack", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListBack},
		{RegisteredFunctionDefinitionName: "golist.ListFront", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListFront},
		{RegisteredFunctionDefinitionName: "golist.ListInit", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListInit},
		{RegisteredFunctionDefinitionName: "golist.ListInsertAfter", RegisteredFunctionDefinitionInputs: "i32 i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListInsertAfter},
		{RegisteredFunctionDefinitionName: "golist.ListInsertBefore", RegisteredFunctionDefinitionInputs: "i32 i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListInsertBefore},
		{RegisteredFunctionDefinitionName: "golist.ListLen", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListLen},
		{RegisteredFunctionDefinitionName: "golist.ListMoveAfter", RegisteredFunctionDefinitionInputs: "i32 i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListMoveAfter},
		{RegisteredFunctionDefinitionName: "golist.ListMoveBefore", RegisteredFunctionDefinitionInputs: "i32 i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListMoveBefore},
		{RegisteredFunctionDefinitionName: "golist.ListMoveToBack", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListMoveToBack},
		{RegisteredFunctionDefinitionName: "golist.ListMoveToFront", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListMoveToFront},
		{RegisteredFunctionDefinitionName: "golist.ListPushBack", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListPushBack},
		{RegisteredFunctionDefinitionName: "golist.ListPushBackList", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListPushBackList},
		{RegisteredFunctionDefinitionName: "golist.ListPushFront", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListPushFront},
		{RegisteredFunctionDefinitionName: "golist.ListPushFrontList", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "", RegisteredFunctionDefinitionRun: opGolistListPushFrontList},
		{RegisteredFunctionDefinitionName: "golist.ListRemove", RegisteredFunctionDefinitionInputs: "i32 i32", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistListRemove},
		{RegisteredFunctionDefinitionName: "golist.New", RegisteredFunctionDefinitionInputs: "", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opGolistNew},
		{RegisteredFunctionDefinitionName: "golist.ReferenceRelease", RegisteredFunctionDefinitionInputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceRelease},
		{RegisteredFunctionDefinitionName: "golist.ReferenceCount", RegisteredFunctionDefinitionOutputs: "i32", RegisteredFunctionDefinitionRun: opObjectReferenceCount},
	}
}

// opGolistElementNew is new(list.Element), a new zero Element, as the package has no constructor.
func opGolistElementNew(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := new(list.Element)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistElementNext is list.Element.Next, func() *Element.
func opGolistElementNext(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.Element)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.Next()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistElementPrev is list.Element.Prev, func() *Element.
func opGolistElementPrev(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.Element)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.Prev()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistElementValue is list.Element.Value, the field Value.
func opGolistElementValue(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.Element)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.Value
	outputs[0].I32Set(prgrm, anyHeldI32(output0))
}

// opGolistElementValueSet is list.Element.Value, set the field Value.
func opGolistElementValueSet(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.Element)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input1 := any(inputs[1].I32Get(prgrm))
	input0.Value = input1
}

// opGolistListBack is list.List.Back, func() *Element.
func opGolistListBack(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	output0 := input0.Back()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListFront is list.List.Front, func() *Element.
func opGolistListFront(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	output0 := input0.Front()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListInit is list.List.Init, func() *List.
func opGolistListInit(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	output0 := input0.Init()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListInsertAfter is list.List.InsertAfter, func(v any, mark *Element) *Element.
func opGolistListInsertAfter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1 := any(inputs[1].I32Get(prgrm))
	input2, found2 := objectReferenceObject(prgrm, inputs[2].I32Get(prgrm)).(*list.Element)
	if !found2 {
		objectReferenceFault(prgrm, inputs[2].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.InsertAfter(input1, input2)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListInsertBefore is list.List.InsertBefore, func(v any, mark *Element) *Element.
func opGolistListInsertBefore(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1 := any(inputs[1].I32Get(prgrm))
	input2, found2 := objectReferenceObject(prgrm, inputs[2].I32Get(prgrm)).(*list.Element)
	if !found2 {
		objectReferenceFault(prgrm, inputs[2].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.InsertBefore(input1, input2)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListLen is list.List.Len, func() int.
func opGolistListLen(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	output0 := input0.Len()
	outputs[0].I32Set(prgrm, int32(output0))
}

// opGolistListMoveAfter is list.List.MoveAfter, func(e *Element, mark *Element).
func opGolistListMoveAfter(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.Element)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input2, found2 := objectReferenceObject(prgrm, inputs[2].I32Get(prgrm)).(*list.Element)
	if !found2 {
		objectReferenceFault(prgrm, inputs[2].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input0.MoveAfter(input1, input2)
}

// opGolistListMoveBefore is list.List.MoveBefore, func(e *Element, mark *Element).
func opGolistListMoveBefore(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.Element)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input2, found2 := objectReferenceObject(prgrm, inputs[2].I32Get(prgrm)).(*list.Element)
	if !found2 {
		objectReferenceFault(prgrm, inputs[2].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input0.MoveBefore(input1, input2)
}

// opGolistListMoveToBack is list.List.MoveToBack, func(e *Element).
func opGolistListMoveToBack(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.Element)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input0.MoveToBack(input1)
}

// opGolistListMoveToFront is list.List.MoveToFront, func(e *Element).
func opGolistListMoveToFront(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.Element)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	input0.MoveToFront(input1)
}

// opGolistListPushBack is list.List.PushBack, func(v any) *Element.
func opGolistListPushBack(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1 := any(inputs[1].I32Get(prgrm))
	output0 := input0.PushBack(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListPushBackList is list.List.PushBackList, func(other *List).
func opGolistListPushBackList(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.List)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input0.PushBackList(input1)
}

// opGolistListPushFront is list.List.PushFront, func(v any) *Element.
func opGolistListPushFront(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1 := any(inputs[1].I32Get(prgrm))
	output0 := input0.PushFront(input1)
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}

// opGolistListPushFrontList is list.List.PushFrontList, func(other *List).
func opGolistListPushFrontList(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.List)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input0.PushFrontList(input1)
}

// opGolistListRemove is list.List.Remove, func(e *Element) any.
func opGolistListRemove(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	input0, found0 := objectReferenceObject(prgrm, inputs[0].I32Get(prgrm)).(*list.List)
	if !found0 {
		objectReferenceFault(prgrm, inputs[0].I32Get(prgrm), (*list.List)(nil))
		return
	}
	input1, found1 := objectReferenceObject(prgrm, inputs[1].I32Get(prgrm)).(*list.Element)
	if !found1 {
		objectReferenceFault(prgrm, inputs[1].I32Get(prgrm), (*list.Element)(nil))
		return
	}
	output0 := input0.Remove(input1)
	outputs[0].I32Set(prgrm, anyHeldI32(output0))
}

// opGolistNew is list.New, func() *List.
func opGolistNew(prgrm *ast.CXProgram, inputs []ast.CXValue, outputs []ast.CXValue) {
	output0 := list.New()
	outputs[0].I32Set(prgrm, objectReferenceAdd(prgrm, output0, output0 == nil))
}
