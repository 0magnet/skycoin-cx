package ir

// CxIrFunctionSlot is the byte layout of one function input or output in its frame.
type CxIrFunctionSlot struct {
	CxIrFunctionSlotOffset    uint32
	CxIrFunctionSlotSizeBytes uint32
}
