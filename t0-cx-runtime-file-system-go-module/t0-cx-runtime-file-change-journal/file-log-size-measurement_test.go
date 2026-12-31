package filelog

import (
	"bytes"
	"compress/gzip"
	"math/rand/v2"
	"testing"
)

// fileLogSizeMeasurement is the encoded size of both sequences of a workload.
type fileLogSizeMeasurement struct {
	operationCount int
	reBytes        []byte
	unBytes        []byte
	reGzipCount    int
	unGzipCount    int
}

func fileLogGzipCount(t testing.TB, encoded []byte) int {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(encoded); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Len()
}

func fileLogSizeMeasure(t testing.TB, workload fileLogSizeWorkload) fileLogSizeMeasurement {
	empty := FileLogFileTreeEmptyCreate()
	driver, err := FileLogFileTreeInMemoryMakeFof(empty)
	if err != nil {
		t.Fatal(err)
	}
	runner := &fileLogSizeWorkloadRunner{t: t, random: rand.New(rand.NewPCG(7, 7)), driver: driver}
	workload.build(runner)
	reBytes, err := FileLogReOperationSequenceEncode(runner.reSequence)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := FileLogReOperationSequenceDecode(reBytes)
	if err != nil {
		t.Fatal(err)
	}
	buildDriver, err := FileLogFileTreeInMemoryMakeFof(empty)
	if err != nil {
		t.Fatal(err)
	}
	unSequence, err := FileLogUnOperationPairSequenceBuild(decoded, buildDriver)
	if err != nil {
		t.Fatal(err)
	}
	if buildDriver.FileTreeHashBytes() != driver.FileTreeHashBytes() {
		t.Fatal("the rebuilt Un sequence ends in another state")
	}
	unBytes, err := FileLogUnOperationPairSequenceEncode(unSequence)
	if err != nil {
		t.Fatal(err)
	}
	return fileLogSizeMeasurement{
		operationCount: len(runner.reSequence.Operations),
		reBytes:        reBytes,
		unBytes:        unBytes,
		reGzipCount:    fileLogGzipCount(t, reBytes),
		unGzipCount:    fileLogGzipCount(t, unBytes),
	}
}
