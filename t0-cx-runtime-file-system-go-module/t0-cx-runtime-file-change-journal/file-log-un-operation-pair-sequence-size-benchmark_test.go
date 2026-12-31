package filelog

import (
	"fmt"
	"strings"
	"testing"
)

// TestFunctionalFileLogUnOperationPairSequenceSizeTable prints the encoded sizes of both sequences, run it
// with go test -v -run TestFunctionalFileLogUnOperationPairSequenceSizeTable.
func TestFunctionalFileLogUnOperationPairSequenceSizeTable(t *testing.T) {
	var table strings.Builder
	table.WriteString("\n| workload | operations | Re bytes | Un bytes | Un/Re | Re gzip bytes | Un gzip bytes | gzip Un/Re |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, workload := range fileLogSizeWorkloads {
		measured := fileLogSizeMeasure(t, workload)
		if len(measured.unBytes) < len(measured.reBytes) {
			t.Errorf("%s: the Un sequence is smaller than the Re sequence", workload.workloadName)
		}
		fmt.Fprintf(&table, "| %s | %d | %d | %d | %.2f | %d | %d | %.2f |\n", workload.workloadName, measured.operationCount,
			len(measured.reBytes), len(measured.unBytes), float64(len(measured.unBytes))/float64(len(measured.reBytes)),
			measured.reGzipCount, measured.unGzipCount, float64(measured.unGzipCount)/float64(measured.reGzipCount))
	}
	t.Log(table.String())
}

// BenchmarkFileLogUnOperationPairSequenceBuildSize times the rebuild of each workload's redo/undo
// log and reports both sizes as metrics.
func BenchmarkFileLogUnOperationPairSequenceBuildSize(b *testing.B) {
	for _, workload := range fileLogSizeWorkloads {
		b.Run(workload.workloadName, func(b *testing.B) {
			measured := fileLogSizeMeasure(b, workload)
			reSequence, err := FileLogReOperationSequenceDecode(measured.reBytes)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				driver, err := FileLogFileTreeInMemoryMakeFof(FileLogFileTreeEmptyCreate())
				if err != nil {
					b.Fatal(err)
				}
				if _, err := FileLogUnOperationPairSequenceBuild(reSequence, driver); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(measured.operationCount), "operations")
			b.ReportMetric(float64(len(measured.reBytes)), "re-bytes")
			b.ReportMetric(float64(len(measured.unBytes)), "un-bytes")
			b.ReportMetric(float64(measured.reGzipCount), "re-gzip-bytes")
			b.ReportMetric(float64(measured.unGzipCount), "un-gzip-bytes")
		})
	}
}
