package cx

import (
	"runtime"
	"testing"
	"time"

	cxabi "github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// serverTeardownTestGoroutinesWant waits until no more than count goroutines are left.
func serverTeardownTestGoroutinesWant(t *testing.T, count int) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for runtime.NumGoroutine() > count {
		if time.Now().After(deadline) {
			stacks := make([]byte, 1<<20)
			t.Fatalf("%d goroutines are left, want %d\n%s", runtime.NumGoroutine(), count, stacks[:runtime.Stack(stacks, true)])
		}
		time.Sleep(time.Millisecond)
	}
}

// After each round of environments no goroutine is left. The old gids name nothing, and a new
// environment in the same place has the next generation.
func TestIntegrationServerTeardownGoroutinesAndGids(t *testing.T) {
	const environmentCount, roundCount = 4, 8
	address, keys := serverCommandTestStart(t, 2, environmentCount)
	agent := serverCommandTestAgentConnect(t, address, keys[0])
	goroutineCount := runtime.NumGoroutine()
	var gids [environmentCount]int64
	environmentsCreate := func(owner *serverCommandTestAgent) {
		for index := range gids {
			previous := cxabi.CxAbiHostStateGid(gids[index])
			gids[index] = owner.serverCommandTestAgentHostStateCreate(t, 1)
			created := cxabi.CxAbiHostStateGid(gids[index])
			if previous != cxabi.CxAbiHostStateGidNil && created != cxabi.CxAbiHostStateGidMake(cxabi.CxAbiHostStateGidReadGeneration(previous)+1, cxabi.CxAbiHostStateGidReadIndex(previous)) {
				t.Errorf("the environment %#x follows %#x", int64(created), int64(previous))
			}
		}
	}
	gidsInvalidWant := func() {
		for _, gid := range gids {
			for _, commandType := range []cxabi.CxAbiCommandStructTypeCode{cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateRemove, cxabihostserver.CxAbiHostServerCommandStructTypeCodeCxIrRunStop} {
				agent.serverCommandTestAgentOutputWant(t, cxabi.CxAbiCommandStructErrorCodeHostStateGidInvalid, commandType, 0, nil, gid)
			}
		}
	}
	for round := range roundCount {
		environmentsCreate(agent)
		for _, gid := range gids {
			if round%2 == 0 {
				agent.serverCommandTestAgentRunWant(t, gid, serverCommandTestSource)
			} else {
				agent.serverCommandTestAgentRunStart(t, gid, serverCommandTestLoopSource)
			}
		}
		for _, gid := range gids {
			agent.serverCommandTestAgentOutputWant(t, 0, cxabihostserver.CxAbiHostServerCommandStructTypeCodeHostStateRemove, 0, nil, gid)
		}
		gidsInvalidWant()
		serverTeardownTestGoroutinesWant(t, goroutineCount)

		// The end of a connection removes its environments while their programs run.
		broken := serverCommandTestAgentConnect(t, address, keys[1])
		environmentsCreate(broken)
		for _, gid := range gids {
			broken.serverCommandTestAgentRunStart(t, gid, serverCommandTestLoopSource)
		}
		if err := broken.serverCommandTestAgentTcpSocket.Close(); err != nil {
			t.Fatal(err)
		}
		serverTeardownTestGoroutinesWant(t, goroutineCount)
		gidsInvalidWant()
	}
}
