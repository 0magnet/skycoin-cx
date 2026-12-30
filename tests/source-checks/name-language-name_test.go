package sourcechecks

// NameLanguageName is the language a name is declared in.
type NameLanguageName string

// The languages of the scanned files.
const (
	NameLanguageGo NameLanguageName = "go"
	NameLanguageCX NameLanguageName = "cx"
	// NameLanguageDocker is a Docker file, whose own name is checked.
	NameLanguageDocker NameLanguageName = "docker"
)
