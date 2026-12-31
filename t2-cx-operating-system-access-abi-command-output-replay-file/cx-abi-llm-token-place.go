package cxabihostcommandoutputfile

import cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"

// cxAbiLlmTokenPlace is where the tokens of a context lie in token_memory.
type cxAbiLlmTokenPlace struct {
	cxAbiLlmTokenPlaceAddress int64
	cxAbiLlmTokenPlaceCount   int64
}

// cxAbiLlmTokenPlaceBytes returns the bytes of the tokens at place, nil outside of
// tokenMemory.
func (place cxAbiLlmTokenPlace) cxAbiLlmTokenPlaceBytes(tokenMemory []byte) []byte {
	tokenMemoryCount := int64(len(tokenMemory) / cxabi.CxAbiLlmTokenSizeBytes)
	if place.cxAbiLlmTokenPlaceAddress < 0 || place.cxAbiLlmTokenPlaceCount < 0 || place.cxAbiLlmTokenPlaceAddress > tokenMemoryCount || place.cxAbiLlmTokenPlaceCount > tokenMemoryCount-place.cxAbiLlmTokenPlaceAddress {
		return nil
	}
	start := place.cxAbiLlmTokenPlaceAddress * cxabi.CxAbiLlmTokenSizeBytes
	return tokenMemory[start : start+place.cxAbiLlmTokenPlaceCount*cxabi.CxAbiLlmTokenSizeBytes]
}
