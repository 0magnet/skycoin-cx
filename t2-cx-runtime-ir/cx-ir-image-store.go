package ir

import (
	"bytes"
	"encoding/binary"

	gidtag "github.com/skycoin/skycoin-cx/t0-cx-core-gidtag"
	"github.com/skycoin/skycoin-cx/t0-cx-core-output"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// The tags of the handles of sys/cxir, see docs/GidVariants.md.
const (
	CxIrImageTag     uint8 = gidtag.CxirImage
	CxIrImageNameTag uint8 = gidtag.CxirName
)

// imageStoreGeneration is the generation of the running image, of every
// name Gid and of a slot never released. A released slot takes the next.
const imageStoreGeneration = 1

// The Gid layout of t1-cx-core-objmodel, bits 0 to 31 the index, 32 to 55
// the generation and 56 to 63 the tag. ir does not import objmodel, which
// brings fmt into cx-core-image, too large for a microcontroller.
const (
	gidGenerationShift = 32
	gidTagShift        = 56
)

func gidTag(gid int64) uint8 {
	return uint8(uint64(gid) >> gidTagShift)
}

func gidGeneration(gid int64) uint32 {
	return uint32(uint64(gid)>>gidGenerationShift) & 0xFFFFFF
}

func gidIndex(gid int64) uint32 {
	return uint32(uint64(gid))
}

// The sizes of the structs sys/cxir declares, packed as CX packs a struct.
const (
	CxIrImageInstructionSizeBytes = CxIrInstructionSizeBytes
	CxIrImageSlotSizeBytes        = 8
	CxIrImageLocalSizeBytes       = 20
	CxIrImageLineSizeBytes        = 12
)

// CxIrImageStoreStackSizeCreated is the stack of an image CxIrImageCreateFon
// makes. Its data segment starts after it.
const CxIrImageStoreStackSizeCreated = 64 << 10

// CxIrImageStoreRoomDefault is the room of a program that calls sys/cxir, about
// 2 MiB.
var CxIrImageStoreRoomDefault = CxIrImageStoreRoom{
	CxIrImageStoreRoomImages:             4,
	CxIrImageStoreRoomFunctions:          256,
	CxIrImageStoreRoomInstructions:       8192,
	CxIrImageStoreRoomSlots:              1024,
	CxIrImageStoreRoomLines:              4096,
	CxIrImageStoreRoomLocalVariables:     4096,
	CxIrImageStoreRoomSpans:              256,
	CxIrImageStoreRoomFileNames:          64,
	CxIrImageStoreRoomLocalVariableNames: 1024,
	CxIrImageStoreRoomSegmentBytes:       64 << 10,
	CxIrImageStoreRoomTextBytes:          16 << 10,
	CxIrImageStoreRoomNames:              4096,
	CxIrImageStoreRoomNameBytes:          64 << 10,
}

// CxIrImageStore holds the images a CX program builds or decodes with sys/cxir
// and the names it reads, all in room fixed before the run (decision D153).
// Gid index 0 is the image that runs, which is read only. The images
// from index 1 are writable until they run.
type CxIrImageStore struct {
	CxIrImageStoreRoom         CxIrImageStoreRoom
	cxIrImageStoreSlots        []imageStoreSlot
	cxIrImageStoreNext         int
	cxIrImageStoreNameEntries  []imageStoreNameEntry
	cxIrImageStoreNameBytes    []byte
	cxIrImageStoreNameUsed     int
	cxIrImageStoreOpcodeNames  [OpcodeCount]int64
	cxIrImageStoreCurrent      *CxIrImage
	cxIrImageStoreCurrentNames imageStoreNames
}

// CxIrImageStoreMakeFof returns a store with the room of room.
func CxIrImageStoreMakeFof(room CxIrImageStoreRoom) *CxIrImageStore {
	store := &CxIrImageStore{CxIrImageStoreRoom: room}
	store.cxIrImageStoreSlots = make([]imageStoreSlot, room.CxIrImageStoreRoomImages)
	for i := range store.cxIrImageStoreSlots {
		slot := &store.cxIrImageStoreSlots[i]
		slot.slotGeneration = imageStoreGeneration
		slot.slotFunctions = make([]CxIrFunction, room.CxIrImageStoreRoomFunctions)
		slot.slotInstructions = make([]CxIrInstruction, room.CxIrImageStoreRoomInstructions)
		slot.slotSlots = make([]CxIrFunctionSlot, room.CxIrImageStoreRoomSlots)
		slot.slotLines = make([]CxIrSourceLine, room.CxIrImageStoreRoomLines)
		slot.slotLocals = make([]CxIrLocalVariable, room.CxIrImageStoreRoomLocalVariables)
		slot.slotSpans = make([]CxIrAddressRange, room.CxIrImageStoreRoomSpans)
		slot.slotNameRoom = imageStoreNames{
			namesFile:     make([]int64, room.CxIrImageStoreRoomFileNames),
			namesFunction: make([]int64, room.CxIrImageStoreRoomFunctions),
			namesLocal:    make([]int64, room.CxIrImageStoreRoomLocalVariableNames),
		}
		slot.slotSegment = make([]byte, room.CxIrImageStoreRoomSegmentBytes)
		slot.slotText = make([]byte, room.CxIrImageStoreRoomTextBytes)
	}
	store.cxIrImageStoreNameEntries = make([]imageStoreNameEntry, 0, room.CxIrImageStoreRoomNames)
	store.cxIrImageStoreNameBytes = make([]byte, room.CxIrImageStoreRoomNameBytes)
	for op, opcodeName := range OpcodeNameTable {
		store.cxIrImageStoreOpcodeNames[op] = store.nameIntern([]byte(opcodeName))
	}
	return store
}

// CxIrImageStoreCurrentImageSetFon names image as the image that runs, before the run,
// and takes its names into the store.
func (store *CxIrImageStore) CxIrImageStoreCurrentImageSetFon(image *CxIrImage) {
	store.cxIrImageStoreCurrent = image
	intern := func(strs []CxIrImageNameText) []int64 {
		names := make([]int64, len(strs))
		for i, imageNameText := range strs {
			names[i] = store.nameIntern([]byte(imageNameText))
		}
		return names
	}
	store.cxIrImageStoreCurrentNames = imageStoreNames{namesFile: intern(image.CxIrImageFileNames), namesFunction: intern(image.CxIrImageFunctionNames), namesLocal: intern(image.CxIrImageLocalVariableNames)}
}

// namesOf returns the names of image, the running image or one of the
// store, nil for another.
func (store *CxIrImageStore) namesOf(image *CxIrImage) *imageStoreNames {
	if image != nil && image == store.cxIrImageStoreCurrent {
		return &store.cxIrImageStoreCurrentNames
	}
	for i := range store.cxIrImageStoreSlots {
		if store.cxIrImageStoreSlots[i].slotUsed && image == &store.cxIrImageStoreSlots[i].slotImage {
			return &store.cxIrImageStoreSlots[i].slotNames
		}
	}
	return nil
}

// imageGidCompose returns the image Gid of index and generation, 0 for the
// running image.
func imageGidCompose(index int, generation uint32) int64 {
	return int64(uint64(CxIrImageTag)<<gidTagShift | uint64(generation)<<gidGenerationShift | uint64(uint32(index)))
}

// imageGidIndex returns the index of imageGid, false when it is no
// image Gid of store or names a released image.
func (store *CxIrImageStore) imageGidIndex(imageGid int64) (int, bool) {
	if imageGid <= 0 || gidTag(imageGid) != CxIrImageTag {
		return 0, false
	}
	index := int64(gidIndex(imageGid))
	if index == 0 {
		return 0, gidGeneration(imageGid) == imageStoreGeneration
	}
	if index > int64(len(store.cxIrImageStoreSlots)) {
		return 0, false
	}
	slot := &store.cxIrImageStoreSlots[index-1]
	return int(index), slot.slotUsed && gidGeneration(imageGid) == slot.slotGeneration
}

// imageRead returns the image of imageGid, current for index 0, nil when
// there is none.
func (store *CxIrImageStore) imageRead(current *CxIrImage, imageGid int64) *CxIrImage {
	index, found := store.imageGidIndex(imageGid)
	switch {
	case !found:
		return nil
	case index == 0:
		return current
	}
	return &store.cxIrImageStoreSlots[index-1].slotImage
}

// slotWritable returns the writable image of imageGid, nil for the running
// image, an image that runs or no image.
func (store *CxIrImageStore) slotWritable(imageGid int64) *imageStoreSlot {
	index, found := store.imageGidIndex(imageGid)
	if !found || index == 0 || store.cxIrImageStoreSlots[index-1].slotRunning {
		return nil
	}
	return &store.cxIrImageStoreSlots[index-1]
}

// CxIrImageStoreImageRunStartFon marks the image of imageGid as running, so no call
// changes it, and returns it, nil for no image or one that already runs.
// The running image of the caller is current.
func (store *CxIrImageStore) CxIrImageStoreImageRunStartFon(current *CxIrImage, imageGid int64) *CxIrImage {
	index, found := store.imageGidIndex(imageGid)
	if !found || index == 0 || store.cxIrImageStoreSlots[index-1].slotRunning {
		return nil
	}
	slot := &store.cxIrImageStoreSlots[index-1]
	if &slot.slotImage == current {
		return nil
	}
	slot.slotRunning = true
	return &slot.slotImage
}

// CxIrImageStoreImageRunEndFon makes the image of imageGid writable again.
func (store *CxIrImageStore) CxIrImageStoreImageRunEndFon(imageGid int64) {
	if index, found := store.imageGidIndex(imageGid); found && index > 0 {
		store.cxIrImageStoreSlots[index-1].slotRunning = false
	}
}

// nameIntern returns the name Gid of text, the name already in the pool or
// a new one, 0 when text is empty or the pool is full.
func (store *CxIrImageStore) nameIntern(text []byte) int64 {
	if len(text) == 0 {
		return 0
	}
	for index, entry := range store.cxIrImageStoreNameEntries {
		if bytes.Equal(store.cxIrImageStoreNameBytes[entry.nameEntryOffset:entry.nameEntryOffset+entry.nameEntrySizeBytes], text) {
			return nameGidCompose(index)
		}
	}
	used := store.cxIrImageStoreNameUsed
	if len(store.cxIrImageStoreNameEntries) == cap(store.cxIrImageStoreNameEntries) || used+len(text) > len(store.cxIrImageStoreNameBytes) {
		return 0
	}
	copy(store.cxIrImageStoreNameBytes[used:], text)
	store.cxIrImageStoreNameUsed += len(text)
	store.cxIrImageStoreNameEntries = append(store.cxIrImageStoreNameEntries, imageStoreNameEntry{nameEntryOffset: int32(used), nameEntrySizeBytes: int32(len(text))})
	return nameGidCompose(len(store.cxIrImageStoreNameEntries) - 1)
}

// nameGidCompose returns the name Gid of pool entry index.
func nameGidCompose(index int) int64 {
	return int64(uint64(CxIrImageNameTag)<<gidTagShift | uint64(imageStoreGeneration)<<gidGenerationShift | uint64(uint32(index)))
}

// nameGidBytesGet returns the text of a name Gid, empty for 0, false when it is
// no name of store.
func (store *CxIrImageStore) nameGidBytesGet(nameGid int64) ([]byte, bool) {
	if nameGid == 0 {
		return nil, true
	}
	if nameGid < 0 || gidTag(nameGid) != CxIrImageNameTag || gidGeneration(nameGid) != imageStoreGeneration {
		return nil, false
	}
	index := int64(gidIndex(nameGid))
	if index >= int64(len(store.cxIrImageStoreNameEntries)) {
		return nil, false
	}
	entry := store.cxIrImageStoreNameEntries[index]
	return store.cxIrImageStoreNameBytes[entry.nameEntryOffset : entry.nameEntryOffset+entry.nameEntrySizeBytes], true
}

// CxIrImageStoreStringPoolTextAppendFon returns the name of text, equal for equal
// texts, 0 when text is empty or the pool is full.
func (store *CxIrImageStore) CxIrImageStoreStringPoolTextAppendFon(text []byte) int64 {
	return store.nameIntern(text)
}

// CxIrImageStoreStringPoolTextReadFon copies the text of nameGid into buffer and
// returns the bytes copied, -1 for no name. A longer name is cut at the
// size of buffer.
func (store *CxIrImageStore) CxIrImageStoreStringPoolTextReadFon(nameGid int64, buffer []byte) int32 {
	text, found := store.nameGidBytesGet(nameGid)
	if !found || nameGid == 0 {
		return -1
	}
	return int32(copy(buffer, text))
}

// CxIrImageStoreCurrentImageGidReadFon returns the Gid of the running image, 0 when
// the program runs without one.
func (store *CxIrImageStore) CxIrImageStoreCurrentImageGidReadFon(current *CxIrImage) int64 {
	if current == nil {
		return 0
	}
	return imageGidCompose(0, imageStoreGeneration)
}

// CxIrImageStoreImageCreateFon returns the Gid of a new empty writable image
// with no entry, 0 when the store is full.
func (store *CxIrImageStore) CxIrImageStoreImageCreateFon() int64 {
	slot := store.slotNext()
	if slot == nil {
		return 0
	}
	image := &slot.slotImage
	image.CxIrImageStackSizeBytes = CxIrImageStoreStackSizeCreated
	image.CxIrImageInitialMemoryStart = CxIrImageStoreStackSizeCreated
	return store.slotCommit()
}

// slotNext returns the next free slot, reset to an empty image, nil when
// the store is full.
func (store *CxIrImageStore) slotNext() *imageStoreSlot {
	store.cxIrImageStoreNext = -1
	for i := range store.cxIrImageStoreSlots {
		if !store.cxIrImageStoreSlots[i].slotUsed {
			store.cxIrImageStoreNext = i
			break
		}
	}
	if store.cxIrImageStoreNext < 0 {
		return nil
	}
	slot := &store.cxIrImageStoreSlots[store.cxIrImageStoreNext]
	slot.slotImage = CxIrImage{
		CxIrImageFunctions:      slot.slotFunctions[:0],
		CxIrImageInitialMemory:  slot.slotSegment[:0],
		CxIrImageText:           slot.slotText[:0],
		CxIrImageEntryInit:      CxIrImageFunctionIndexNone,
		CxIrImageEntryMain:      CxIrImageFunctionIndexNone,
		CxIrImageLines:          slot.slotLines[:0],
		CxIrImageLocalVariables: slot.slotLocals[:0],
		CxIrImageReadOnly:       slot.slotSpans[:0],
	}
	slot.slotNames = imageStoreNames{namesFile: slot.slotNameRoom.namesFile[:0], namesFunction: slot.slotNameRoom.namesFunction[:0], namesLocal: slot.slotNameRoom.namesLocal[:0]}
	slot.slotInstructionCount, slot.slotSlotCount = 0, 0
	return slot
}

// slotCommit marks the slot slotNext returned as used and returns its Gid.
func (store *CxIrImageStore) slotCommit() int64 {
	slot := &store.cxIrImageStoreSlots[store.cxIrImageStoreNext]
	slot.slotUsed = true
	return imageGidCompose(store.cxIrImageStoreNext+1, slot.slotGeneration)
}

// imageStoreGenerationMax is the largest generation of an image Gid, 24 bits.
const imageStoreGenerationMax = 0xFFFFFF

// CxIrImageStoreImageReleaseFon frees the writable image of imageGid for the next
// create or decode and returns 0, -1 for the running image, an image that
// runs or no image. The slot takes the next generation, so the released Gid
// names no image (D152).
func (store *CxIrImageStore) CxIrImageStoreImageReleaseFon(imageGid int64) int32 {
	slot := store.slotWritable(imageGid)
	if slot == nil || &slot.slotImage == store.cxIrImageStoreCurrent {
		return -1
	}
	slot.slotUsed = false
	slot.slotGeneration++
	if slot.slotGeneration > imageStoreGenerationMax {
		slot.slotGeneration = imageStoreGeneration
	}
	return 0
}

// CxIrImageStoreFunctionCountReadFof returns the functions of image, -1 for no
// image.
func (store *CxIrImageStore) CxIrImageStoreFunctionCountReadFof(current *CxIrImage, imageGid int64) int32 {
	if image := store.imageRead(current, imageGid); image != nil {
		return int32(len(image.CxIrImageFunctions))
	}
	return -1
}

// CxIrImageStoreMainFunctionIndexReadFof returns the main entry of image, -1 for
// none or no image.
func (store *CxIrImageStore) CxIrImageStoreMainFunctionIndexReadFof(current *CxIrImage, imageGid int64) int32 {
	if image := store.imageRead(current, imageGid); image != nil {
		return int32(image.CxIrImageEntryMain)
	}
	return -1
}

// CxIrImageStoreInitializationFunctionIndexReadFof returns the *init entry of image, -1 for
// none or no image.
func (store *CxIrImageStore) CxIrImageStoreInitializationFunctionIndexReadFof(current *CxIrImage, imageGid int64) int32 {
	if image := store.imageRead(current, imageGid); image != nil {
		return int32(image.CxIrImageEntryInit)
	}
	return -1
}

// CxIrImageStoreMainFunctionIndexSetFon makes function the main entry of a
// writable image and returns 0, -1 when it is no function of it.
func (store *CxIrImageStore) CxIrImageStoreMainFunctionIndexSetFon(imageGid int64, function int32) int32 {
	slot := store.slotWritable(imageGid)
	if slot == nil || function < 0 || int(function) >= len(slot.slotImage.CxIrImageFunctions) {
		return -1
	}
	slot.slotImage.CxIrImageEntryMain = uint32(function)
	return 0
}

// CxIrImageStoreStackSizeInBytesReadFof returns the stack of image, -1 for no image.
func (store *CxIrImageStore) CxIrImageStoreStackSizeInBytesReadFof(current *CxIrImage, imageGid int64) int32 {
	if image := store.imageRead(current, imageGid); image != nil {
		return int32(image.CxIrImageStackSizeBytes)
	}
	return -1
}

// CxIrImageStoreSegmentStartReadFof returns the address of the data segment of image,
// -1 for no image.
func (store *CxIrImageStore) CxIrImageStoreSegmentStartReadFof(current *CxIrImage, imageGid int64) int32 {
	if image := store.imageRead(current, imageGid); image != nil {
		return int32(image.CxIrImageInitialMemoryStart)
	}
	return -1
}

// CxIrImageStoreSegmentBytesReadFon copies the data segment of image from offset into
// buffer and returns the bytes copied, -1 for no image or an offset past
// its end. It reads the segment as the image loads it.
func (store *CxIrImageStore) CxIrImageStoreSegmentBytesReadFon(current *CxIrImage, imageGid int64, offset int32, buffer []byte) int32 {
	image := store.imageRead(current, imageGid)
	if image == nil || offset < 0 || int(offset) > len(image.CxIrImageInitialMemory) {
		return -1
	}
	return int32(copy(buffer, image.CxIrImageInitialMemory[offset:]))
}

// CxIrImageStoreSegmentBytesWriteFon copies buffer into the data segment of a writable
// image at offset, which grows the segment up to its room, and returns the
// bytes written, -1 when it does not fit.
func (store *CxIrImageStore) CxIrImageStoreSegmentBytesWriteFon(imageGid int64, offset int32, buffer []byte) int32 {
	slot := store.slotWritable(imageGid)
	if slot == nil || offset < 0 || int64(offset)+int64(len(buffer)) > int64(len(slot.slotSegment)) {
		return -1
	}
	image := &slot.slotImage
	if end := int(offset) + len(buffer); end > len(image.CxIrImageInitialMemory) {
		clear(slot.slotSegment[len(image.CxIrImageInitialMemory):end])
		image.CxIrImageInitialMemory = slot.slotSegment[:end]
	}
	return int32(copy(image.CxIrImageInitialMemory[offset:], buffer))
}

// CxIrImageStoreImageToFileBytesEncodeFon writes image into buffer as CxIrImageToFileBytesEncodeFof does and
// returns the size, -1 for no image or a buffer too short.
func (store *CxIrImageStore) CxIrImageStoreImageToFileBytesEncodeFon(current *CxIrImage, imageGid int64, buffer []byte) int32 {
	image := store.imageRead(current, imageGid)
	if image == nil {
		return -1
	}
	names := store.namesOf(image)
	if names == nil {
		return -1
	}
	writer := imageFileWriter{}
	store.imageEncode(&writer, image, names)
	fileSizeBytes := writer.imageFileWriterAt
	if len(buffer) < fileSizeBytes {
		return -1
	}
	writer = imageFileWriter{imageFileWriterBytes: buffer}
	store.imageEncode(&writer, image, names)
	return int32(fileSizeBytes)
}

// imageEncode writes image as CxIrImageToFileBytesEncodeFof does, its name tables from
// names.
func (store *CxIrImageStore) imageEncode(writer *imageFileWriter, image *CxIrImage, names *imageStoreNames) {
	writer.imageWriteHead(image)
	store.namesWrite(writer, names.namesFile)
	store.namesWrite(writer, names.namesFunction)
	writer.imageWriteLocals(image)
	store.namesWrite(writer, names.namesLocal)
	writer.imageWriteTail(image)
}

// namesWrite writes a name table as stringsWrite writes the strings.
func (store *CxIrImageStore) namesWrite(writer *imageFileWriter, names []int64) {
	writer.uint32Write(uint32(len(names)))
	for _, nameGid := range names {
		text, _ := store.nameGidBytesGet(nameGid)
		writer.uint32Write(uint32(len(text)))
		if writer.imageFileWriterBytes != nil {
			copy(writer.imageFileWriterBytes[writer.imageFileWriterAt:], text)
		}
		writer.imageFileWriterAt += len(text)
	}
}

// CxIrImageStoreImageFromFileBytesDecodeFon decodes the image file in file into a new writable
// image and returns its Gid, -1 for a file CxIrImageFromFileBytesDecodeFof refuses or
// one that does not fit the room.
func (store *CxIrImageStore) CxIrImageStoreImageFromFileBytesDecodeFon(file []byte) int64 {
	slot := store.slotNext()
	if slot == nil || !store.slotDecode(slot, file) {
		return -1
	}
	return store.slotCommit()
}

// slotDecode reads the fields CxIrImageToFileBytesEncodeFof writes into the arrays of
// slot, false when the file is refused or does not fit.
func (store *CxIrImageStore) slotDecode(slot *imageStoreSlot, file []byte) bool {
	if len(file) < len(imageFileMagicBytes) || !bytes.Equal(file[:len(imageFileMagicBytes)], imageFileMagicBytes[:]) {
		return false
	}
	image := &slot.slotImage
	reader := &imageFileReader{imageFileReaderBytes: file[len(imageFileMagicBytes):]}
	if reader.uint32Read() != CxIrImageFileVersion || reader.uint32Read() != uint32(OpcodeCount) || reader.uint32Read() != CxIrInstructionSizeBytes {
		return false
	}
	functions := int(reader.countRead(4))
	if functions > len(slot.slotFunctions) {
		return false
	}
	image.CxIrImageFunctions = slot.slotFunctions[:functions]
	for i := range image.CxIrImageFunctions {
		fn := &image.CxIrImageFunctions[i]
		count := int(reader.countRead(CxIrInstructionSizeBytes))
		if slot.slotInstructionCount+count > len(slot.slotInstructions) {
			return false
		}
		fn.CxIrFunctionCode = slot.slotInstructions[slot.slotInstructionCount : slot.slotInstructionCount+count : slot.slotInstructionCount+count]
		slot.slotInstructionCount += count
		for j := range fn.CxIrFunctionCode {
			in := &fn.CxIrFunctionCode[j]
			in.CxIrInstructionOpcode, in.CxIrInstructionMode = CxIrOpcode(reader.uint16Read()), CxIrInstructionMode(reader.uint16Read())
			in.CxIrInstructionA, in.CxIrInstructionB, in.CxIrInstructionC, in.CxIrInstructionD = reader.uint32Read(), reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
			in.CxIrInstructionN, in.CxIrInstructionM, in.CxIrInstructionAux = reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
		}
		fn.CxIrFunctionFrameSizeBytes = reader.uint32Read()
		var fits bool
		if fn.CxIrFunctionInputs, fits = slot.slotsRead(reader); !fits {
			return false
		}
		if fn.CxIrFunctionOutputs, fits = slot.slotsRead(reader); !fits {
			return false
		}
		fn.CxIrFunctionLineFirst, fn.CxIrFunctionLineCount = reader.uint32Read(), reader.uint32Read()
		fn.CxIrFunctionLocalVariableFirst, fn.CxIrFunctionLocalVariableCount = reader.uint32Read(), reader.uint32Read()
	}
	segment := reader.bytesRead()
	image.CxIrImageInitialMemoryStart, image.CxIrImageStackSizeBytes, image.CxIrImageScratchSizeBytes = reader.uint32Read(), reader.uint32Read(), reader.uint32Read()
	text := reader.bytesRead()
	if len(segment) > len(slot.slotSegment) || len(text) > len(slot.slotText) {
		return false
	}
	image.CxIrImageInitialMemory = slot.slotSegment[:copy(slot.slotSegment, segment)]
	image.CxIrImageText = slot.slotText[:copy(slot.slotText, text)]
	image.CxIrImageEntryInit, image.CxIrImageEntryMain = reader.uint32Read(), reader.uint32Read()
	lines := int(reader.countRead(12))
	if lines > len(slot.slotLines) {
		return false
	}
	image.CxIrImageLines = slot.slotLines[:lines]
	for i := range image.CxIrImageLines {
		image.CxIrImageLines[i] = CxIrSourceLine{CxIrSourceLineProgramCounter: reader.uint32Read(), CxIrSourceLineFile: reader.uint32Read(), CxIrSourceLineSourceIndex: reader.uint32Read()}
	}
	var fits bool
	if slot.slotNames.namesFile, fits = store.namesRead(reader, slot.slotNameRoom.namesFile); !fits {
		return false
	}
	if slot.slotNames.namesFunction, fits = store.namesRead(reader, slot.slotNameRoom.namesFunction); !fits {
		return false
	}
	locals := int(reader.countRead(20))
	if locals > len(slot.slotLocals) {
		return false
	}
	image.CxIrImageLocalVariables = slot.slotLocals[:locals]
	for i := range image.CxIrImageLocalVariables {
		local := &image.CxIrImageLocalVariables[i]
		local.CxIrLocalVariableOffset, local.CxIrLocalVariableSizeBytes = reader.uint32Read(), reader.uint32Read()
		local.CxIrLocalVariableName, local.CxIrLocalVariableTypeName = reader.uint32Read(), reader.uint32Read()
		local.CxIrLocalVariableType = valuetypes.CxTypeCode(int32(reader.uint32Read()))
	}
	if slot.slotNames.namesLocal, fits = store.namesRead(reader, slot.slotNameRoom.namesLocal); !fits {
		return false
	}
	spans := int(reader.countRead(8))
	if spans > len(slot.slotSpans) {
		return false
	}
	image.CxIrImageReadOnly = slot.slotSpans[:spans]
	for i := range image.CxIrImageReadOnly {
		image.CxIrImageReadOnly[i] = CxIrAddressRange{CxIrAddressRangeStart: reader.uint32Read(), CxIrAddressRangeEnd: reader.uint32Read()}
	}
	if reader.uint32Read() != opcodetable.OpcodeSetWordCount {
		return false
	}
	for i := range image.CxIrImageOperationsEnabled {
		image.CxIrImageOperationsEnabled[i] = reader.uint64Read()
	}
	mode := reader.uint32Read()
	if mode >= uint32(output.CxIrRunOutputModeCount) {
		return false
	}
	image.CxIrImageOutputMode = output.CxIrRunOutputMode(mode)
	return !reader.imageFileReaderShort && len(reader.imageFileReaderBytes) == 0
}

// namesRead reads a string table into room as names of store.
func (store *CxIrImageStore) namesRead(reader *imageFileReader, room []int64) ([]int64, bool) {
	count := int(reader.countRead(4))
	if count > len(room) {
		return nil, false
	}
	names := room[:count]
	for i := range names {
		text := reader.bytesRead()
		names[i] = store.nameIntern(text)
		if names[i] == 0 && len(text) > 0 {
			return nil, false
		}
	}
	return names, true
}

// functionRead returns function of image, nil when it has none.
func functionRead(image *CxIrImage, function int32) *CxIrFunction {
	if image == nil || function < 0 || int(function) >= len(image.CxIrImageFunctions) {
		return nil
	}
	return &image.CxIrImageFunctions[function]
}

// CxIrImageStoreFunctionNameGidReadFof returns the name of function, 0 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionNameGidReadFof(current *CxIrImage, imageGid int64, function int32) int64 {
	image := store.imageRead(current, imageGid)
	names := store.namesOf(image)
	if functionRead(image, function) == nil || names == nil || int(function) >= len(names.namesFunction) {
		return 0
	}
	return names.namesFunction[function]
}

// CxIrImageStoreFunctionFrameSizeInBytesReadFof returns the frame of function, -1
// for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionFrameSizeInBytesReadFof(current *CxIrImage, imageGid int64, function int32) int32 {
	if fn := functionRead(store.imageRead(current, imageGid), function); fn != nil {
		return int32(fn.CxIrFunctionFrameSizeBytes)
	}
	return -1
}

// CxIrImageStoreFunctionInputCountReadFof returns the inputs of function, -1 for
// none.
func (store *CxIrImageStore) CxIrImageStoreFunctionInputCountReadFof(current *CxIrImage, imageGid int64, function int32) int32 {
	if fn := functionRead(store.imageRead(current, imageGid), function); fn != nil {
		return int32(len(fn.CxIrFunctionInputs))
	}
	return -1
}

// CxIrImageStoreFunctionOutputCountReadFof returns the outputs of function, -1 for
// none.
func (store *CxIrImageStore) CxIrImageStoreFunctionOutputCountReadFof(current *CxIrImage, imageGid int64, function int32) int32 {
	if fn := functionRead(store.imageRead(current, imageGid), function); fn != nil {
		return int32(len(fn.CxIrFunctionOutputs))
	}
	return -1
}

// CxIrImageStoreFunctionLocalVariableCountReadFof returns the variables of function, -1
// for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionLocalVariableCountReadFof(current *CxIrImage, imageGid int64, function int32) int32 {
	if fn := functionRead(store.imageRead(current, imageGid), function); fn != nil {
		return int32(fn.CxIrFunctionLocalVariableCount)
	}
	return -1
}

// slotWrite writes slot as a CxFrameSlot into buffer and returns 0, -1 when
// buffer is shorter.
func slotWrite(buffer []byte, slot CxIrFunctionSlot) int32 {
	if len(buffer) < CxIrImageSlotSizeBytes {
		return -1
	}
	binary.LittleEndian.PutUint32(buffer, slot.CxIrFunctionSlotOffset)
	binary.LittleEndian.PutUint32(buffer[4:], slot.CxIrFunctionSlotSizeBytes)
	return 0
}

// CxIrImageStoreFunctionInputSlotReadFon writes input ordinal of function into the
// CxFrameSlot in buffer and returns 0, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionInputSlotReadFon(current *CxIrImage, imageGid int64, function int32, ordinal int32, buffer []byte) int32 {
	fn := functionRead(store.imageRead(current, imageGid), function)
	if fn == nil || ordinal < 0 || int(ordinal) >= len(fn.CxIrFunctionInputs) {
		return -1
	}
	return slotWrite(buffer, fn.CxIrFunctionInputs[ordinal])
}

// CxIrImageStoreFunctionOutputSlotReadFon writes output ordinal of function into
// the CxFrameSlot in buffer and returns 0, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionOutputSlotReadFon(current *CxIrImage, imageGid int64, function int32, ordinal int32, buffer []byte) int32 {
	fn := functionRead(store.imageRead(current, imageGid), function)
	if fn == nil || ordinal < 0 || int(ordinal) >= len(fn.CxIrFunctionOutputs) {
		return -1
	}
	return slotWrite(buffer, fn.CxIrFunctionOutputs[ordinal])
}

// CxIrImageStoreFunctionLocalVariableReadFon writes variable ordinal of function into the
// CxFrameLocal in buffer and returns 0, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionLocalVariableReadFon(current *CxIrImage, imageGid int64, function int32, ordinal int32, buffer []byte) int32 {
	image := store.imageRead(current, imageGid)
	fn := functionRead(image, function)
	if fn == nil || ordinal < 0 || uint32(ordinal) >= fn.CxIrFunctionLocalVariableCount || len(buffer) < CxIrImageLocalSizeBytes {
		return -1
	}
	index := uint64(fn.CxIrFunctionLocalVariableFirst) + uint64(ordinal)
	if index >= uint64(len(image.CxIrImageLocalVariables)) {
		return -1
	}
	local := &image.CxIrImageLocalVariables[index]
	binary.LittleEndian.PutUint32(buffer, local.CxIrLocalVariableOffset)
	binary.LittleEndian.PutUint32(buffer[4:], local.CxIrLocalVariableSizeBytes)
	binary.LittleEndian.PutUint32(buffer[8:], local.CxIrLocalVariableName)
	binary.LittleEndian.PutUint32(buffer[12:], local.CxIrLocalVariableTypeName)
	binary.LittleEndian.PutUint32(buffer[16:], uint32(int32(local.CxIrLocalVariableType)))
	return 0
}

// CxIrImageStoreLocalVariableNameGidReadFof returns name localName of the variable name table
// of image, 0 for none.
func (store *CxIrImageStore) CxIrImageStoreLocalVariableNameGidReadFof(current *CxIrImage, imageGid int64, localName int32) int64 {
	image := store.imageRead(current, imageGid)
	names := store.namesOf(image)
	if names == nil || localName < 0 || int(localName) >= len(names.namesLocal) {
		return 0
	}
	return names.namesLocal[localName]
}

// CxIrImageStoreFunctionAppendFon adds a function named nameGid with a frame of
// frameSizeBytes bytes and no code to a writable image and returns its id, -1
// when the image is full or nameGid is no name.
func (store *CxIrImageStore) CxIrImageStoreFunctionAppendFon(imageGid int64, nameGid int64, frameSizeBytes int32) int32 {
	slot := store.slotWritable(imageGid)
	_, named := store.nameGidBytesGet(nameGid)
	if slot == nil || !named || frameSizeBytes < 0 {
		return -1
	}
	image := &slot.slotImage
	count := len(image.CxIrImageFunctions)
	if count >= len(slot.slotFunctions) || len(slot.slotNames.namesFunction) != count {
		return -1
	}
	at := slot.slotInstructionCount
	slot.slotFunctions[count] = CxIrFunction{CxIrFunctionCode: slot.slotInstructions[at:at:at], CxIrFunctionFrameSizeBytes: uint32(frameSizeBytes)}
	image.CxIrImageFunctions = slot.slotFunctions[:count+1]
	slot.slotNameRoom.namesFunction[count] = nameGid
	slot.slotNames.namesFunction = slot.slotNameRoom.namesFunction[:count+1]
	return int32(count)
}

// CxIrImageStoreFunctionInstructionCountReadFof returns the instructions of
// function, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionInstructionCountReadFof(current *CxIrImage, imageGid int64, function int32) int32 {
	if fn := functionRead(store.imageRead(current, imageGid), function); fn != nil {
		return int32(len(fn.CxIrFunctionCode))
	}
	return -1
}

// CxIrImageStoreFunctionInstructionReadFon writes instruction pc of function into
// the CxInstruction in buffer and returns 0, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreFunctionInstructionReadFon(current *CxIrImage, imageGid int64, function int32, pc int32, buffer []byte) int32 {
	fn := functionRead(store.imageRead(current, imageGid), function)
	if fn == nil || pc < 0 || int(pc) >= len(fn.CxIrFunctionCode) || len(buffer) < CxIrImageInstructionSizeBytes {
		return -1
	}
	in := &fn.CxIrFunctionCode[pc]
	binary.LittleEndian.PutUint16(buffer, uint16(in.CxIrInstructionOpcode))
	binary.LittleEndian.PutUint16(buffer[2:], uint16(in.CxIrInstructionMode))
	for i, operand := range [...]uint32{in.CxIrInstructionA, in.CxIrInstructionB, in.CxIrInstructionC, in.CxIrInstructionD, in.CxIrInstructionN, in.CxIrInstructionM, in.CxIrInstructionAux} {
		binary.LittleEndian.PutUint32(buffer[4+4*i:], operand)
	}
	return 0
}

// instructionOf reads the CxInstruction in buffer, false when buffer is
// short or the opcode is invalid.
func instructionOf(buffer []byte) (CxIrInstruction, bool) {
	if len(buffer) < CxIrImageInstructionSizeBytes {
		return CxIrInstruction{}, false
	}
	operand := func(i int) uint32 { return binary.LittleEndian.Uint32(buffer[4+4*i:]) }
	in := CxIrInstruction{
		CxIrInstructionOpcode: CxIrOpcode(binary.LittleEndian.Uint16(buffer)), CxIrInstructionMode: CxIrInstructionMode(binary.LittleEndian.Uint16(buffer[2:])),
		CxIrInstructionA: operand(0), CxIrInstructionB: operand(1), CxIrInstructionC: operand(2), CxIrInstructionD: operand(3), CxIrInstructionN: operand(4), CxIrInstructionM: operand(5), CxIrInstructionAux: operand(6),
	}
	return in, in.CxIrInstructionOpcode != OpcodeInvalid && in.CxIrInstructionOpcode < OpcodeCount
}

// instructionSet stores in at pc of function, and enables the library
// operation of a library opcode in the image, which Run then needs the
// running program to enable (decision D119).
func instructionSet(image *CxIrImage, fn *CxIrFunction, pc int, in CxIrInstruction) {
	fn.CxIrFunctionCode[pc] = in
	if OpcodeLibrary(in.CxIrInstructionOpcode) {
		image.CxIrImageOperationsEnabled.OpcodeSetAdd(OpcodeLibraryOperation(in.CxIrInstructionOpcode))
	}
}

// CxIrImageStoreFunctionInstructionWriteFon replaces instruction pc of function of
// a writable image with the CxInstruction in buffer and returns 0, -1 for
// none or an invalid opcode.
func (store *CxIrImageStore) CxIrImageStoreFunctionInstructionWriteFon(imageGid int64, function int32, pc int32, buffer []byte) int32 {
	slot := store.slotWritable(imageGid)
	if slot == nil {
		return -1
	}
	fn := functionRead(&slot.slotImage, function)
	in, valid := instructionOf(buffer)
	if fn == nil || !valid || pc < 0 || int(pc) >= len(fn.CxIrFunctionCode) {
		return -1
	}
	instructionSet(&slot.slotImage, fn, int(pc), in)
	return 0
}

// CxIrImageStoreFunctionInstructionAppendFon appends the CxInstruction in buffer
// to function of a writable image and returns its pc, -1 for none, an
// invalid opcode or a full image. Code of a function that is not the last
// one to grow moves to the end of the instructions of the image.
func (store *CxIrImageStore) CxIrImageStoreFunctionInstructionAppendFon(imageGid int64, function int32, buffer []byte) int32 {
	slot := store.slotWritable(imageGid)
	if slot == nil {
		return -1
	}
	fn := functionRead(&slot.slotImage, function)
	in, valid := instructionOf(buffer)
	if fn == nil || !valid {
		return -1
	}
	count := len(fn.CxIrFunctionCode)
	start := slot.slotInstructionCount - count
	if count == 0 || start < 0 || &slot.slotInstructions[start] != &fn.CxIrFunctionCode[0] {
		start = slot.slotInstructionCount
		if start+count+1 > len(slot.slotInstructions) {
			return -1
		}
		copy(slot.slotInstructions[start:], fn.CxIrFunctionCode)
		slot.slotInstructionCount += count
	}
	if slot.slotInstructionCount >= len(slot.slotInstructions) {
		return -1
	}
	fn.CxIrFunctionCode = slot.slotInstructions[start : start+count+1 : start+count+1]
	slot.slotInstructionCount++
	instructionSet(&slot.slotImage, fn, count, in)
	return int32(count)
}

// CxIrImageStoreOpcodeNameGidReadFon returns the name of image opcode opcode, 0 for
// none.
func (store *CxIrImageStore) CxIrImageStoreOpcodeNameGidReadFon(opcode int32) int64 {
	if opcode < 0 || opcode >= int32(OpcodeCount) {
		return 0
	}
	return store.cxIrImageStoreOpcodeNames[opcode]
}

// CxIrImageStoreOpcodeByNameGidFindFof returns the image opcode named nameGid, -1 for
// none.
func (store *CxIrImageStore) CxIrImageStoreOpcodeByNameGidFindFof(nameGid int64) int32 {
	if nameGid == 0 {
		return -1
	}
	for op, opcodeName := range store.cxIrImageStoreOpcodeNames {
		if opcodeName == nameGid {
			return int32(op)
		}
	}
	return -1
}

// CxIrImageStoreOpcodeOfLibraryCheckFof reports whether opcode is a library
// opcode, which a run must enable (decision D119).
func CxIrImageStoreOpcodeOfLibraryCheckFof(opcode int32) bool {
	return opcode >= 0 && opcode < int32(OpcodeCount) && OpcodeLibrary(CxIrOpcode(opcode))
}

// CxIrImageStoreSourceLineAtProgramCounterReadFon writes the source line of pc in
// function into the CxSourceLine in buffer and returns 0, -1 for none.
func (store *CxIrImageStore) CxIrImageStoreSourceLineAtProgramCounterReadFon(current *CxIrImage, imageGid int64, function int32, pc int32, buffer []byte) int32 {
	image := store.imageRead(current, imageGid)
	fn := functionRead(image, function)
	if fn == nil || pc < 0 || len(buffer) < CxIrImageLineSizeBytes || uint64(fn.CxIrFunctionLineFirst)+uint64(fn.CxIrFunctionLineCount) > uint64(len(image.CxIrImageLines)) {
		return -1
	}
	line, found := CxIrSourceLineAtProgramCounterReadFof(image, uint32(function), uint32(pc))
	if !found {
		return -1
	}
	binary.LittleEndian.PutUint32(buffer, line.CxIrSourceLineProgramCounter)
	binary.LittleEndian.PutUint32(buffer[4:], line.CxIrSourceLineFile)
	binary.LittleEndian.PutUint32(buffer[8:], line.CxIrSourceLineSourceIndex)
	return 0
}

// CxIrImageStoreSourceFileNameGidReadFof returns the name of source file sourceFile of
// image, 0 for none.
func (store *CxIrImageStore) CxIrImageStoreSourceFileNameGidReadFof(current *CxIrImage, imageGid int64, sourceFile int32) int64 {
	image := store.imageRead(current, imageGid)
	names := store.namesOf(image)
	if names == nil || sourceFile < 0 || int(sourceFile) >= len(names.namesFile) {
		return 0
	}
	return names.namesFile[sourceFile]
}

// CxIrImageLibraryOpcodesAllowedCheckFof reports whether every library operation image
// enables is enabled in allowed, the rule for an image a program runs
// (decision D153).
func CxIrImageLibraryOpcodesAllowedCheckFof(image *CxIrImage, allowed *opcodetable.OpcodeSet) bool {
	for i := range image.CxIrImageOperationsEnabled {
		if image.CxIrImageOperationsEnabled[i]&^allowed[i] != 0 {
			return false
		}
	}
	return true
}
