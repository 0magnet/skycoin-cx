package sandboxmemory

import (
	"math"
	"testing"

	hostabi "github.com/skycoin/skycoin-cx/t1-cx-core-hostabi"
)

// sandboxMemoryTestRun runs a command with inputs, and text for string_create, on
// host and returns its first output and its error.
func sandboxMemoryTestRun(t *testing.T, host *SandboxMemoryHost, memory []byte, commandType hostabi.CommandType, text string, inputs ...int64) (int64, hostabi.CommandError) {
	t.Helper()
	state := hostabi.ProgramStateMake(host, 8)
	command, taken := state.ProgramStateCommandTake(commandType, len(text))
	if !taken {
		t.Fatal("no struct")
	}
	for index, input := range inputs {
		command.CommandFieldSet(hostabi.CommandHeaderSizeBytes+hostabi.CommandFieldSizeBytes*index, input)
	}
	fieldsEnd := hostabi.CommandSizeTable[commandType.CommandTypeIndex()]
	copy(command[fieldsEnd:], text)
	if !state.ProgramStateCommandRun(command, memory) {
		t.Fatal("the host ended the program")
	}
	output := hostabi.CommandHeaderSizeBytes + hostabi.CommandFieldSizeBytes*len(inputs)
	if output == fieldsEnd {
		return 0, command.CommandErrorOf()
	}
	return command.CommandField(output), command.CommandErrorOf()
}

// A gid of one host names nothing on another one, and a host in memory refuses
// the commands of the LLM.
func TestFunctionalSandboxMemoryHostGids(t *testing.T) {
	memory := make([]byte, 8+hostabi.BufferMemorySizeBytes)
	owner, other := SandboxMemoryHostMake(SandboxMemoryHostOptions{}), SandboxMemoryHostMake(SandboxMemoryHostOptions{})
	path, _ := sandboxMemoryTestRun(t, owner, memory, hostabi.CommandTypeStringCreate, "a", 1)
	file, _ := sandboxMemoryTestRun(t, owner, memory, hostabi.CommandTypeFileCreate, "", path)
	buffer, _ := sandboxMemoryTestRun(t, owner, memory, hostabi.CommandTypeBufferCreate, "", 8)
	if path == 0 || file == 0 || buffer == 0 {
		t.Fatalf("gids %d, %d and %d", path, file, buffer)
	}
	for _, use := range []struct {
		commandType hostabi.CommandType
		gid         int64
		want        hostabi.CommandError
	}{
		{hostabi.CommandTypeFileSizeRead, file, hostabi.CommandErrorFileInvalid},
		{hostabi.CommandTypeFileOpenRead, path, hostabi.CommandErrorStringInvalid},
		{hostabi.CommandTypeStringReferenceRemove, path, hostabi.CommandErrorStringInvalid},
		{hostabi.CommandTypeBufferReferenceAdd, buffer, hostabi.CommandErrorBufferInvalid},
		{hostabi.CommandTypeLlmContextContextCreate, 1, hostabi.CommandErrorUnsupported},
	} {
		if _, commandError := sandboxMemoryTestRun(t, other, memory, use.commandType, "", use.gid); commandError != use.want {
			t.Errorf("command %#x with a gid of another host: error %d, want %d", uint16(use.commandType), commandError, use.want)
		}
	}
	if _, commandError := sandboxMemoryTestRun(t, owner, memory, hostabi.CommandTypeFileSizeRead, "", file); commandError != hostabi.CommandErrorNone {
		t.Errorf("the owner of the file gets error %d", commandError)
	}
}

// The numbers are the same on every platform, and the clocks stop at the
// largest time and do not go back.
func TestFunctionalSandboxMemoryHostClockRandom(t *testing.T) {
	host := SandboxMemoryHostMake(SandboxMemoryHostOptions{SandboxMemoryHostOptionsClockWallStartNanoseconds: 5})
	for index, step := range []struct {
		commandType hostabi.CommandType
		inputs      []int64
		want        int64
		wantError   hostabi.CommandError
	}{
		{hostabi.CommandTypeRandomI64Generate, nil, -6013934507156142119, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockMonotonicNanosecondsRead, nil, 0, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockWallNanosecondsRead, nil, 1005, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockMonotonicNanosecondsWait, []int64{-1}, 0, hostabi.CommandErrorRange},
		{hostabi.CommandTypeClockMonotonicNanosecondsRead, nil, 2000, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockMonotonicNanosecondsWait, []int64{math.MaxInt64}, 0, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockMonotonicNanosecondsRead, nil, math.MaxInt64, hostabi.CommandErrorNone},
		{hostabi.CommandTypeClockWallNanosecondsRead, nil, math.MaxInt64, hostabi.CommandErrorNone},
	} {
		if got, commandError := sandboxMemoryTestRun(t, host, nil, step.commandType, "", step.inputs...); got != step.want || commandError != step.wantError {
			t.Errorf("step %d gives %d, error %d, want %d, error %d", index, got, commandError, step.want, step.wantError)
		}
	}
}
