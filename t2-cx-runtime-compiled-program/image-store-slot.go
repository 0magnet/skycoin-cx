package ir

// imageStoreSlot is one writable image and the fixed arrays its tables are
// slices of.
type imageStoreSlot struct {
	slotImage            CxIrImage
	slotFunctions        []CxIrFunction
	slotInstructions     []CxIrInstruction
	slotInstructionCount int
	slotSlots            []CxIrFunctionSlot
	slotSlotCount        int
	slotLines            []CxIrSourceLine
	slotLocals           []CxIrLocalVariable
	slotSpans            []CxIrAddressRange
	slotNames            imageStoreNames
	slotNameRoom         imageStoreNames
	slotSegment          []byte
	slotText             []byte
	slotRunning          bool
	slotUsed             bool
	slotGeneration       uint32
}

// slotsRead reads a slot table into the slot array of slot.
func (slot *imageStoreSlot) slotsRead(reader *imageFileReader) ([]CxIrFunctionSlot, bool) {
	count := int(reader.countRead(8))
	if slot.slotSlotCount+count > len(slot.slotSlots) {
		return nil, false
	}
	slots := slot.slotSlots[slot.slotSlotCount : slot.slotSlotCount+count : slot.slotSlotCount+count]
	slot.slotSlotCount += count
	for i := range slots {
		slots[i] = CxIrFunctionSlot{CxIrFunctionSlotOffset: reader.uint32Read(), CxIrFunctionSlotSizeBytes: reader.uint32Read()}
	}
	return slots, true
}
