package cxabihostfilesinmemory

import (
	"math"
	"testing"

	cxabi "github.com/skycoin/skycoin-cx/t1-cx-core-cxabi"
)

// sandboxMemoryTestRun runs a command with inputs, and text for string_create, on
// host and returns its first output and its error.
func sandboxMemoryTestRun(t *testing.T, host *CxAbiHostFilesInMemory, memory []byte, commandType cxabi.CxAbiCommandStructTypeCode, text string, inputs ...int64) (int64, cxabi.CxAbiCommandStructErrorCode) {
	t.Helper()
	reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(host)
	reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateBufferMemoryAddress = 8
	command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(commandType, len(text))
	if !taken {
		t.Fatal("no struct")
	}
	for index, input := range inputs {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, input)
	}
	fieldsEnd := cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]
	copy(command[fieldsEnd:], text)
	if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, memory) {
		t.Fatal("the host ended the program")
	}
	output := cxabi.CxAbiCommandStructHeaderSizeBytes + cxabi.CxAbiCommandStructFieldSizeBytes*len(inputs)
	if output == fieldsEnd {
		return 0, command.CxAbiCommandStructErrorCodeReadFof()
	}
	return command.CxAbiCommandStructFieldReadFof(output), command.CxAbiCommandStructErrorCodeReadFof()
}

// A gid of one host names nothing on another one, and a host in memory refuses
// the commands of the LLM.
func TestFunctionalSandboxMemoryHostGids(t *testing.T) {
	memory := make([]byte, 8+cxabi.CxAbiBufferMemorySizeBytes)
	states := cxabi.CxAbiHostStateMngMakeFof(2)
	owner, other := filesInMemoryTestHost(t, states, CxAbiHostFilesInMemoryOptions{}), filesInMemoryTestHost(t, states, CxAbiHostFilesInMemoryOptions{})
	path, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeStringCreate, "a", 1)
	file, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeOsFileCreate, "", path)
	buffer, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeByteBufferCreate, "", 8)
	if path == 0 || file == 0 || buffer == 0 {
		t.Fatalf("gids %d, %d and %d", path, file, buffer)
	}
	for _, use := range []struct {
		commandType cxabi.CxAbiCommandStructTypeCode
		gid         int64
		want        cxabi.CxAbiCommandStructErrorCode
	}{
		{cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount, file, cxabi.CxAbiCommandStructErrorCodeOsFileDescriptorInvalid},
		{cxabi.CxAbiCommandStructTypeCodeOsFileOpenWithReadAccess, path, cxabi.CxAbiCommandStructErrorCodeStringGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeStringRemoveReference, path, cxabi.CxAbiCommandStructErrorCodeStringGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeByteBufferAddReference, buffer, cxabi.CxAbiCommandStructErrorCodeBufferGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeLlmContextCreate, 1, cxabi.CxAbiCommandStructErrorCodeCommandUnsupported},
	} {
		if _, commandError := sandboxMemoryTestRun(t, other, memory, use.commandType, "", use.gid); commandError != use.want {
			t.Errorf("command %#x with a gid of another host: error %d, want %d", uint16(use.commandType), commandError, use.want)
		}
	}
	if _, commandError := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeOsFileDescriptorReadFileByteCount, "", file); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Errorf("the owner of the file gets error %d", commandError)
	}
}

// The numbers are the same on every platform, and the clocks stop at the
// largest time and do not go back.
func TestFunctionalSandboxMemoryHostClockRandom(t *testing.T) {
	host := filesInMemoryTestHost(t, cxabi.CxAbiHostStateMngMakeFof(1), CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds: 5})
	for index, step := range []struct {
		commandType cxabi.CxAbiCommandStructTypeCode
		inputs      []int64
		want        int64
		wantError   cxabi.CxAbiCommandStructErrorCode
	}{
		{cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, nil, -6013934507156142119, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, nil, 0, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds, nil, 1005, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, []int64{-1}, 0, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, nil, 2000, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicWaitNanoseconds, []int64{math.MaxInt64}, 0, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, nil, math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockWallReadNanoseconds, nil, math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone},
	} {
		if got, commandError := sandboxMemoryTestRun(t, host, nil, step.commandType, "", step.inputs...); got != step.want || commandError != step.wantError {
			t.Errorf("step %d gives %d, error %d, want %d, error %d", index, got, commandError, step.want, step.wantError)
		}
	}
}

func filesInMemoryTestHost(t *testing.T, states *cxabi.CxAbiHostStateMng, options CxAbiHostFilesInMemoryOptions) *CxAbiHostFilesInMemory {
	t.Helper()
	host, created := CxAbiHostFilesInMemoryCreateFon(states, options)
	if !created {
		t.Fatal("no free state")
	}
	return host
}

// Two states of one manager give the same outputs for equal seeds, also when their
// commands alternate. A removed state executes nothing, and its slot starts empty.
func TestFunctionalFilesInMemoryStates(t *testing.T) {
	states := cxabi.CxAbiHostStateMngMakeFof(2)
	options := CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsRandomSeed: [32]byte{7}}
	hosts := []*CxAbiHostFilesInMemory{filesInMemoryTestHost(t, states, options), filesInMemoryTestHost(t, states, options)}
	if _, created := CxAbiHostFilesInMemoryCreateFon(states, options); created {
		t.Error("a full manager gives a third state")
	}
	commandTypes := []cxabi.CxAbiCommandStructTypeCode{cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64}
	for _, commandType := range commandTypes {
		first, _ := sandboxMemoryTestRun(t, hosts[0], nil, commandType, "")
		if second, _ := sandboxMemoryTestRun(t, hosts[1], nil, commandType, ""); first != second {
			t.Errorf("command %#x gives %d and %d", uint16(commandType), first, second)
		}
	}
	for _, host := range hosts {
		state := states.CxAbiHostStateFindFof(host.CxAbiHostFilesInMemoryStateGid)
		if reference := cxabi.CxAbiProgramRunHostReferenceMakeFof(host); state.CxAbiHostStateProgramRunState != reference.CxAbiProgramRunHostReferenceState {
			t.Error("the state does not hold its program run")
		}
	}
	removed := hosts[0]
	if !states.CxAbiHostStateRemoveFon(removed.CxAbiHostFilesInMemoryStateGid) || states.CxAbiHostStateRemoveFon(removed.CxAbiHostFilesInMemoryStateGid) {
		t.Error("a state is not removed exactly once")
	}
	next := filesInMemoryTestHost(t, states, options)
	if number, commandError := sandboxMemoryTestRun(t, removed, nil, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, ""); number != 0 || commandError != cxabi.CxAbiCommandStructErrorCodeCommandUnsupported {
		t.Errorf("a removed state gives %d, error %d", number, commandError)
	}
	if time, _ := sandboxMemoryTestRun(t, next, nil, cxabi.CxAbiCommandStructTypeCodeClockMonotonicReadNanoseconds, ""); time != 0 {
		t.Errorf("a new state starts at %d", time)
	}
	states.CxAbiHostStateMngTeardownFon()
	if states.CxAbiHostStateLen() != 0 {
		t.Errorf("%d states live after the teardown", states.CxAbiHostStateLen())
	}
	if _, commandError := sandboxMemoryTestRun(t, hosts[1], nil, cxabi.CxAbiCommandStructTypeCodeRandomNumberGenerateI64, ""); commandError != cxabi.CxAbiCommandStructErrorCodeCommandUnsupported {
		t.Errorf("a state after the teardown gives error %d", commandError)
	}
}
