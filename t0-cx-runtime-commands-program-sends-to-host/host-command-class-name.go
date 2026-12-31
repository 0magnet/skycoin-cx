package hostcommand

// HostCommandClassName is the name of a command class in the record text.
type HostCommandClassName string

// The class names of the record text, one for each class and one for a
// number that is not a class.
const (
	HostCommandClassNamePure      HostCommandClassName = "pure"
	HostCommandClassNameHostState HostCommandClassName = "host-state"
	HostCommandClassNameExternal  HostCommandClassName = "external"
	HostCommandClassNameOutput    HostCommandClassName = "output"
	HostCommandClassNameInvalid   HostCommandClassName = "invalid"
)
