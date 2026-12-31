package cxabihostcommandoutputfile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostoperatingsystem "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"
)

// outputFileTestRun runs count commands command-struct-test_calculate-i64-sum-and-product and byte-buffer_create on host.
func outputFileTestRun(host cxabi.CxAbiHost, count int) bool {
	reference := cxabi.CxAbiCxIrRunHostReferenceMakeFon(host)
	reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateBufferMemoryAddress = 8
	memory := make([]byte, 8+cxabi.CxAbiBufferMemorySizeBytes)
	for index := range count {
		commandType, offset := cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct, cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64LeftOperandOffset
		if index%2 == 1 {
			commandType, offset = cxabi.CxAbiCommandStructTypeCodeByteBufferCreate, cxabi.CxAbiCommandStructByteBufferCreateInputByteBufferByteCountOffset
		}
		command, _ := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, 0)
		command.CxAbiCommandStructFieldWriteFon(offset, int64(index))
		if commandType == cxabi.CxAbiCommandStructTypeCodeCommandStructTestCalculateI64SumAndProduct {
			command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructCommandStructTestCalculateI64SumAndProductInputI64RightOperandOffset, 3)
		}
		if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, memory) {
			return false
		}
		reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	}
	return true
}

func outputFileTestMake(t *testing.T, count int) []byte {
	t.Helper()
	var outputFile bytes.Buffer
	host := CxAbiHostCommandOutputFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), &outputFile)
	if !outputFileTestRun(host, count) {
		t.Fatal("the run that wrote the file ended")
	}
	if err := host.CxAbiHostCommandOutputFileWriterEndWriteFon(); err != nil {
		t.Fatal(err)
	}
	return outputFile.Bytes()
}

func TestFunctionalReplayCommandCount(t *testing.T) {
	// 10000 commands are more than one write of the writer.
	for _, count := range []int{0, 1, 10000} {
		outputFile := outputFileTestMake(t, count)
		for _, replay := range []struct {
			count int
			want  string
		}{{count, ""}, {count + 1, "the output file has its end"}, {count - 1, "before the output file"}} {
			if replay.count < 0 {
				continue
			}
			host, err := CxAbiHostCommandOutputFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), outputFile)
			if err != nil {
				t.Fatal(err)
			}
			completed := outputFileTestRun(host, replay.count)
			err = host.CxAbiHostCommandOutputFileReaderDifferenceReadFof()
			if completed != (replay.count <= count) || (err == nil) != (replay.want == "") || err != nil && !strings.Contains(err.Error(), replay.want) {
				t.Errorf("a replay of %d commands on an output file of %d: completed %v, %v", replay.count, count, completed, err)
			}
		}
	}
}

// Every shorter output file is refused, and a changed one is refused or stops the
// replay without a panic.
func TestFunctionalCommandOutputFileDamaged(t *testing.T) {
	outputFile := outputFileTestMake(t, 3)
	for size := range outputFile {
		if _, err := CxAbiHostCommandOutputFileReaderMakeFof(nil, outputFile[:size]); err == nil {
			t.Errorf("%d of %d bytes are accepted", size, len(outputFile))
		}
	}
	for index := range outputFile {
		damaged := bytes.Clone(outputFile)
		damaged[index] ^= 0x81
		host, err := CxAbiHostCommandOutputFileReaderMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), damaged)
		if err != nil {
			continue
		}
		outputFileTestRun(host, 3)
		if host.CxAbiHostCommandOutputFileReaderDifferenceReadFof() == nil {
			t.Errorf("a change of byte %d goes unnoticed", index)
		}
	}
	read := binary.LittleEndian.AppendUint16([]byte(commandOutputFileHeader), uint16(cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadBytesToByteBuffer))
	read = binary.LittleEndian.AppendUint64(append(read, make([]byte, cxAbiHostCommandOutputFileEntryHeaderSizeBytes-cxAbiHostCommandOutputFileEntryTypeSizeBytes)...), 1<<62)
	if _, err := CxAbiHostCommandOutputFileReaderMakeFof(nil, read); err == nil {
		t.Error("a read of more bytes than the output file has is accepted")
	}
}

type outputFileTestWriterFull struct{}

func (outputFileTestWriterFull) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestFunctionalCommandOutputFileWriteError(t *testing.T) {
	host := CxAbiHostCommandOutputFileWriterMakeFof(cxabihostoperatingsystem.CxAbiHostOperatingSystemMakeFof(nil, nil, nil), outputFileTestWriterFull{})
	outputFileTestRun(host, 1)
	if err := host.CxAbiHostCommandOutputFileWriterEndWriteFon(); err == nil || err.Error() != "disk full" {
		t.Errorf("a failed write gives %v", err)
	}
}
