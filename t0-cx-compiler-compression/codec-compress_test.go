package compression_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-compiler-compression"
)

func newCodec(tb testing.TB, cfg compression.Lz4BlockCodecSizeLimits) *compression.Lz4BlockCodec {
	tb.Helper()
	c := &compression.Lz4BlockCodec{}
	if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() {
		if err := c.Close(); err != nil && !errors.Is(err, compression.ErrClosed) {
			tb.Error(err)
		}
	})
	return c
}

// BenchmarkCodecCompressDecompress measures a codec reused after Lz4BlockCodecBuffersAllocateFon. The
// package loader makes one codec per value, so no caller depends on reuse
// allocating nothing, and this reports it rather than enforcing it.
func BenchmarkCodecCompressDecompress(b *testing.B) {
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 2000)
	c := newCodec(b, compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: len(text), Lz4BlockCodecSizeLimitsOutputMaximumInBytes: len(text)})
	block, err := c.SerializedBytesCompressFon(text)
	if err != nil {
		b.Fatal(err)
	}
	block = append([]byte(nil), block...)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := c.SerializedBytesCompressFon(text); err != nil {
			b.Fatal(err)
		}
		if _, err := c.SerializedBytesDecompressFon(block); err != nil {
			b.Fatal(err)
		}
	}
}

// The package loader sizes Lz4BlockCodecSizeLimitsInputMaximumInBytes to the text and Lz4BlockCodecSizeLimitsOutputMaximumInBytes to the most a
// block can expand to, so no database value reaches either limit.
func TestUnreachableAssertCodecLimits(t *testing.T) {
	c := newCodec(t, compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: 16, Lz4BlockCodecSizeLimitsOutputMaximumInBytes: 1 << 10})
	if _, err := c.SerializedBytesCompressFon(make([]byte, 17)); err == nil {
		t.Error("want an error for input over the input maximum")
	}
	big := newCodec(t, compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: 1 << 12, Lz4BlockCodecSizeLimitsOutputMaximumInBytes: 1 << 12})
	b, err := big.SerializedBytesCompressFon(make([]byte, 1<<12))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.SerializedBytesDecompressFon(b); err == nil {
		t.Error("want an error for output over the output maximum")
	}
}

// The package loader always passes positive limits.
func TestUnreachableAssertCodecInitConfigRefused(t *testing.T) {
	for _, cfg := range []compression.Lz4BlockCodecSizeLimits{{}, {Lz4BlockCodecSizeLimitsInputMaximumInBytes: 1}, {Lz4BlockCodecSizeLimitsOutputMaximumInBytes: 1}, {Lz4BlockCodecSizeLimitsInputMaximumInBytes: -1, Lz4BlockCodecSizeLimitsOutputMaximumInBytes: 1}} {
		c := &compression.Lz4BlockCodec{}
		if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); err == nil {
			t.Errorf("allocation(%+v): want an error", cfg)
		}
		if _, err := c.SerializedBytesCompressFon(nil); !errors.Is(err, compression.ErrNotInitialized) {
			t.Errorf("after a failed allocation: got %v, want ErrNotInitialized", err)
		}
	}
}

// The package loader makes, uses and closes each codec in one function, so
// no codec is used nil, before the allocation, after Close or initialized twice.
func TestUnreachableAssertCodecMisuse(t *testing.T) {
	cfg := compression.Lz4BlockCodecSizeLimits{Lz4BlockCodecSizeLimitsInputMaximumInBytes: 64, Lz4BlockCodecSizeLimitsOutputMaximumInBytes: 64}
	check := func(t *testing.T, c *compression.Lz4BlockCodec, want error) {
		t.Helper()
		if _, err := c.SerializedBytesCompressFon([]byte("abc")); !errors.Is(err, want) {
			t.Errorf("Compress: got %v, want %v", err, want)
		}
		if _, err := c.SerializedBytesDecompressFon([]byte{0x30, 'a', 'b', 'c'}); !errors.Is(err, want) {
			t.Errorf("Decompress: got %v, want %v", err, want)
		}
		if err := c.Close(); !errors.Is(err, want) {
			t.Errorf("Close: got %v, want %v", err, want)
		}
	}

	t.Run("before the allocation", func(t *testing.T) {
		check(t, &compression.Lz4BlockCodec{}, compression.ErrNotInitialized)
	})
	t.Run("nil", func(t *testing.T) {
		var c *compression.Lz4BlockCodec
		check(t, c, compression.ErrNilCodec)
		if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); !errors.Is(err, compression.ErrNilCodec) {
			t.Errorf("allocation: got %v", err)
		}
	})
	t.Run("allocation twice", func(t *testing.T) {
		c := newCodec(t, cfg)
		if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); !errors.Is(err, compression.ErrInitialized) {
			t.Errorf("got %v, want ErrInitialized", err)
		}
		if _, err := c.SerializedBytesCompressFon([]byte("abc")); err != nil {
			t.Errorf("the second allocation broke the codec: %v", err)
		}
	})
	t.Run("after Close", func(t *testing.T) {
		c := &compression.Lz4BlockCodec{}
		if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); err != nil {
			t.Fatal(err)
		}
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
		check(t, c, compression.ErrClosed)
		if err := c.Lz4BlockCodecBuffersAllocateFon(cfg); !errors.Is(err, compression.ErrClosed) {
			t.Errorf("allocation after Close: got %v, want ErrClosed", err)
		}
	})
}
