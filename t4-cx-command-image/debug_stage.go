package main

import (
	"os"
	"runtime"
	"strconv"
	"unsafe"

	vm "github.com/skycoin/skycoin-cx/t3-cx-runtime-vm"
)

// TEMPORARY: locates the cortex-m-qemu crash of #715, removed before merge.
func coreImageDebugStage(stage string) {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	coreImageWrite(os.Stderr, "stage "+stage+" machine="+strconv.Itoa(int(unsafe.Sizeof(vm.Machine{})))+" heapinuse="+strconv.FormatUint(stats.HeapInuse, 10)+" heapsys="+strconv.FormatUint(stats.HeapSys, 10)+" sp="+strconv.FormatUint(uint64(uintptr(unsafe.Pointer(&stats))), 16)+"\n")
}
