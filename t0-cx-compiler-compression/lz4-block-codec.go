package compression

import (
	"fmt"

	"github.com/pierrec/lz4/v4"
)

// Lz4BlockCodec compresses and decompresses LZ4 blocks. The zero value is not
// initialized. A codec is not safe for concurrent use.
type Lz4BlockCodec struct {
	cfg        Lz4BlockCodecSizeLimits
	state      codecState
	compressor *lz4.Compressor
	compBuf    []byte
	decompBuf  []byte
}

// Lz4BlockCodecBuffersAllocateFon checks cfg and allocates the compressor and both buffers.
func (c *Lz4BlockCodec) Lz4BlockCodecBuffersAllocateFon(cfg Lz4BlockCodecSizeLimits) error {
	if c == nil {
		return ErrNilCodec
	}
	switch c.state {
	case stateReady:
		return ErrInitialized
	case stateClosed:
		return ErrClosed
	}
	if cfg.Lz4BlockCodecSizeLimitsInputMaximumInBytes <= 0 || cfg.Lz4BlockCodecSizeLimitsOutputMaximumInBytes <= 0 {
		return fmt.Errorf("lz4codec: the input maximum %d and the output maximum %d must be positive", cfg.Lz4BlockCodecSizeLimitsInputMaximumInBytes, cfg.Lz4BlockCodecSizeLimitsOutputMaximumInBytes)
	}
	c.cfg = cfg
	c.compressor = new(lz4.Compressor)
	c.compBuf = make([]byte, lz4.CompressBlockBound(cfg.Lz4BlockCodecSizeLimitsInputMaximumInBytes))
	c.decompBuf = make([]byte, cfg.Lz4BlockCodecSizeLimitsOutputMaximumInBytes)
	c.state = stateReady
	return nil
}

// Close releases the buffers. A closed codec cannot be used or initialized again.
func (c *Lz4BlockCodec) Close() error {
	if err := c.ready(); err != nil {
		return err
	}
	c.compressor, c.compBuf, c.decompBuf = nil, nil, nil
	c.state = stateClosed
	return nil
}

func (c *Lz4BlockCodec) ready() error {
	if c == nil {
		return ErrNilCodec
	}
	switch c.state {
	case stateNew:
		return ErrNotInitialized
	case stateClosed:
		return ErrClosed
	}
	return nil
}

// SerializedBytesCompressFon returns src as an LZ4 block. Input that does not shrink is stored
// as literals, which is still a valid block. Empty input gives empty output,
// because lz4.UncompressBlock maps empty input to empty output. The result
// aliases the codec's buffer and is valid until the next call or Close.
func (c *Lz4BlockCodec) SerializedBytesCompressFon(src []byte) ([]byte, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	if len(src) > c.cfg.Lz4BlockCodecSizeLimitsInputMaximumInBytes {
		return nil, fmt.Errorf("lz4codec: input of %d bytes exceeds the input maximum %d", len(src), c.cfg.Lz4BlockCodecSizeLimitsInputMaximumInBytes)
	}
	if len(src) == 0 {
		return c.compBuf[:0], nil
	}
	// Compressor clears its table on every call, so the output does not depend on earlier calls.
	n, err := c.compressor.CompressBlock(src, c.compBuf[:lz4.CompressBlockBound(len(src))])
	if err != nil {
		return nil, fmt.Errorf("lz4codec: compress: %w", err)
	}
	return c.compBuf[:n], nil
}

// SerializedBytesDecompressFon returns the contents of the LZ4 block src. The original length
// is not stored, so the output may use up to MaxRatio times len(src), capped
// at Lz4BlockCodecSizeLimitsOutputMaximumInBytes. The result aliases the codec's buffer and is valid until the
// next call or Close.
func (c *Lz4BlockCodec) SerializedBytesDecompressFon(src []byte) ([]byte, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	limit := min(c.cfg.Lz4BlockCodecSizeLimitsOutputMaximumInBytes, MaxRatio*len(src)+64)
	n, err := lz4.UncompressBlock(src, c.decompBuf[:limit])
	if err != nil {
		return nil, fmt.Errorf("lz4codec: decompress %d bytes into at most %d (output maximum %d): %w", len(src), limit, c.cfg.Lz4BlockCodecSizeLimitsOutputMaximumInBytes, err)
	}
	return c.decompBuf[:n], nil
}
