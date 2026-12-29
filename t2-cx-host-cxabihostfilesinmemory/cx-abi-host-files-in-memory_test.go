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
	state := cxabi.CxAbiProgramRunStateMakeFof(host, 8)
	command, taken := state.CxAbiProgramRunStateCommandStructReserveFon(commandType, len(text))
	if !taken {
		t.Fatal("no struct")
	}
	for index, input := range inputs {
		command.CxAbiCommandStructFieldWriteFon(cxabi.CxAbiCommandStructHeaderSizeBytes+cxabi.CxAbiCommandStructFieldSizeBytes*index, input)
	}
	fieldsEnd := cxabi.CxAbiCommandStructFixedSizeBytesTable[commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()]
	copy(command[fieldsEnd:], text)
	if !state.CxAbiProgramRunStateCommandStructSendFon(command, memory) {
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
	owner, other := CxAbiHostFilesInMemoryMakeFof(CxAbiHostFilesInMemoryOptions{}), CxAbiHostFilesInMemoryMakeFof(CxAbiHostFilesInMemoryOptions{})
	path, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeStringCreate, "a", 1)
	file, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeFileCreate, "", path)
	buffer, _ := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeBufferCreate, "", 8)
	if path == 0 || file == 0 || buffer == 0 {
		t.Fatalf("gids %d, %d and %d", path, file, buffer)
	}
	for _, use := range []struct {
		commandType cxabi.CxAbiCommandStructTypeCode
		gid         int64
		want        cxabi.CxAbiCommandStructErrorCode
	}{
		{cxabi.CxAbiCommandStructTypeCodeFileSizeRead, file, cxabi.CxAbiCommandStructErrorCodeFileGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeFileOpenRead, path, cxabi.CxAbiCommandStructErrorCodeStringGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeStringReferenceRemove, path, cxabi.CxAbiCommandStructErrorCodeStringGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeBufferReferenceAdd, buffer, cxabi.CxAbiCommandStructErrorCodeBufferGidInvalid},
		{cxabi.CxAbiCommandStructTypeCodeLlmContextContextCreate, 1, cxabi.CxAbiCommandStructErrorCodeCommandUnsupported},
	} {
		if _, commandError := sandboxMemoryTestRun(t, other, memory, use.commandType, "", use.gid); commandError != use.want {
			t.Errorf("command %#x with a gid of another host: error %d, want %d", uint16(use.commandType), commandError, use.want)
		}
	}
	if _, commandError := sandboxMemoryTestRun(t, owner, memory, cxabi.CxAbiCommandStructTypeCodeFileSizeRead, "", file); commandError != cxabi.CxAbiCommandStructErrorCodeNone {
		t.Errorf("the owner of the file gets error %d", commandError)
	}
}

// The numbers are the same on every platform, and the clocks stop at the
// largest time and do not go back.
func TestFunctionalSandboxMemoryHostClockRandom(t *testing.T) {
	host := CxAbiHostFilesInMemoryMakeFof(CxAbiHostFilesInMemoryOptions{CxAbiHostFilesInMemoryOptionsClockWallStartNanoseconds: 5})
	for index, step := range []struct {
		commandType cxabi.CxAbiCommandStructTypeCode
		inputs      []int64
		want        int64
		wantError   cxabi.CxAbiCommandStructErrorCode
	}{
		{cxabi.CxAbiCommandStructTypeCodeRandomI64Generate, nil, -6013934507156142119, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead, nil, 0, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead, nil, 1005, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, []int64{-1}, 0, cxabi.CxAbiCommandStructErrorCodeInputOutOfRange},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead, nil, 2000, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsWait, []int64{math.MaxInt64}, 0, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockMonotonicNanosecondsRead, nil, math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone},
		{cxabi.CxAbiCommandStructTypeCodeClockWallNanosecondsRead, nil, math.MaxInt64, cxabi.CxAbiCommandStructErrorCodeNone},
	} {
		if got, commandError := sandboxMemoryTestRun(t, host, nil, step.commandType, "", step.inputs...); got != step.want || commandError != step.wantError {
			t.Errorf("step %d gives %d, error %d, want %d, error %d", index, got, commandError, step.want, step.wantError)
		}
	}
}
