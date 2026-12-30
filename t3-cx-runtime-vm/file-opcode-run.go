//go:build !nocxos && (!cxcore || cxcorelibraryfile)

// VIOLATION HOST-090: F, the executor makes and runs commands of the old layer.
// cx-host-abi.os-file-descriptor_read-bytes-to-byte-buffer replaces it.

package vm

import (
	"encoding/binary"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-core-hostcommand"
	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	fileprovider "github.com/skycoin/skycoin-cx/t2-cx-core-fileprovider"
	"github.com/skycoin/skycoin-cx/t2-cx-runtime-ir"
)

// machineHostProviderDefault is the provider MachineNew gives: the file
// system provider without a backing, which reaches the open handles.
func machineHostProviderDefault() hostcommand.HostCommandExecutor {
	return &fileprovider.HostCommandFileExecutor{}
}

// fileOpcodeRun runs the file opcode op on the block at offset as a host
// command on MachineHostProvider, decisions D119 and D201. A build with
// nocxos or a core without cxcorelibraryfile leaves this file out, see
// file-opcode-run_nocxos.go.
func (machine *Machine) fileOpcodeRun(op ir.Opcode, memory []byte, offset uint32) Stop {
	if machine.fileLogOutputFlushNeeded() {
		machine.machineResumePc = machine.MachinePc
		return StopOutputFlush
	}
	command := &machine.machineCommand
	commandResult := &machine.machineCommandResult
	pointer := machinePointerSizeBytes
	resource := int64(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(offset)))
	switch op {
	case ir.OpcodeFileClose:
		*command = hostcommand.HostCommandFileCloseMakeFof(resource)
		machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4), commandResult.HostCommandResultCode == 0)
	case ir.OpcodeFileSeek:
		*command = hostcommand.HostCommandFileSeekMakeFof(resource, valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(offset+4)), int64(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(offset+12))))
		machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		position := int64(-1)
		if commandResult.HostCommandResultCode == 0 {
			position = commandResult.HostCommandResultIntegers[0]
		}
		valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(offset+16), position)
	case ir.OpcodeFileSync:
		*command = hostcommand.HostCommandFileSyncMakeFof(resource)
		machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4), commandResult.HostCommandResultCode == 0)
	case ir.OpcodeFileCreate:
		path, cleaned, stop := machine.filePath(memory, offset)
		if stop != stopSlow {
			return stop
		}
		opened := int32(-1)
		if cleaned {
			*command = hostcommand.HostCommandFileOpenMakeFof(path, hostcommand.HostCommandFileOpenModeCreate)
			if machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult); commandResult.HostCommandResultCode == 0 {
				opened = int32(commandResult.HostCommandResultResource)
			}
		}
		valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(offset+pointer), opened)
	case ir.OpcodeFileReadAllText:
		// A failed read leaves the str output as the lowering copied it in,
		// the value the variable had, as OpOsFileTextReadFof leaves it.
		path, cleaned, stop := machine.filePath(memory, offset)
		if stop != stopSlow {
			return stop
		}
		read := false
		if cleaned {
			*command = hostcommand.HostCommandFileReadWholeMakeFof(path)
			machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			if read = commandResult.HostCommandResultCode == 0; read {
				heapObjectAddress, stop := machine.strAllocate(commandResult.HostCommandResultBytes)
				if stop != stopSlow {
					return stop
				}
				wPointer(memory, offset+pointer, heapObjectAddress)
			}
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+2*pointer), read)
	case ir.OpcodeFileWriteStr:
		strText, valid := memoryStrRead(memory, offset+4, machine.machineHeapEnd)
		if !valid {
			return machine.slowStop(StopAddressInvalid)
		}
		binary.LittleEndian.PutUint64(machine.machineWriteSizeHeaderBytes[:], uint64(len(strText)))
		*command = hostcommand.HostCommandFileWriteMakeFof(resource, machine.machineWriteSizeHeaderBytes[:])
		machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		written := commandResult.HostCommandResultCode == 0
		if written {
			*command = hostcommand.HostCommandFileWriteMakeFof(resource, strText)
			machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			written = commandResult.HostCommandResultCode == 0
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4+pointer), written)
	case ir.OpcodeFileWriteUI8Slice:
		heapObjectAddress := rPointer(memory, offset+4)
		elementCount, valid := machine.sliceLength(heapObjectAddress)
		if !valid {
			return machine.slowStop(StopAddressInvalid)
		}
		written := false
		if elementCount > 0 {
			elements := uint32(heapObjectAddress) + uint32(valuetypes.ObjectHeaderSizeBytes) + uint32(opcodetable.SliceHeaderSizeBytes)
			*command = hostcommand.HostCommandFileWriteMakeFof(resource, memory[elements:elements+uint32(elementCount)])
			machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			written = commandResult.HostCommandResultCode == 0
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4+pointer), written)
	case ir.OpcodeFileRemove:
		path, cleaned, stop := machine.filePath(memory, offset)
		if stop != stopSlow {
			return stop
		}
		removed := false
		if cleaned {
			*command = hostcommand.HostCommandFileRemoveMakeFof(path)
			machine.MachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			removed = commandResult.HostCommandResultCode == 0
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+pointer), removed)
	}
	return stopSlow
}

// fileLogOutputFlushNeeded reports whether vm holds output that must be written
// before a file command, as the file log writes to the host directly.
func (machine *Machine) fileLogOutputFlushNeeded() bool {
	fileLog := machine.machineFileLog()
	return len(machine.MachineOutput) > 0 && fileLog != nil && fileLog.FileAccessLogWriter != nil
}

// filePath cleans the path in the str at offset into machinePath, as
// osFilePathRead of the old loop does. A path the sandbox refuses is not
// cleaned and issues no command.
func (machine *Machine) filePath(memory []byte, offset uint32) ([]byte, bool, Stop) {
	text, valid := memoryStrRead(memory, offset, machine.machineHeapEnd)
	if !valid {
		return nil, false, machine.slowStop(StopAddressInvalid)
	}
	if machine.machinePath == nil {
		machine.machinePath = make([]byte, 0, sandbox.CxProgramFilePathLengthMaximum)
	}
	path, fileError := sandbox.CxProgramFilePathInBufferWithFileAccessLogMakeFon(machine.machinePath[:0], text, machine.machineFileLog())
	if fileError != nil {
		return nil, false, stopSlow
	}
	return path.CxProgramFilePathTextReadFof(), true, stopSlow
}
