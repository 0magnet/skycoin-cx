package cxabihostanswerfile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-host-cxabihostoperatingsystem"
)

// recordTestRun runs count commands test_sum-product and buffer_create on host.
func recordTestRun(host cxabi.CxAbiHost, count int) bool {
	reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(host)
	reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateBufferMemoryAddress = 8
	memory := make([]byte, 8+cxabi.CxAbiBufferMemorySizeBytes)
	for index := range count {
		commandType, offset := cxabi.CxAbiCommandStructTypeCodeTestSumProduct, cxabi.CxAbiCommandStructTestSumProductFirstNumberOffset
		if index%2 == 1 {
			commandType, offset = cxabi.CxAbiCommandStructTypeCodeBufferCreate, cxabi.CxAbiCommandStructBufferCreateByteCountOffset
		}
		command, _ := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(commandType, 0)
		command.CxAbiCommandStructFieldWriteFon(offset, int64(index))
		if commandType == cxabi.CxAbiCommandStructTypeCodeTestSumProduct {
			command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructTestSumProductSecondNumberOffset, 3)
		}
		if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, memory) {
			return false
		}
		reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReleaseFon()
	}
	return true
}

func recordTestMake(t *testing.T, count int) []byte {
	t.Helper()
	var record bytes.Buffer
	host := CxAbiHostAnswerFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), &record)
	if !recordTestRun(host, count) {
		t.Fatal("the recorded run ended")
	}
	if err := host.CxAbiHostAnswerFileWriterEndWriteFon(); err != nil {
		t.Fatal(err)
	}
	return record.Bytes()
}

func TestFunctionalReplayCommandCount(t *testing.T) {
	// 10000 commands are more than one write of the recorder.
	for _, count := range []int{0, 1, 10000} {
		record := recordTestMake(t, count)
		for _, replay := range []struct {
			count int
			want  string
		}{{count, ""}, {count + 1, "the record has its end"}, {count - 1, "before the record"}} {
			if replay.count < 0 {
				continue
			}
			host, err := CxAbiHostAnswerFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), record)
			if err != nil {
				t.Fatal(err)
			}
			completed := recordTestRun(host, replay.count)
			err = host.CxAbiHostAnswerFileReaderDifferenceReadFof()
			if completed != (replay.count <= count) || (err == nil) != (replay.want == "") || err != nil && !strings.Contains(err.Error(), replay.want) {
				t.Errorf("a replay of %d commands on a record of %d: completed %v, %v", replay.count, count, completed, err)
			}
		}
	}
}

// Every shorter record is refused, and a changed one is refused or stops the
// replay without a panic.
func TestFunctionalReplayRecordDamaged(t *testing.T) {
	record := recordTestMake(t, 3)
	for size := range record {
		if _, err := CxAbiHostAnswerFileReaderMakeFof(nil, record[:size]); err == nil {
			t.Errorf("%d of %d bytes are accepted", size, len(record))
		}
	}
	for index := range record {
		damaged := bytes.Clone(record)
		damaged[index] ^= 0x81
		host, err := CxAbiHostAnswerFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), damaged)
		if err != nil {
			continue
		}
		recordTestRun(host, 3)
		if host.CxAbiHostAnswerFileReaderDifferenceReadFof() == nil {
			t.Errorf("a change of byte %d goes unnoticed", index)
		}
	}
	read := binary.LittleEndian.AppendUint16([]byte(recordHeader), uint16(cxabi.CxAbiCommandStructTypeCodeFileBytesRead))
	read = binary.LittleEndian.AppendUint64(append(read, make([]byte, cxAbiHostAnswerFileEntryHeaderSizeBytes-cxAbiHostAnswerFileEntryTypeSizeBytes)...), 1<<62)
	if _, err := CxAbiHostAnswerFileReaderMakeFof(nil, read); err == nil {
		t.Error("a read of more bytes than the record has is accepted")
	}
}

type recordTestWriterFull struct{}

func (recordTestWriterFull) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestFunctionalRecordWriteError(t *testing.T) {
	host := CxAbiHostAnswerFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil), recordTestWriterFull{})
	recordTestRun(host, 1)
	if err := host.CxAbiHostAnswerFileWriterEndWriteFon(); err == nil || err.Error() != "disk full" {
		t.Errorf("a failed write gives %v", err)
	}
}
