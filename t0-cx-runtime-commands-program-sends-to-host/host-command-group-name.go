package hostcommand

// HostCommandGroupName is a host command group of docs/Sandbox.md section 2.
type HostCommandGroupName string

// The host command groups of docs/Sandbox.md section 2.
const (
	HostCommandGroupFile        HostCommandGroupName = "file"
	HostCommandGroupNet         HostCommandGroupName = "net"
	HostCommandGroupOsCommand   HostCommandGroupName = "program"
	HostCommandGroupShellScript HostCommandGroupName = "shell"
	HostCommandGroupTerminal    HostCommandGroupName = "terminal"
	HostCommandGroupGraphics    HostCommandGroupName = "graphics"
	HostCommandGroupInput       HostCommandGroupName = "input"
	HostCommandGroupClock       HostCommandGroupName = "clock"
	HostCommandGroupRandom      HostCommandGroupName = "random"
	HostCommandGroupEnvironment HostCommandGroupName = "environment"
)
