package sourcechecks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A host in memory may use a seeded source and nothing of the computer, not
// even a harmless name of a package such as time.
func TestFunctionalHostMemoryScan(t *testing.T) {
	for _, scan := range []struct {
		source string
		want   []string
	}{
		{"import (\n\t\"math/rand/v2\"\n\n\t\"github.com/skycoin/skycoin-cx/t0-cx-runtime-abi-between-program-and-host\"\n)\n\nvar a = rand.NewChaCha8([32]byte{})\nvar b cxabi.CxAbiHost\n", nil},
		{"import \"math/rand/v2\"\n\nvar a = rand.Uint64()\n", []string{"math/rand/v2.Uint64"}},
		{"import \"time\"\n\nvar a time.Duration\n", []string{"time"}},
		{"import (\n\t\"net/http\"\n\t\"os\"\n\t\"syscall\"\n)\n", []string{"net/http", "os", "syscall"}},
		{"import \"github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor\"\n", []string{"github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-command-executor"}},
		{"func a() { go a() }\n", []string{"go statement"}},
	} {
		root := t.TempDir()
		for _, start := range hostFilesMemory {
			if err := os.Mkdir(filepath.Join(root, filepath.Dir(start)), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, start+".go"), []byte("package host\n\n"+scan.source), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		sites, comments, err := sourceScan(root)
		var uses []string
		for _, site := range sites {
			uses = append(uses, site.siteUse)
		}
		if err != nil || strings.Join(uses, ",") != strings.Join(scan.want, ",") {
			t.Errorf("%s\nuses %q, want %q, %v", scan.source, uses, scan.want, err)
		}
		var problems strings.Builder
		if report(&problems, sites, comments, map[string]hostCode{}) != (len(scan.want) == 0) {
			t.Errorf("%s\nthe check reports\n%s", scan.source, problems.String())
		}
	}
}
