package compression

// Lz4BlockCodecSizeLimits sets the size limits of a codec, which allocates
// every buffer from them at once. No method allocates afterwards.
type Lz4BlockCodecSizeLimits struct {
	// Lz4BlockCodecSizeLimitsInputMaximumInBytes is the largest input that compresses.
	Lz4BlockCodecSizeLimitsInputMaximumInBytes int
	// Lz4BlockCodecSizeLimitsOutputMaximumInBytes is the largest output of a decompression.
	Lz4BlockCodecSizeLimitsOutputMaximumInBytes int
}
