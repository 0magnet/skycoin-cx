package cxabi

import "testing"

// Commands lie at multiples of 8 in the order they were taken, a filler covers
// the end, and a cleared struct never shows the bytes of an older one.
func TestFunctionalRingOrderAndEnd(t *testing.T) {
	ring := CxAbiCommandStructRingMakeFof(128)
	first, taken := ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, 48)
	if !taken || len(first) != 48 || first.CxAbiCommandStructTypeCodeReadFof() != CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct {
		t.Fatalf("first command %v, taken %v", first, taken)
	}
	first.CxAbiCommandStructFieldWriteFon(CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64LeftOperandOffset, -1)
	if _, taken = ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeStringCreate, 33); !taken {
		t.Fatal("no room for 33 bytes after 48 of 128")
	}
	if _, taken = ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, 48); taken {
		t.Fatal("a command fits in a full ring")
	}
	for _, want := range []CxAbiCommandStructTypeCode{CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, CxAbiCommandStructTypeCodeStringCreate} {
		if command, found := ring.CxAbiCommandStructRingOldestTakeFon(); !found || command.CxAbiCommandStructTypeCodeReadFof() != want {
			t.Fatalf("next command %v, want type %d", command, want)
		}
	}
	if _, found := ring.CxAbiCommandStructRingOldestTakeFon(); found {
		t.Fatal("a command runs twice")
	}
	if _, taken = ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, 48); taken {
		t.Fatal("a command overwrites outputs the program has not read")
	}
	ring.CxAbiCommandStructRingBytesReleaseFon()
	small, _ := ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeStringRemoveReference, 24)
	wrapped, taken := ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, 48)
	if !taken || small == nil {
		t.Fatal("no room after the reclaim")
	}
	if wrapped.CxAbiCommandStructFieldReadFof(CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64LeftOperandOffset) != 0 {
		t.Error("the struct holds bytes of an older command")
	}
	ring.CxAbiCommandStructRingOldestTakeFon()
	if command, found := ring.CxAbiCommandStructRingOldestTakeFon(); !found || &command[0] != &wrapped[0] {
		t.Error("the filler hides the command after it")
	}
}

// An empty ring takes a command of its full size wherever it stands, and never
// a larger one.
func TestFunctionalRingFullSize(t *testing.T) {
	ring := CxAbiCommandStructRingMakeFof(128)
	for _, sizeBytes := range []int{24, 128, 40, 128} {
		if _, taken := ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeStringCreate, sizeBytes); !taken {
			t.Fatalf("no room for %d bytes in an empty ring", sizeBytes)
		}
		ring.CxAbiCommandStructRingOldestTakeFon()
		ring.CxAbiCommandStructRingBytesReleaseFon()
	}
	if _, taken := ring.CxAbiCommandStructRingBytesReserveFon(CxAbiCommandStructTypeCodeStringCreate, 129); taken {
		t.Error("a command larger than the ring fits")
	}
}
