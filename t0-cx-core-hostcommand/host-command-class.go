package hostcommand

// HostCommandClass says how a command's result is recorded, docs/Sandbox.md
// section 4. The numbers are stored in records.
type HostCommandClass uint8

const (
	// HostCommandClassPure is a result that follows from earlier commands of
	// the run. The record holds only its hash.
	HostCommandClassPure HostCommandClass = 1
	// HostCommandClassHostState is a result that follows from host state at the
	// start of the run. The record holds the result.
	HostCommandClassHostState HostCommandClass = 2
	// HostCommandClassExternal is a result that comes from outside the run. The
	// record holds the result.
	HostCommandClassExternal HostCommandClass = 3
	// HostCommandClassOutput has no result the program reads. The record holds
	// only its hash.
	HostCommandClassOutput HostCommandClass = 4
)

// HostCommandClassNameReadFof returns the name of class that the record text uses.
func HostCommandClassNameReadFof(class HostCommandClass) HostCommandClassName {
	switch class {
	case HostCommandClassPure:
		return HostCommandClassNamePure
	case HostCommandClassHostState:
		return HostCommandClassNameHostState
	case HostCommandClassExternal:
		return HostCommandClassNameExternal
	case HostCommandClassOutput:
		return HostCommandClassNameOutput
	}
	return HostCommandClassNameInvalid
}
