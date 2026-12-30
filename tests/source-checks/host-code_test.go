package sourcechecks

// hostCode is one line of scripts-check/host-use-codes.txt. A code with 0 sites marks a defect
// the check cannot see, such as a field of a struct.
type hostCode struct {
	codeClass     string
	codeRemoved   bool
	codeSiteCount int
	codeFile      string
	// The rest is for docs/HostDefects.md only.
	codeStatus   string
	codeEffects  string
	codeFunction string
	codeNote     string
}
