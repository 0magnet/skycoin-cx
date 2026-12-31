package fileopcodes

// CommandRunMngObjectCountMaximum is the most CommandRun objects at a time.
const CommandRunMngObjectCountMaximum = 16

// CommandRunMng is the list of all CommandRun objects of a run, with a limit. The index in a gid is
// the position in both lists. An object never moves in memory.
type CommandRunMng struct {
	CommandRunMngObjects [CommandRunMngObjectCountMaximum]*CommandRun   // nil in a free place
	CommandRunMngGids    [CommandRunMngObjectCountMaximum]CommandRunGid // of the object, or of the next object in a free place, 0 before the first
}

// CommandRunCreate makes an object in the lowest free place, or returns CommandRunGidNil when
// there is none.
func (mng *CommandRunMng) CommandRunCreate() CommandRunGid {
	for index, gid := range mng.CommandRunMngGids {
		if mng.CommandRunMngObjects[index] != nil || CommandRunGidReadGeneration(gid) == CommandRunGidGenerationLast {
			continue
		}
		if gid == CommandRunGidNil {
			mng.CommandRunMngGids[index] = CommandRunGidMake(CommandRunGidGenerationFirst, uint32(index))
		}
		mng.CommandRunMngObjects[index] = &CommandRun{}
		return mng.CommandRunMngGids[index]
	}
	return CommandRunGidNil
}

// CommandRunFind returns nil when gid names no object.
func (mng *CommandRunMng) CommandRunFind(gid CommandRunGid) *CommandRun {
	index := CommandRunGidReadIndex(gid)
	if uint64(index) >= uint64(len(mng.CommandRunMngGids)) || mng.CommandRunMngGids[index] != gid {
		return nil
	}
	return mng.CommandRunMngObjects[index]
}

// CommandRunRemove returns false when gid names no object.
func (mng *CommandRunMng) CommandRunRemove(gid CommandRunGid) bool {
	if mng.CommandRunFind(gid) == nil {
		return false
	}
	index, generation := CommandRunGidReadIndex(gid), CommandRunGidReadGeneration(gid)+1
	mng.CommandRunMngObjects[index] = nil
	mng.CommandRunMngGids[index] = CommandRunGidMake(generation, index)
	return true
}
