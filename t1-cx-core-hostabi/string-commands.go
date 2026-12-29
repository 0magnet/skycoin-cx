package hostabi

func (tables *ResourceTables) stringCreate(command Command) {
	text, inside := commandBytes(command, StringCreateBytesOffset, command.CommandField(StringCreateByteCountOffset))
	if !inside {
		command.CommandErrorSet(CommandErrorRange)
		return
	}
	gid, commandError := tables.resourceTablesStrings.StringTableCreate(text)
	command.CommandFieldSet(StringCreateStringGidOffset, gid)
	command.CommandErrorSet(commandError)
}

func (tables *ResourceTables) stringReferenceRemove(command Command) {
	command.CommandErrorSet(tables.resourceTablesStrings.StringTableReferenceRemove(command.CommandField(StringReferenceRemoveStringGidOffset)))
}

// commandBytes returns count bytes of command from offset on, false when the
// struct does not hold them.
func commandBytes(command Command, offset int, count int64) ([]byte, bool) {
	if count < 0 || count > int64(len(command)-offset) {
		return nil, false
	}
	return command[offset : offset+int(count)], true
}
