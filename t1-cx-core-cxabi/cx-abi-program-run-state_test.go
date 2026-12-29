package cxabi

import (
	"reflect"
	"testing"
)

type cxAbiProgramRunStateTestHost struct{ commands []CxAbiCommandStructTypeCode }

func (host *cxAbiProgramRunStateTestHost) CxAbiHostCommandExecuteFon(command CxAbiCommandStructBytes, _ []byte) bool {
	host.commands = append(host.commands, command.CxAbiCommandStructTypeCodeReadFof())
	for offset := CxAbiCommandStructHeaderOutputErrorCodeOffset; offset < len(command); offset += CxAbiCommandStructFieldSizeBytes {
		command.CxAbiCommandStructFieldWriteFon(offset, -1)
	}
	return true
}

// A struct of each fixed command starts at a multiple of 8, has its header, and
// shows no output or error of the command before it, which filled every field.
func TestFunctionalProgramStateFixedCommand(t *testing.T) {
	host := &cxAbiProgramRunStateTestHost{}
	reference := CxAbiProgramRunHostReferenceMakeFof(host)
	count := 0
	for _, commandAbi := range CxAbiDefinitionTable {
		for _, definition := range commandAbi.CxAbiDefinitionCommandStructDefinitions {
			commandType := definition.CxAbiCommandStructDefinitionTypeCode
			if commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
				continue
			}
			count++
			command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(commandType, 0)
			index := commandType.CxAbiCommandStructTypeCodeTableIndexReadFof()
			if !taken || len(command) != CxAbiCommandStructFixedSizeBytesTable[index] || command.CxAbiCommandStructTypeCodeReadFof() != commandType || reflect.ValueOf(&command[0]).Pointer()%8 != 0 {
				t.Fatalf("command %#x: %v, taken %v", uint16(commandType), command, taken)
			}
			if command.CxAbiCommandStructErrorCodeReadFof() != CxAbiCommandStructErrorCodeNone {
				t.Errorf("command %#x holds an older error", uint16(commandType))
			}
			for offset := CxAbiCommandStructHeaderSizeBytes + CxAbiCommandStructFieldSizeBytes*CxAbiCommandStructInputFieldCountTable[index]; offset < len(command); offset += CxAbiCommandStructFieldSizeBytes {
				if command.CxAbiCommandStructFieldReadFof(offset) != 0 {
					t.Errorf("command %#x holds an older output at %d", uint16(commandType), offset)
				}
			}
			if !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, nil) || len(host.commands) != count || host.commands[count-1] != commandType {
				t.Fatalf("command %#x ran as %v", uint16(commandType), host.commands)
			}
			reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReleaseFon()
		}
	}
}

// A command with bytes runs from the ring, and one larger than the ring is not taken.
func TestFunctionalProgramStateVariableCommand(t *testing.T) {
	host := &cxAbiProgramRunStateTestHost{}
	reference := CxAbiProgramRunHostReferenceMakeFof(host)
	for range 3 {
		command, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(CxAbiCommandStructTypeCodeStringCreate, CxAbiCommandStructRingSizeBytes-CxAbiCommandStructFixedSizeBytesTable[CxAbiCommandStructTypeCodeStringCreate.CxAbiCommandStructTypeCodeTableIndexReadFof()])
		if !taken || len(command) != CxAbiCommandStructRingSizeBytes || !reference.CxAbiProgramRunHostReferenceCommandStructSendFon(command, nil) {
			t.Fatal("a command as large as the ring does not run")
		}
		reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReleaseFon()
	}
	if len(host.commands) != 3 {
		t.Errorf("%d commands ran, want 3", len(host.commands))
	}
	if _, taken := reference.CxAbiProgramRunHostReferenceState.CxAbiProgramRunStateCommandStructReserveFon(CxAbiCommandStructTypeCodeStringCreate, CxAbiCommandStructRingSizeBytes); taken {
		t.Error("a command larger than the ring fits")
	}
}
