package cxabi

import (
	"reflect"
	"testing"
)

type cxAbiCxIrRunStateTestHost struct{ commands []CxAbiCommandStructTypeCode }

func (host *cxAbiCxIrRunStateTestHost) CxAbiHostCommandExecuteFon(command CxAbiCommandStructBytes, _ []byte) bool {
	host.commands = append(host.commands, command.CxAbiCommandStructTypeCodeReadFof())
	for offset := CxAbiCommandStructHeaderOutputErrorCodeOffset; offset < len(command); offset += CxAbiCommandStructFieldSizeBytes {
		command.CxAbiCommandStructFieldWriteFon(offset, -1)
	}
	return true
}

// A struct of each fixed command starts at a multiple of 8, has its header, and
// shows no output or error of the command before it, which filled every field.
func TestFunctionalProgramStateFixedCommand(t *testing.T) {
	host := &cxAbiCxIrRunStateTestHost{}
	reference := CxAbiCxIrRunHostReferenceMakeFon(host)
	count := 0
	for _, commandAbi := range CxAbiDefinitionTable {
		for _, definition := range commandAbi.CxAbiDefinitionCommandStructDefinitions {
			commandType := definition.CxAbiCommandStructDefinitionTypeCode
			if commandType.CxAbiCommandStructTypeCodeVariableSizeCheckFof() {
				continue
			}
			count++
			command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(commandType, 0)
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
			if !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, nil) || len(host.commands) != count || host.commands[count-1] != commandType {
				t.Fatalf("command %#x ran as %v", uint16(commandType), host.commands)
			}
			reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
		}
	}
}

// A command with bytes runs from the ring, and one larger than the ring is not taken.
func TestFunctionalProgramStateVariableCommand(t *testing.T) {
	host := &cxAbiCxIrRunStateTestHost{}
	reference := CxAbiCxIrRunHostReferenceMakeFon(host)
	for range 3 {
		command, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(CxAbiCommandStructTypeCodeStringCreate, CxAbiCommandStructRingSizeBytes-CxAbiCommandStructFixedSizeBytesTable[CxAbiCommandStructTypeCodeStringCreate.CxAbiCommandStructTypeCodeTableIndexReadFof()])
		if !taken || len(command) != CxAbiCommandStructRingSizeBytes || !reference.CxAbiCxIrRunHostReferenceCommandStructSendFon(command, nil) {
			t.Fatal("a command as large as the ring does not run")
		}
		reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReleaseFon()
	}
	if len(host.commands) != 3 {
		t.Errorf("%d commands ran, want 3", len(host.commands))
	}
	if _, taken := reference.CxAbiCxIrRunHostReferenceState.CxAbiCxIrRunStateCommandStructReserveFon(CxAbiCommandStructTypeCodeStringCreate, CxAbiCommandStructRingSizeBytes); taken {
		t.Error("a command larger than the ring fits")
	}
}
