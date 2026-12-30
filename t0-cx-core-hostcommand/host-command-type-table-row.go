package hostcommand

// HostCommandTypeTableRow describes one kind. HostCommandTypeTableRowClass is its class under
// the host provider. A provider whose result follows from the run, such as
// the memory ram disk, records the command as pure instead.
type HostCommandTypeTableRow struct {
	HostCommandTypeTableRowTypeCode HostCommandTypeCode
	HostCommandTypeTableRowName     HostCommandTypeName
	HostCommandTypeTableRowGroup    HostCommandGroupName
	HostCommandTypeTableRowClass    HostCommandClass
}

// HostCommandTypeTableRowFindFof returns the row of kind, and false for a number that is
// not a kind.
func HostCommandTypeTableRowFindFof(kind HostCommandTypeCode) (HostCommandTypeTableRow, bool) {
	low, high := 0, len(HostCommandTypeTable)
	for low < high {
		middle := (low + high) / 2
		switch row := HostCommandTypeTable[middle]; {
		case row.HostCommandTypeTableRowTypeCode == kind:
			return row, true
		case row.HostCommandTypeTableRowTypeCode < kind:
			low = middle + 1
		default:
			high = middle
		}
	}
	return HostCommandTypeTableRow{}, false
}
