package comparison

import (
	"syscall"
	"testing"
)

// processCPU measures user and kernel work even when other processes interrupt the benchmark.
func processCPU(b *testing.B) int64 {
	var r syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &r); err != nil {
		b.Fatal(err)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

// reportCPU pairs Go's elapsed time with the CPU cost of the same iterations.
func reportCPU(b *testing.B, start int64) {
	b.ReportMetric(float64(processCPU(b)-start)/float64(b.N), "cpu-ns/op")
}
