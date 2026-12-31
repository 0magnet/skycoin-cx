package fileopcodes

import (
	"testing"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
)

// A read with a target of its count puts the bytes there and nowhere else. A
// target of another length is not used.
func TestFunctionalFileReadTarget(t *testing.T) {
	provider := fileProviderOsMake(t)
	var commandResult hostcommand.HostCommandResult
	run := func(command hostcommand.HostCommand) {
		provider.HostCommandExecutorCommandExecuteFon(&command, &commandResult)
	}
	run(hostcommand.HostCommandFileOpenMakeFof([]byte("a"), hostcommand.HostCommandFileOpenModeReadWrite))
	resource := commandResult.HostCommandResultResource
	run(hostcommand.HostCommandFileWriteMakeFof(resource, []byte("hello")))
	run(hostcommand.HostCommandFileSeekMakeFof(resource, 0, 0))
	target := []byte("........")
	read := hostcommand.HostCommandFileReadMakeFof(resource, 3)
	read.HostCommandTarget = target[1:4]
	run(read)
	if string(target) != ".hel...." || &commandResult.HostCommandResultBytes[0] != &target[1] {
		t.Errorf("target is %q", target)
	}
	read = hostcommand.HostCommandFileReadMakeFof(resource, 1)
	read.HostCommandTarget = target
	run(read)
	if string(target) != ".hel...." || string(commandResult.HostCommandResultBytes) != "l" {
		t.Errorf("a target of another length is %q, result %q", target, commandResult.HostCommandResultBytes)
	}
	read = hostcommand.HostCommandFileReadMakeFof(resource, 4)
	read.HostCommandTarget = target[4:]
	run(read)
	if string(target) != ".helo..." || commandResult.HostCommandResultCode != int32(sandbox.FileErrorCodeEndOfFile) || commandResult.HostCommandResultIntegers[0] != 1 {
		t.Errorf("a read over the end gives %q, code %d, count %d", target, commandResult.HostCommandResultCode, commandResult.HostCommandResultIntegers[0])
	}
}
