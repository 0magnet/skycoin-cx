package cx

import (
	"runtime"
	"testing"
	"time"

	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// serverMemoryReturnTestHeapBytesRead is the heap memory the process holds from the operating system.
func serverMemoryReturnTestHeapBytesRead() uint64 {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	return memory.HeapSys - memory.HeapReleased
}

// The server gives the heap of an ended program back to the operating system, also when no
// agent sends another command.
func TestIntegrationServerMemoryReturn(t *testing.T) {
	const programHeapBytes = 64 << 20
	address, keys := serverCommandTestStart(t, 1, 1)
	agent := serverCommandTestAgentConnect(t, address, keys[0])
	hostStateGid := agent.serverCommandTestAgentHostStateCreate(t, 1)
	runtime.GC()
	before := serverMemoryReturnTestHeapBytesRead()
	agent.serverCommandTestAgentRunWant(t, hostStateGid, serverCommandTestSource)
	deadline := time.Now().Add(16 * cxabihostserver.CxAbiHostServerMemoryReturnDelayMilliseconds * time.Millisecond)
	for serverMemoryReturnTestHeapBytesRead() > before+programHeapBytes/4 {
		if time.Now().After(deadline) {
			t.Fatalf("the process holds %d bytes of heap, %d before the run", serverMemoryReturnTestHeapBytesRead(), before)
		}
		time.Sleep(64 * time.Millisecond)
	}
}
