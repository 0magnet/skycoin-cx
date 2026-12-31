package ir

// CxIrImageStoreRoom bounds an CxIrImageStore, fixed before the run so no call
// allocates (decision D153). Every count but the names is per image.
type CxIrImageStoreRoom struct {
	CxIrImageStoreRoomImages             int
	CxIrImageStoreRoomFunctions          int
	CxIrImageStoreRoomInstructions       int
	CxIrImageStoreRoomSlots              int
	CxIrImageStoreRoomLines              int
	CxIrImageStoreRoomLocalVariables     int
	CxIrImageStoreRoomSpans              int
	CxIrImageStoreRoomFileNames          int
	CxIrImageStoreRoomLocalVariableNames int
	CxIrImageStoreRoomSegmentBytes       int
	CxIrImageStoreRoomTextBytes          int
	CxIrImageStoreRoomNames              int
	CxIrImageStoreRoomNameBytes          int
}
