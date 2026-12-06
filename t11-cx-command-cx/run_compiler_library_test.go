package cx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runCompilerLibrarySource parses the two programs on standard input, each
// ended by a line ---, lowers the first after the second left its errors,
// and releases the image to make a new one in its slot (D152, D153).
const runCompilerLibrarySource = `package main

import "sys/compiler"
import "sys/cxir"
import "sys/os"

func sourceRead() (source [4096]ui8, size i32) {
	var line [256]ui8
	var length i32
	var i i32
	var done bool
	for !done {
		length = os.InputLineRead(line)
		if length < 0 {
			done = true
		} else {
			if length == 3 && line[0] == 45UB && line[1] == 45UB && line[2] == 45UB {
				done = true
			} else {
				for i = 0; i < length; i++ {
					source[size] = line[i]
					size++
				}
				source[size] = 10UB
				size++
			}
		}
	}
}

func main() {
	var name i64 = cxir.CxStringPoolTextAppend([7]ui8{109UB, 97UB, 105UB, 110UB, 46UB, 99UB, 120UB}, 7)
	var good [4096]ui8
	var goodSize i32
	var bad [4096]ui8
	var badSize i32
	good, goodSize = sourceRead()
	bad, badSize = sourceRead()
	var file i32 = compiler.CxCompilerSourceFileAppend(name, good, goodSize)
	var goodAst i64 = compiler.CxCompilerSourceParse()
	file = compiler.CxCompilerSourceFileAppend(name, bad, badSize)
	var badAst i64 = compiler.CxCompilerSourceParse()
	printf("bad parsed %v, errors %d\n", badAst > 0L, compiler.CxCompilerErrorCountGet())
	var image i64 = compiler.CxCompilerProgramLower(goodAst)
	printf("good lowered %v, errors %d\n", image > 0L, compiler.CxCompilerErrorCountGet())
	printf("release %d\n", cxir.CxProgramImageRelease(image))
	var again i64 = cxir.CxProgramImageCreate()
	printf("new handle %v, old handle reads %d, new handle reads %d\n", again > 0L && again != image, cxir.CxProgramImageFunctionCountGet(image), cxir.CxProgramImageFunctionCountGet(again))
}
`

// A lower clears the errors a parse before it left, and an image handle
// names no image once it is released, also after a new image takes its
// slot.
func TestFunctionalCompilerLibraryErrorsAndImageHandles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "library.cx")
	if err := os.WriteFile(file, []byte(runCompilerLibrarySource), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "--enable=compiler,cxir", file)
	cmd.Env = append(os.Environ(), "CX_TEST_RUN_MAIN=1")
	cmd.Stdin = strings.NewReader("package main\nfunc main() {\n}\n---\npackage main\nfunc main() {\n\tvar x i32 = \"a\"\n\ti32.print(x)\n}\n---\n")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cx: %v\n%s", err, out)
	}
	want := "bad parsed true, errors 1\ngood lowered true, errors 0\nrelease 0\nnew handle true, old handle reads -1, new handle reads 0\n"
	if string(out) != want {
		t.Errorf("output %q, want %q", out, want)
	}
}
