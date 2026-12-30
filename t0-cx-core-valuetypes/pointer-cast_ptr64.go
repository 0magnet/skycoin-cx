//go:build ptr64

package valuetypes

type CxMemoryAddress uint64

const PointerSizeBytes = UI64SizeBytes
const InvalidPointer = CxMemoryAddress(MaxUint64)

func PtrToUI32Cast(pointer CxMemoryAddress) uint32 {
	panicIf(uint64(pointer) > uint64(MaxUint32), CXRuntimeInvalidCast)
	return uint32(pointer)
}

func PtrToUI64Cast(pointer CxMemoryAddress) uint64 {
	return uint64(pointer)
}

func IntToPtrCast(integer int) CxMemoryAddress {
	panicIf(integer < 0 || uint64(integer) > uint64(InvalidPointer), CXRuntimeInvalidCast)
	return CxMemoryAddress(integer)
}

// F32ToPtrCast gives InvalidPointer, the largest size, for a value out of range.
func F32ToPtrCast(floatingPoint float32) CxMemoryAddress {
	if !(floatingPoint >= 0 && floatingPoint < float32(InvalidPointer)) {
		return InvalidPointer
	}
	return CxMemoryAddress(floatingPoint)
}

// F64ToPtrCast gives InvalidPointer, the largest size, for a value out of range.
func F64ToPtrCast(floatingPoint float64) CxMemoryAddress {
	if !(floatingPoint >= 0 && floatingPoint < float64(InvalidPointer)) {
		return InvalidPointer
	}
	return CxMemoryAddress(floatingPoint)
}

func PtrRead(memory []byte, offset CxMemoryAddress) CxMemoryAddress {
	return CxMemoryAddress(UI64Read(memory, offset))
}

func PtrWrite(memory []byte, offset CxMemoryAddress, pointer CxMemoryAddress) {
	UI64Write(memory, offset, PtrToUI64Cast(pointer))
}
