package hostcommand

import (
	"bytes"
	"encoding/hex"
	"math"
	"testing"
)

// commandFixture returns a command and a result for the kind at index of
// HostCommandTypeTable. The values cover negative, extreme and zero integers,
// trailing zero slots, empty bytes, and bytes with NUL, CR and LF, so a
// line ending conversion of a fixture file shows.
func commandFixture(index int) (HostCommand, HostCommandResult) {
	row := HostCommandTypeTable[index]
	command := HostCommand{HostCommandTypeCode: row.HostCommandTypeTableRowTypeCode, HostCommandResource: int64(index) - 3}
	result := HostCommandResult{HostCommandResultCode: -int32(index % 3), HostCommandResultResource: int64(index * 7)}
	for slot := 0; slot < index%(HostCommandIntegerCount+1); slot++ {
		command.HostCommandIntegers[slot] = int64(index)*1000003 - int64(slot)*65536
		result.HostCommandResultIntegers[slot] = -(int64(index) << uint(slot*9))
	}
	switch index {
	case 0:
		command.HostCommandIntegers = [HostCommandIntegerCount]int64{math.MaxInt64, math.MinInt64, -1, 1}
		result.HostCommandResultCode = math.MinInt32
	case 1:
		command.HostCommandResource = math.MinInt64
		result.HostCommandResultCode = math.MaxInt32
		result.HostCommandResultResource = math.MaxInt64
	}
	if index%7 != 0 {
		command.HostCommandBytes = []byte(row.HostCommandTypeTableRowName + "/path\r\n")
		result.HostCommandResultBytes = append([]byte{0, 0xff, '\r', '\n', byte(index)}, row.HostCommandTypeTableRowGroup...)
	}
	return command, result
}

// commandDecodeRefusedSeeds are encodings the decoder refuses: an unknown
// kind, more integers than a command has, and integers, varints and
// lengths that are not the one encoding HostCommandEncodeFon writes.
var commandDecodeRefusedSeeds = []string{
	"0000" + "0000000000000000" + "00" + "00",
	"7000" + "0000000000000000" + "00" + "00",
	"6500" + "0000000000000000" + "05" + "0202020202" + "00",
	"6500" + "0000000000000000" + "02" + "0200" + "00",
	"6500" + "0000000000000000" + "01" + "8200" + "00",
	"6500" + "0000000000000000" + "00" + "8000",
	"6500" + "0000000000000000" + "00" + "0561",
	"80808080100000000000000000" + "00" + "00",
}

// FuzzCommandDecode checks that the decoder never panics, that a command
// it accepts has a kind of HostCommandTypeTable and encodes back to the bytes it
// read, so every command has one encoding, and that no shorter prefix of
// those bytes decodes. The seeds hold a command and a result of every kind
// and encodings the decoder refuses.
func FuzzCommandDecode(f *testing.F) {
	for index := range HostCommandTypeTable {
		command, result := commandFixture(index)
		f.Add(HostCommandEncodeFon(nil, &command))
		f.Add(HostCommandResultEncodeFon(nil, &result))
	}
	for _, seed := range commandDecodeRefusedSeeds {
		input, err := hex.DecodeString(seed)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		var command HostCommand
		if used, code := HostCommandDecodeFon(input, &command); code == HostCommandDecodeErrorCodeNone {
			if _, found := HostCommandTypeTableRowFindFof(command.HostCommandTypeCode); !found {
				t.Errorf("command %x has the unknown kind %d", input[:used], command.HostCommandTypeCode)
			}
			if again := HostCommandEncodeFon(nil, &command); !bytes.Equal(again, input[:used]) {
				t.Errorf("command %x encodes back as %x", input[:used], again)
			}
			for cut := 0; cut < used; cut++ {
				if _, code := HostCommandDecodeFon(input[:cut], &command); code == HostCommandDecodeErrorCodeNone {
					t.Errorf("command %x decodes from its first %d bytes", input[:used], cut)
				}
			}
		}
		var result HostCommandResult
		if used, code := HostCommandResultDecodeFon(input, &result); code == HostCommandDecodeErrorCodeNone {
			if again := HostCommandResultEncodeFon(nil, &result); !bytes.Equal(again, input[:used]) {
				t.Errorf("result %x encodes back as %x", input[:used], again)
			}
			for cut := 0; cut < used; cut++ {
				if _, code := HostCommandResultDecodeFon(input[:cut], &result); code == HostCommandDecodeErrorCodeNone {
					t.Errorf("result %x decodes from its first %d bytes", input[:used], cut)
				}
			}
		}
	})
}
