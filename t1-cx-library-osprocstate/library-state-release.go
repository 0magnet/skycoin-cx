package osprocstate

// LibraryStateRelease ends every process the run started and did not wait
// for, and releases it.
func (commandRuns *CommandRunMng) LibraryStateRelease() {
	for index := range int32(CommandRunMngCap) {
		gid := commandRuns.CommandRunGidOfIndexFindFof(index)
		if commandRun := commandRuns.CommandRunReadFof(gid); commandRun != nil {
			if commandRun.CommandRunCommand != nil {
				// Kill fails for a process that has ended.
				commandRun.CommandRunCommand.Process.Kill() //nolint:errcheck // the process may have ended
			}
			commandRuns.CommandRunReleaseFon(gid)
		}
	}
}
