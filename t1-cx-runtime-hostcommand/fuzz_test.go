package hostcommand

import (
	"bytes"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"
)

// FuzzCommandDecode checks that the decoder never panics and that a command
// it accepts encodes back to the bytes it read, so every command has one
// encoding.
func FuzzCommandDecode(f *testing.F) {
	for index := range CommandKindTable {
		command, result := commandFixture(index)
		f.Add(CommandAppend(nil, &command))
		f.Add(CommandResultAppend(nil, &result))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		var command Command
		if used, code := CommandDecode(input, &command); code == RecordErrorCodeNone {
			if again := CommandAppend(nil, &command); !bytes.Equal(again, input[:used]) {
				t.Errorf("command %x encodes back as %x", input[:used], again)
			}
		}
		var result CommandResult
		if used, code := CommandResultDecode(input, &result); code == RecordErrorCodeNone {
			if again := CommandResultAppend(nil, &result); !bytes.Equal(again, input[:used]) {
				t.Errorf("result %x encodes back as %x", input[:used], again)
			}
		}
	})
}

// FuzzRecordRead checks that RecordRead never panics, and that a record it
// accepts encodes back to its bytes and passes RecordVerify when unsigned.
func FuzzRecordRead(f *testing.F) {
	content, _ := recordFixtureWrite(f, cipher.SecKey{})
	f.Add(content)
	_, secretKey := recordFixtureKeys()
	signed, _ := recordFixtureWrite(f, secretKey)
	f.Add(signed)
	f.Fuzz(func(t *testing.T, input []byte) {
		record, problem := RecordRead(input)
		if problem != nil {
			return
		}
		if again, _ := RecordBytes(record); !bytes.Equal(again, input) {
			t.Errorf("a record of %d bytes encodes back as %d bytes", len(input), len(again))
		}
		if !record.RecordSigned {
			if problem := RecordVerify(record, cipher.PubKey{}); problem != nil {
				t.Errorf("a record that reads does not verify: %s", problem.RecordErrorMessage)
			}
		}
	})
}
