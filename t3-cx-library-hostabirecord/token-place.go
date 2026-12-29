package hostabirecord

import hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"

// tokenPlace is where the tokens of a context lie in token_memory.
type tokenPlace struct {
	tokenPlaceAddress int64
	tokenPlaceCount   int64
}

// tokenPlaceBytes returns the bytes of the tokens at place, nil outside of
// tokenMemory.
func (place tokenPlace) tokenPlaceBytes(tokenMemory []byte) []byte {
	tokenMemoryCount := int64(len(tokenMemory) / hostabi.TokenSizeBytes)
	if place.tokenPlaceAddress < 0 || place.tokenPlaceCount < 0 || place.tokenPlaceAddress > tokenMemoryCount || place.tokenPlaceCount > tokenMemoryCount-place.tokenPlaceAddress {
		return nil
	}
	start := place.tokenPlaceAddress * hostabi.TokenSizeBytes
	return tokenMemory[start : start+place.tokenPlaceCount*hostabi.TokenSizeBytes]
}
