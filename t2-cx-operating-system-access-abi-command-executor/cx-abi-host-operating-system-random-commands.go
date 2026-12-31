package cxabihostoperatingsystem

import (
	"math/rand/v2"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
)

// randomI64Generate gives 64 random bits, from the seeded source of the program
// when it has one, as the rand opcodes do.
func (host *CxAbiHostOperatingSystem) randomI64Generate(command cxabi.CxAbiCommandStructBytes) {
	randomBitsNext := host.cxAbiHostOperatingSystemRandomBitsNext
	if randomBitsNext == nil {
		randomBitsNext = rand.Uint64
	}
	command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructRandomNumberGenerateI64OutputRandomNumberI64Offset, int64(randomBitsNext()))
}
