package fileopcodes

// LibraryStateRelease ends every process the run started and did not wait
// for, and releases it.
func (commandRuns *CommandRunMng) LibraryStateRelease() {
	for index, commandRun := range commandRuns.CommandRunMngObjects {
		if commandRun != nil {
			if commandRun.CommandRunCommand != nil {
				// Kill fails for a process that has ended.
				commandRun.CommandRunCommand.Process.Kill() //nolint:errcheck // the process may have ended
			}
			commandRuns.CommandRunRemove(commandRuns.CommandRunMngGids[index])
		}
	}
}
