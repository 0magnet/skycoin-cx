//go:build !nocxos && (!cxcore || cxcorelibraryfile)

// VIOLATION HOST-090: F, the executor makes and runs commands of the old layer.
// cx-host-abi.os-file-descriptor_read-bytes-to-byte-buffer replaces it.

package vm

import (
	"encoding/binary"

	hostcommand "github.com/skycoin/skycoin-cx/t0-cx-runtime-commands-program-sends-to-host"
	sandbox "github.com/skycoin/skycoin-cx/t0-cx-runtime-file-system-go-module/t0-cx-runtime-program-file-system"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-compiler-opcode-table"
	fileprovider "github.com/skycoin/skycoin-cx/t1-cx-runtime-file-command-executor"
	ir "github.com/skycoin/skycoin-cx/t2-cx-runtime-compiled-program"
)

// machineHostProviderDefault is the provider CxIrVirtualMachineMakeFof gives: the file
// system provider without a backing, which reaches the open handles.
func machineHostProviderDefault() hostcommand.HostCommandExecutor {
	return &fileprovider.HostCommandFileExecutor{}
}

// fileOpcodeRun runs the file opcode op on the block at offset as a host
// command on CxIrVirtualMachineHostProvider, decisions D119 and D201. A build with
// nocxos or a core without cxcorelibraryfile leaves this file out, see
// file-opcode-run_nocxos.go.
func (machine *CxIrVirtualMachine) fileOpcodeRun(op ir.CxIrOpcode, memory []byte, offset uint32) CxIrRunStopCode {
	if machine.fileLogOutputFlushNeeded() {
		machine.cxIrVirtualMachineResumeProgramCounter = machine.CxIrVirtualMachineProgramCounter
		return CxIrRunStopCodeOutputFlush
	}
	command := &machine.cxIrVirtualMachineCommand
	commandResult := &machine.cxIrVirtualMachineCommandResult
	pointer := machinePointerSizeBytes
	resource := int64(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(offset)))
	switch op {
	case ir.OpcodeFileClose:
		*command = hostcommand.HostCommandFileCloseMakeFof(resource)
		machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4), commandResult.HostCommandResultCode == 0)
	case ir.OpcodeFileSeek:
		*command = hostcommand.HostCommandFileSeekMakeFof(resource, valuetypes.I64Read(memory, valuetypes.CxMemoryAddress(offset+4)), int64(valuetypes.I32Read(memory, valuetypes.CxMemoryAddress(offset+12))))
		machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		position := int64(-1)
		if commandResult.HostCommandResultCode == 0 {
			position = commandResult.HostCommandResultIntegers[0]
		}
		valuetypes.I64Write(memory, valuetypes.CxMemoryAddress(offset+16), position)
	case ir.OpcodeFileSync:
		*command = hostcommand.HostCommandFileSyncMakeFof(resource)
		machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4), commandResult.HostCommandResultCode == 0)
	case ir.OpcodeFileCreate:
		path, cleaned, stop := machine.filePath(memory, offset)
		if stop != stopSlow {
			return stop
		}
		opened := int32(-1)
		if cleaned {
			*command = hostcommand.HostCommandFileOpenMakeFof(path, hostcommand.HostCommandFileOpenModeCreate)
			if machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult); commandResult.HostCommandResultCode == 0 {
				opened = int32(commandResult.HostCommandResultResource)
			}
		}
		valuetypes.I32Write(memory, valuetypes.CxMemoryAddress(offset+pointer), opened)
	case ir.OpcodeFileReadAllText:
		// A failed read leaves the str output as the lowering copied it in,
		// the value the variable had, as OpOsFileReadAllText leaves it.
		path, cleaned, stop := machine.filePath(memory, offset)
		if stop != stopSlow {
			return stop
		}
		read := false
		if cleaned {
			*command = hostcommand.HostCommandFileReadWholeMakeFof(path)
			machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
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
		strText, valid := memoryStrRead(memory, offset+4, machine.cxIrVirtualMachineHeapEnd)
		if !valid {
			return machine.slowStop(CxIrRunStopCodeAddressInvalid)
		}
		binary.LittleEndian.PutUint64(machine.cxIrVirtualMachineWriteSizeHeaderBytes[:], uint64(len(strText)))
		*command = hostcommand.HostCommandFileWriteMakeFof(resource, machine.cxIrVirtualMachineWriteSizeHeaderBytes[:])
		machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
		written := commandResult.HostCommandResultCode == 0
		if written {
			*command = hostcommand.HostCommandFileWriteMakeFof(resource, strText)
			machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			written = commandResult.HostCommandResultCode == 0
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+4+pointer), written)
	case ir.OpcodeFileWriteUI8Slice:
		heapObjectAddress := rPointer(memory, offset+4)
		elementCount, valid := machine.sliceLength(heapObjectAddress)
		if !valid {
			return machine.slowStop(CxIrRunStopCodeAddressInvalid)
		}
		written := false
		if elementCount > 0 {
			elements := uint32(heapObjectAddress) + uint32(valuetypes.ObjectHeaderSizeBytes) + uint32(opcodetable.SliceHeaderSizeBytes)
			*command = hostcommand.HostCommandFileWriteMakeFof(resource, memory[elements:elements+uint32(elementCount)])
			machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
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
			machine.CxIrVirtualMachineHostProvider.HostCommandExecutorCommandExecuteFon(command, commandResult)
			removed = commandResult.HostCommandResultCode == 0
		}
		valuetypes.BoolWrite(memory, valuetypes.CxMemoryAddress(offset+pointer), removed)
	}
	return stopSlow
}

// fileLogOutputFlushNeeded reports whether vm holds output that must be written
// before a file command, as the file log writes to the host directly.
func (machine *CxIrVirtualMachine) fileLogOutputFlushNeeded() bool {
	fileLog := machine.machineFileLog()
	return len(machine.CxIrVirtualMachineOutput) > 0 && fileLog != nil && fileLog.FileAccessLogWriter != nil
}

// filePath cleans the path in the str at offset into cxIrVirtualMachinePath, as
// osFilePathRead of the old loop does. A path the sandbox refuses is not
// cleaned and issues no command.
func (machine *CxIrVirtualMachine) filePath(memory []byte, offset uint32) ([]byte, bool, CxIrRunStopCode) {
	text, valid := memoryStrRead(memory, offset, machine.cxIrVirtualMachineHeapEnd)
	if !valid {
		return nil, false, machine.slowStop(CxIrRunStopCodeAddressInvalid)
	}
	if machine.cxIrVirtualMachinePath == nil {
		machine.cxIrVirtualMachinePath = make([]byte, 0, sandbox.CxProgramFilePathLengthMaximum)
	}
	path, fileError := sandbox.CxProgramFilePathInBufferWithFileAccessLogMakeFon(machine.cxIrVirtualMachinePath[:0], text, machine.machineFileLog())
	if fileError != nil {
		return nil, false, stopSlow
	}
	return path.CxProgramFilePathTextReadFof(), true, stopSlow
}
