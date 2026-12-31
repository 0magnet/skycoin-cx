package cxabihostoperatingsystem

import (
	"math/rand/v2"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// cxAbiHostOperatingSystemTestRun runs a command without inputs and returns its output.
func cxAbiHostOperatingSystemTestRun(t *testing.T, host *CxAbiHostOperatingSystem, commandType cxabi.CxAbiCommandStructTypeCode) int64 {
	t.Helper()
	reference := cxabi.CxAbiCxIrRunHostReferenceMakeFon(host)
	command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, 0)
	if !taken || !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, make([]byte, cxabi.CxAbiBufferMemorySizeBytes)) || command.CxAbiCommandStructErrorCodeReadFof() != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Fatalf("command %#x did not run", uint16(commandType))
	}
	return command.CxAbiCommandStructFieldReadFof(cxabi.CxAbiCommandStructHeaderSizeBytes)
}

func TestFunctionalRandomSeededEqual(t *testing.T) {
	const seed = "0123456789abcdef0123456789abcdef"
	want := rand.NewChaCha8([32]byte([]byte(seed)))
	host := CxAbiHostOperatingSystemMakeFof(nil, nil, rand.NewChaCha8([32]byte([]byte(seed))).Uint64)
	for range 3 {
		if got, number := cxAbiHostOperatingSystemTestRun(t, host, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64), int64(want.Uint64()); got != number {
			t.Errorf("a seeded host gives %d, the source %d", got, number)
		}
	}
	unseeded := CxAbiHostOperatingSystemMakeFof(nil, nil, nil)
	first := cxAbiHostOperatingSystemTestRun(t, unseeded, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64)
	if cxAbiHostOperatingSystemTestRun(t, unseeded, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64) == first {
		t.Error("two random numbers are equal")
	}
}

func TestFunctionalClockMonotonicOrder(t *testing.T) {
	host := CxAbiHostOperatingSystemMakeFof(nil, nil, nil)
	previous := int64(0)
	for range 1000 {
		now := cxAbiHostOperatingSystemTestRun(t, host, cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds)
		if now < previous {
			t.Fatalf("the monotonic clock went from %d to %d", previous, now)
		}
		previous = now
	}
}
