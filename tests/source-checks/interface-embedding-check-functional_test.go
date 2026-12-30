package sourcechecks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// interfaceCheckFixtureFiles hold interfaces that embed others, generic ones
// included, ones that do not, and embeddings under vendor, .git and .claude
// that the walk skips.
var interfaceCheckFixtureFiles = map[string]string{
	"x/x.go": `package x

import "io"

type A interface{ Foo() }
type B interface {
	A
	io.Reader
	Bar() io.Writer
}
type C interface{ ~int | string }
type D interface{ int }
type G interface {
	Set[int]
	Map[string, int]
}

func f() { var _ interface{ error } }
`,
	"y/y.go": `package y

type E interface{ fmt.Stringer }
`,
	"y/notes.txt":    "type F interface{ G }\n",
	"vendor/v/v.go":  "package v\n\ntype V interface{ error }\n",
	".git/g.go":      "package g\n\ntype G interface{ error }\n",
	".claude/c/c.go": "package c\n\ntype H interface{ error }\n",
}

// TestFunctionalInterfaceCheckEmbeddings checks that every interface embedding
// of a folder is found, sorted, as file, owner and embedded name.
func TestFunctionalInterfaceCheckEmbeddings(t *testing.T) {
	directory := t.TempDir()
	for relativePath, content := range interfaceCheckFixtureFiles {
		fullPath := filepath.Join(directory, filepath.FromSlash(relativePath))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	embeddings, err := interfaceEmbeddingsFind(directory)
	if err != nil {
		t.Fatal(err)
	}
	want := "x/x.go B A\nx/x.go B io.Reader\nx/x.go G Map[string, int]\nx/x.go G Set[int]\nx/x.go anonymous error\ny/y.go E fmt.Stringer"
	if got := strings.Join(embeddings, "\n"); got != want {
		t.Errorf("found\n%s\nwant\n%s", got, want)
	}
}
