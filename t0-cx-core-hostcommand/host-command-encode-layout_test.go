package hostcommand

import (
	"encoding/hex"
	"fmt"
	"testing"
)

// ExampleHostCommandEncodeFon shows the layout of docs/Sandbox.md section 2: the
// kind, the resource, the integer count, the zigzag integers and the
// length prefixed bytes of a command, and the zigzag code first in a
// result.
func ExampleHostCommandEncodeFon() {
	command := HostCommand{HostCommandTypeCode: HostCommandTypeCodeFileOpen, HostCommandResource: -2, HostCommandIntegers: [HostCommandIntegerCount]int64{1, -65}, HostCommandBytes: []byte("a\r\n")}
	fmt.Println(hex.EncodeToString(HostCommandEncodeFon(nil, &command)))
	result := HostCommandResult{HostCommandResultCode: -1, HostCommandResultResource: 3}
	fmt.Println(hex.EncodeToString(HostCommandResultEncodeFon(nil, &result)))
	// Output:
	// 6500feffffffffffffff0202810103610d0a
	// 0103000000000000000000
}

// BenchmarkCommandEncodeDecode encodes and decodes a command and a result
// into a buffer that has room, which allocates nothing.
func BenchmarkCommandEncodeDecode(b *testing.B) {
	command, result := commandFixture(5)
	buffer := make([]byte, 0, 256)
	encoded := HostCommandEncodeFon(nil, &command)
	encodedResult := HostCommandResultEncodeFon(nil, &result)
	var decoded HostCommand
	var decodedResult HostCommandResult
	b.ReportAllocs()
	for b.Loop() {
		buffer = HostCommandEncodeFon(buffer[:0], &command)
		buffer = HostCommandResultEncodeFon(buffer, &result)
		HostCommandDecodeFon(encoded, &decoded)
		HostCommandResultDecodeFon(encodedResult, &decodedResult)
	}
}
