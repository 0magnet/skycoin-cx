//go:build !ptr64

package valuetypes

type CxMemoryAddress uint32

const PointerSizeBytes = UI32SizeBytes
const InvalidPointer = CxMemoryAddress(MaxUint32)

func PtrToUI32Cast(pointer CxMemoryAddress) uint32 {
	return uint32(pointer)
}

func PtrToUI64Cast(pointer CxMemoryAddress) uint64 {
	return uint64(pointer)
}

func IntToPtrCast(integer int) CxMemoryAddress {
	panicIf(integer < 0 || int64(integer) > int64(InvalidPointer), CXRuntimeInvalidCast)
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
	return CxMemoryAddress(UI32Read(memory, offset))
}

func PtrWrite(memory []byte, offset CxMemoryAddress, pointer CxMemoryAddress) {
	UI32Write(memory, offset, PtrToUI32Cast(pointer))
}
